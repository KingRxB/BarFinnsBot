package ai

import (
	"context"
	"encoding/json"
	"financial-bot/internal/model"
	"fmt"
	"os"
	"strings"

	"github.com/google/generative-ai-go/genai"
	"google.golang.org/api/option"
)

type ExpenseParser struct {
	client *genai.Client
	model  *genai.GenerativeModel
}

type AIResponse struct {
	Intent        string          `json:"intent"` // "expense", "balance_check", "balance_update", "recap", "clarification"
	Expenses      []model.Expense `json:"expenses"`
	BalanceUpdate *BalanceUpdate  `json:"balance_update"`
	RecapRequest  *RecapRequest   `json:"recap_request"`
	MissingField  string          `json:"missing_field"` // e.g. "sumber_dana"
}

type BalanceUpdate struct {
	WalletName string `json:"wallet_name"`
	Amount     int64  `json:"amount"`
}

type RecapRequest struct {
	StartDate string `json:"start_date"` // YYYY-MM-DD
	EndDate   string `json:"end_date"`   // YYYY-MM-DD
	Category  string `json:"category"`   // "all" or specific
}

func NewExpenseParser(ctx context.Context) (*ExpenseParser, error) {
	apiKey := os.Getenv("GEMINI_API_KEY")
	if apiKey == "" {
		return nil, fmt.Errorf("GEMINI_API_KEY not set")
	}

	client, err := genai.NewClient(ctx, option.WithAPIKey(apiKey))
	if err != nil {
		return nil, err
	}

	// Use stable model
	model := client.GenerativeModel("gemini-flash-latest")
	model.SetTemperature(0.1)
	// model.ResponseMIMEType = "application/json" // Not supported in v0.18.0, relying on prompt

	return &ExpenseParser{
		client: client,
		model:  model,
	}, nil
}

func (p *ExpenseParser) Parse(ctx context.Context, text string) (*AIResponse, error) {
	systemPrompt := `
Role: Financial Assistant AI.
Tugas: Parse natural language user input ke structured JSON.

Mendeteksi 5 Intent Utama:
1. "expense": User melapor pengeluaran.
2. "income": User melapor pemasukan/gaji (Contoh: "Gaji masuk 3jt", "Dapet transferan 500rb", "Nemu duit 10rb").
3. "balance_check": User tanya sisa saldo/uang.
4. "balance_update": User mau SET MANUAL saldo dompet (overwrite). (Contoh: "Set saldo BCA 0", "Koreksi saldo dana 50rb"). JANGAN gunakan ini untuk pemasukan biasa.
5. "recap": User minta laporan/rekapan.

Panduan "expense" & "income":
- Ekstrak nominal (ubah 'k'/'rb' jadi angka).
- Tentukan Kategori secara cerdas (contoh: "Eskrim" -> "Jajan", "Gaji" -> "Gaji Pokok").
- Deteksi Sumber Dana (Shopeepay/Tunai/Dana/Mandiri/BCA). 
- JIKA Sumber Dana TIDAK DISEBUT, kosongkan field "sumber_dana" dan set intent="clarification" dengan missing_field="sumber_dana".
- Logic Sisa: "Narik 100rb buat bensin 20rb sisanya jajan" -> 
  Item 1: Bensin 20rb. 
  Item 2: Jajan 80rb.

Output JSON Schema:
{
  "intent": "expense" | "income" | "balance_check" | "balance_update" | "recap" | "clarification",
  "expenses": [ { "nominal": int, "keterangan": string, "sumber_dana": string, "kategori": string } ],
  "balance_update": { "wallet_name": string, "amount": int },
  "recap_request": { "start_date": string, "end_date": string, "category": "all" | string },
  "missing_field": string
}
`
	prompt := fmt.Sprintf("%s\n\nInput User: %s", systemPrompt, text)

	resp, err := p.model.GenerateContent(ctx, genai.Text(prompt))
	if err != nil {
		return nil, err
	}

	if len(resp.Candidates) == 0 || resp.Candidates[0].Content == nil {
		return nil, fmt.Errorf("no content generated")
	}

	part := resp.Candidates[0].Content.Parts[0]
	resultText := fmt.Sprintf("%v", part)

	// Clean up potential markdown
	resultText = strings.TrimPrefix(resultText, "```json")
	resultText = strings.TrimPrefix(resultText, "```")
	resultText = strings.TrimSuffix(resultText, "```")
	resultText = strings.TrimSpace(resultText)

	var parsed AIResponse
	err = json.Unmarshal([]byte(resultText), &parsed)
	if err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %v. Raw: %s", err, resultText)
	}

	return &parsed, nil
}

func (p *ExpenseParser) Close() {
	p.client.Close()
}
