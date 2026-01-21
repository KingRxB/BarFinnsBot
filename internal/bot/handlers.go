package bot

import (
	"context"
	"financial-bot/internal/ai"
	"financial-bot/internal/model"
	"financial-bot/internal/service"
	"fmt"
	"log"
	"strings"
	"sync"
	"time"

	tele "gopkg.in/telebot.v3"
)

type Handler struct {
	Bot     *tele.Bot
	AI      *ai.ExpenseParser
	Finance *service.FinanceService

	// State Machine
	mu             sync.Mutex
	pendingActions map[int64]*ai.AIResponse
}

func NewHandler(bot *tele.Bot, parser *ai.ExpenseParser, finance *service.FinanceService) *Handler {
	return &Handler{
		Bot:            bot,
		AI:             parser,
		Finance:        finance,
		pendingActions: make(map[int64]*ai.AIResponse),
	}
}

func (h *Handler) Register() {
	h.Bot.Use(AdminOnly())

	// Set Command Menu
	commands := []tele.Command{
		{Text: "status", Description: "Cek budget mingguan (Makan & Kebutuhan)"},
		{Text: "rekap", Description: "Rekap pengeluaran bulanan"},
		{Text: "today", Description: "Rekap pengeluaran hari ini"},
		{Text: "saldo", Description: "Cek saldo semua dompet"},
	}
	if err := h.Bot.SetCommands(commands); err != nil {
		log.Printf("Failed to set commands: %v", err)
	}

	h.Bot.Handle("/status", h.HandleStatus)
	h.Bot.Handle("/rekap", h.HandleRekap)
	h.Bot.Handle("/today", h.HandleToday)
	h.Bot.Handle("/saldo", h.HandleSaldo)
	h.Bot.Handle(tele.OnText, h.HandleText)
}

func (h *Handler) HandleStatus(c tele.Context) error {
	status, err := h.Finance.GetWeeklyStatus(c.Sender().ID)
	if err != nil {
		return c.Send(fmt.Sprintf("Error: %v", err))
	}
	return c.Send(status, tele.ModeMarkdown)
}

func (h *Handler) HandleRekap(c tele.Context) error {
	rekap, err := h.Finance.GetMonthlyRekap(c.Sender().ID)
	if err != nil {
		return c.Send(fmt.Sprintf("Error: %v", err))
	}
	return c.Send(rekap, tele.ModeMarkdown)
}

func (h *Handler) HandleToday(c tele.Context) error {
	rekap, err := h.Finance.GetDailyRecap(c.Sender().ID)
	if err != nil {
		return c.Send(fmt.Sprintf("Error: %v", err))
	}
	return c.Send(rekap, tele.ModeMarkdown)
}

func (h *Handler) HandleSaldo(c tele.Context) error {
	saldo, err := h.Finance.GetBalance(c.Sender().ID)
	if err != nil {
		return c.Send(fmt.Sprintf("Error: %v", err))
	}
	return c.Send(saldo, tele.ModeMarkdown)
}

func (h *Handler) HandleText(c tele.Context) error {
	userID := c.Sender().ID
	text := c.Text()

	// 1. Check State (Pending Clarification)
	h.mu.Lock()
	pending, exists := h.pendingActions[userID]
	h.mu.Unlock()

	if exists {
		// User is replying to clarification (e.g., "Tunai")
		// We assume the text IS the wallet name
		walletName := text

		// Update connection in pending expenses
		for i := range pending.Expenses {
			if pending.Expenses[i].SumberDana == "" {
				pending.Expenses[i].SumberDana = walletName
			}
		}

		// Clear state
		h.mu.Lock()
		delete(h.pendingActions, userID)
		h.mu.Unlock()

		// Process saving
		return h.saveExpenses(c, pending.Expenses)
	}

	// 2. Normal Processing
	h.Bot.Notify(c.Sender(), tele.Typing)

	aiResp, err := h.AI.Parse(context.Background(), text)
	if err != nil {
		log.Printf("AI Parse Error: %v", err)
		return c.Send(fmt.Sprintf("❌ Gagal memproses: %v", err))
	}

	// 3. Handle Intents
	switch aiResp.Intent {
	case "balance_check":
		balanceMsg, err := h.Finance.GetBalance(userID)
		if err != nil {
			return c.Send(fmt.Sprintf("Error cek saldo: %v", err))
		}
		return c.Send(balanceMsg, tele.ModeMarkdown)

	case "balance_update":
		if aiResp.BalanceUpdate == nil {
			return c.Send("Gagal membaca data update saldo.")
		}
		err := h.Finance.UpdateWalletBalance(userID, aiResp.BalanceUpdate.WalletName, aiResp.BalanceUpdate.Amount)
		if err != nil {
			return c.Send(fmt.Sprintf("Gagal update saldo: %v", err))
		}
		return c.Send(fmt.Sprintf("✅ Saldo %s diupdate jadi %s", aiResp.BalanceUpdate.WalletName, service.FormatRupiah(aiResp.BalanceUpdate.Amount)))

	case "recap":
		// Fallback to monthly recap if date usage is complex, or use Finance service recap
		// For now simple recap handler
		return h.HandleRekap(c)

	case "clarification":
		// Ask user
		h.mu.Lock()
		h.pendingActions[userID] = aiResp
		h.mu.Unlock()

		msg := "🤔 Pake duit apa? (Shopeepay/Tunai/Dana/Mandiri/BCA)"
		if aiResp.MissingField != "" {
			msg = fmt.Sprintf("⚠️ %s belum jelas. Pake duit apa?", aiResp.MissingField)
		}
		return c.Send(msg, &tele.ReplyMarkup{
			ReplyKeyboard: [][]tele.ReplyButton{
				{{Text: "Tunai"}, {Text: "Mandiri"}},
				{{Text: "Shopeepay"}, {Text: "Dana"}},
				{{Text: "BCA"}},
			},
			OneTimeKeyboard: true,
		})

	case "income":
		if len(aiResp.Expenses) == 0 {
			return c.Send("Tidak ada data pemasukan.")
		}
		var msgs []string
		for _, inc := range aiResp.Expenses {
			err := h.Finance.RegisterIncome(userID, inc.SumberDana, int64(inc.Nominal), inc.Keterangan, inc.Kategori)
			if err != nil {
				return c.Send(fmt.Sprintf("❌ Gagal simpan income: %v", err))
			}
			msgs = append(msgs, fmt.Sprintf("➕ Pemasukan: %s via %s (%s)", service.FormatRupiah(int64(inc.Nominal)), inc.SumberDana, inc.Keterangan))
		}
		return c.Send(fmt.Sprintf("✅ %s", strings.Join(msgs, "\n")))

	case "expense":
		if len(aiResp.Expenses) == 0 {
			return c.Send("Tidak ada pengeluaran terdeteksi.")
		}
		return h.saveExpenses(c, aiResp.Expenses)

	default:
		return c.Send("🤔 Bingung, maksudnya gimana?")
	}
}

func (h *Handler) saveExpenses(c tele.Context, expenses []model.Expense) error {
	var savedMessages []string
	for _, exp := range expenses {
		exp.UserID = c.Sender().ID
		exp.CreatedAt = time.Now()
		exp.Type = "expense" // Ensure type is expense

		// Save Expense
		if err := h.Finance.DB.Create(&exp).Error; err != nil {
			return c.Send(fmt.Sprintf("❌ DB Error: %v", err))
		}

		// Deduct Balance
		err := h.Finance.DeductBalance(c.Sender().ID, exp.SumberDana, exp.Nominal)
		warnMsg := ""
		if err != nil {
			warnMsg = fmt.Sprintf("\n(⚠️ Gagal potong saldo %s: %v)", exp.SumberDana, err)
		}

		savedMessages = append(savedMessages, fmt.Sprintf("- %s: %s (%s, %s)%s", exp.Keterangan, service.FormatRupiah(int64(exp.Nominal)), exp.Kategori, exp.SumberDana, warnMsg))
	}

	reply := fmt.Sprintf("✅ Tersimpan:\n%s", strings.Join(savedMessages, "\n"))
	return c.Send(reply, tele.ModeMarkdown, &tele.ReplyMarkup{RemoveKeyboard: true})
}
