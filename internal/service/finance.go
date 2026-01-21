package service

import (
	"financial-bot/internal/model"
	"fmt"
	"strings"
	"time"

	"gorm.io/gorm"
)

type FinanceService struct {
	DB *gorm.DB
}

const (
	MonthlyBudget      = 3000000
	FixedCostKost      = 1000000
	FixedCostKereta    = 320000
	WeeklyLivingBudget = 275000
	DailyTarget        = 39000
)

func NewFinanceService(db *gorm.DB) *FinanceService {
	return &FinanceService{DB: db}
}

// ensureWallets checks if user has specific wallets, if not seeds them
func (s *FinanceService) ensureWallets(userID int64) error {
	defaults := model.DefaultWallets()
	for _, name := range defaults {
		var count int64
		// Check if this specific wallet exists
		s.DB.Model(&model.Wallet{}).Where("user_id = ? AND name = ?", userID, name).Count(&count)
		if count == 0 {
			// Create missing wallet
			s.DB.Create(&model.Wallet{
				UserID:  userID,
				Name:    name,
				Balance: 0,
			})
		}
	}
	return nil
}

func FormatRupiah(n int64) string {
	s := fmt.Sprintf("%d", n)
	if n < 0 {
		s = s[1:]
	}

	var result []byte
	count := 0
	for i := len(s) - 1; i >= 0; i-- {
		count++
		result = append([]byte{s[i]}, result...)
		if count%3 == 0 && i != 0 {
			result = append([]byte{'.'}, result...)
		}
	}

	prefix := "Rp "
	if n < 0 {
		prefix = "Rp -"
	}
	return prefix + string(result)
}

func (s *FinanceService) GetBalance(userID int64) (string, error) {
	if err := s.ensureWallets(userID); err != nil {
		return "", err
	}

	var wallets []model.Wallet
	if err := s.DB.Where("user_id = ?", userID).Find(&wallets).Error; err != nil {
		return "", err
	}

	var sb strings.Builder
	sb.WriteString("💰 *Saldo Dompet*\n\n")
	var total int64
	for _, w := range wallets {
		sb.WriteString(fmt.Sprintf("- %s: %s\n", w.Name, FormatRupiah(w.Balance)))
		total += w.Balance
	}
	sb.WriteString(fmt.Sprintf("\nTotal Aset: %s", FormatRupiah(total)))
	return sb.String(), nil
}

func (s *FinanceService) UpdateWalletBalance(userID int64, walletName string, amount int64) error {
	if err := s.ensureWallets(userID); err != nil {
		return err
	}

	// Normalize name
	walletName = strings.Title(strings.ToLower(walletName))

	// Try simplify matching (e.g. "mandiri" matches "Mandiri")
	return s.DB.Model(&model.Wallet{}).
		Where("user_id = ? AND name ILIKE ?", userID, "%"+walletName+"%").
		Update("balance", amount).Error
}

func (s *FinanceService) DeductBalance(userID int64, walletName string, amount int) error {
	if err := s.ensureWallets(userID); err != nil {
		return err
	}

	// Find wallet
	var wallet model.Wallet
	err := s.DB.Where("user_id = ? AND name ILIKE ?", userID, "%"+walletName+"%").First(&wallet).Error
	if err != nil {
		return fmt.Errorf("dompet '%s' tidak ditemukan", walletName)
	}

	newBalance := wallet.Balance - int64(amount)
	return s.DB.Model(&wallet).Update("balance", newBalance).Error
}

func (s *FinanceService) RegisterIncome(userID int64, walletName string, amount int64, description, category string) error {
	if err := s.ensureWallets(userID); err != nil {
		return err
	}

	// 1. Create Transaction Record
	walletName = strings.Title(strings.ToLower(walletName))
	expense := model.Expense{
		UserID:     userID,
		CreatedAt:  time.Now(),
		Nominal:    int(amount),
		Keterangan: description,
		SumberDana: walletName,
		Kategori:   category,
		Type:       "income",
	}

	if err := s.DB.Create(&expense).Error; err != nil {
		return err
	}

	// 2. Add to Balance (Accumulate)
	return s.DB.Model(&model.Wallet{}).
		Where("user_id = ? AND name ILIKE ?", userID, "%"+walletName+"%").
		Update("balance", gorm.Expr("balance + ?", amount)).Error
}

// GetWeeklyStatus
func (s *FinanceService) GetWeeklyStatus(userID int64) (string, error) {
	// ... logic same ...
	now := time.Now()
	// Calculate start of week (Monday)
	offset := int(now.Weekday())
	if offset == 0 {
		offset = 7 // Sunday -> 7
	}
	startOfWeek := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location()).AddDate(0, 0, -(offset - 1))
	endOfWeek := startOfWeek.AddDate(0, 0, 7)

	var totalSpending int64
	err := s.DB.Model(&model.Expense{}).
		Where("user_id = ? AND created_at >= ? AND created_at < ? AND kategori IN (?, ?) AND type = 'expense'",
			userID, startOfWeek, endOfWeek, "Makan", "Kebutuhan").
		Select("COALESCE(SUM(nominal), 0)").
		Scan(&totalSpending).Error

	if err != nil {
		return "", err
	}

	remaining := int64(WeeklyLivingBudget) - totalSpending
	statusEmoji := "✅"
	if remaining < 0 {
		statusEmoji = "⚠️"
	}

	return fmt.Sprintf(`
📊 *Status Mingguan (Makan & Kebutuhan)*
Periode: %s - %s

Limit: %s
Terpakai: %s
Sisa: %s %s
`, startOfWeek.Format("02 Jan"), endOfWeek.AddDate(0, 0, -1).Format("02 Jan"), FormatRupiah(int64(WeeklyLivingBudget)), FormatRupiah(totalSpending), FormatRupiah(remaining), statusEmoji), nil
}

// GetMonthlyRekap calculates total spending for the current month
func (s *FinanceService) GetMonthlyRekap(userID int64) (string, error) {
	now := time.Now()
	startOfMonth := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, now.Location())
	endOfMonth := startOfMonth.AddDate(0, 1, 0)

	// Total Expense
	var totalSpending int
	err := s.DB.Model(&model.Expense{}).
		Where("user_id = ? AND created_at >= ? AND created_at < ? AND type = 'expense'", userID, startOfMonth, endOfMonth).
		Select("COALESCE(SUM(nominal), 0)").
		Scan(&totalSpending).Error

	if err != nil {
		return "", err
	}

	// Total Income
	var totalIncome int
	s.DB.Model(&model.Expense{}).
		Where("user_id = ? AND created_at >= ? AND created_at < ? AND type = 'income'", userID, startOfMonth, endOfMonth).
		Select("COALESCE(SUM(nominal), 0)").
		Scan(&totalIncome)

	// Get Category breakdown
	type CatRecap struct {
		Kategori string
		Total    int64
	}
	var catRecaps []CatRecap
	s.DB.Model(&model.Expense{}).
		Where("user_id = ? AND created_at >= ? AND created_at < ? AND type = 'expense'", userID, startOfMonth, endOfMonth).
		Select("kategori, SUM(nominal) as total").
		Group("kategori").Scan(&catRecaps)

	var breakdown strings.Builder
	for _, c := range catRecaps {
		breakdown.WriteString(fmt.Sprintf("- %s: %s\n", c.Kategori, FormatRupiah(c.Total)))
	}

	remaining := int64(MonthlyBudget) - int64(totalSpending)
	statusEmoji := "✅"
	if remaining < 0 {
		statusEmoji = "❌ Over Budget"
	}

	projectedRemaining := remaining // Simple projection for now
	fixedCosts := int64(FixedCostKost + FixedCostKereta)

	return fmt.Sprintf(`
📅 *Rekap Bulanan (%s)*

💵 Pemasukan: %s
💸 Pengeluaran: %s
-------------------------
Target Budget: %s
Fixed Costs (Est): %s (Kost + Kereta)
Sisa Budget: %s %s

*Per Kategori:*
%s
`, now.Month().String(), FormatRupiah(int64(totalIncome)), FormatRupiah(int64(totalSpending)), FormatRupiah(int64(MonthlyBudget)), FormatRupiah(fixedCosts), FormatRupiah(projectedRemaining), statusEmoji, breakdown.String()), nil
}

// GetDailyRecap calculates total spending for today
func (s *FinanceService) GetDailyRecap(userID int64) (string, error) {
	now := time.Now()
	startOfDay := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	endOfDay := startOfDay.AddDate(0, 0, 1)

	var totalSpending int64
	err := s.DB.Model(&model.Expense{}).
		Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, startOfDay, endOfDay).
		Select("COALESCE(SUM(nominal), 0)").
		Scan(&totalSpending).Error

	if err != nil {
		return "", err
	}

	// Get Details
	var expenses []model.Expense
	s.DB.Where("user_id = ? AND created_at >= ? AND created_at < ?", userID, startOfDay, endOfDay).
		Find(&expenses)

	var detail strings.Builder
	for _, e := range expenses {
		detail.WriteString(fmt.Sprintf("- %s: %s (%s)\n", e.Keterangan, FormatRupiah(int64(e.Nominal)), e.SumberDana))
	}

	remainingDaily := int64(DailyTarget) - totalSpending
	statusEmoji := "✅"
	if remainingDaily < 0 {
		statusEmoji = "⚠️ Over Target"
	}

	return fmt.Sprintf(`
🌞 *Rekap Hari Ini (%s)*

Target Harian: %s
Total Pengeluaran: %s
Status: %s (Sisa target: %s)

*Detail:*
%s
`, now.Format("02 Jan"), FormatRupiah(int64(DailyTarget)), FormatRupiah(totalSpending), statusEmoji, FormatRupiah(remainingDaily), detail.String()), nil
}
