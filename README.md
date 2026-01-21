# Telegram Expense Tracker Bot / Bot Pencatat Keuangan Telegram

**[Sentuhan Indonesia 🇮🇩]** | **[English Version 🇬🇧]** (Scroll down)

---

## 🇮🇩 Versi Bahasa Indonesia

Bot Telegram pintar untuk mencatat keuangan harian, ditenagai oleh **Google Gemini AI** untuk memproses input bahasa alami dan **Supabase** untuk penyimpanan data.

Didesain khusus untuk memudahkan pencatatan pengeluaran tanpa perlu mengetik format yang kaku. Cukup chat seperti ngobrol biasa!

### Fitur Utama

- **Pencatatan AI (Natural Language)**: Kirim pesan seperti "Beli nasi goreng 15rb sama es teh 5rb" dan bot akan otomatis mencatatnya sebagai pengeluaran.
- **Budgeting**:
  - Target Mingguan (Ex: Rp275.000 untuk kebutuhan harian).
  - Limit Bulanan (Ex: Rp3.000.000).
  - Pencatatan Biaya Tetap (Kost, Transport, dll).
- **Aman**: Bot dikunci hanya untuk User ID Telegram tertentu (hanya Anda yang bisa pakai).
- **Laporan**:
  - `/status`: Cek sisa budget mingguan.
  - `/rekap`: Lihat ringkasan pengeluaran bulanan.

### Prasyarat

- Go 1.22+
- PostgreSQL / Supabase
- Akun Telegram (untuk Bot Token & User ID)
- Google Gemini API Key

### Cara Install

1. **Clone Repo** (Nanti setelah ditaruh di public repo).
2. **Copy Config**:
   ```bash
   cp .env.example .env
   ```
3. **Edit .env**:
   Isi data-data rahasia Anda (API Key, Token, DB URL). Lihat `.env.example` untuk referensi.
4. **Jalankan**:
   ```bash
   go run cmd/bot/main.go
   ```

---

## 🇬🇧 English Version

A smart expense tracker managed via Telegram, powered by **Google Gemini AI** for natural language parsing and **Supabase** for storage.

Designed to make expense tracking effortless. No rigid formats, just chat naturally!

### Key Features

- **AI Parsing**: Parses messy text like "Spent 15k for lunch and 5k for drinks" into structured data automatically.
- **Budget Tracking**:
  - Weekly Goals.
  - Monthly Hard Limits.
  - Fixed Cost Tracking.
- **Secure**: Restricted to a specific Telegram User ID.
- **Reporting**:
  - `/status`: Check weekly budget status.
  - `/rekap`: View monthly expense recap.

### Prerequisites

- Go 1.22+
- PostgreSQL / Supabase
- Telegram Account (for Bot Token & User ID)
- Google Gemini API Key

### Installation

1. **Clone Repo**.
2. **Setup Config**:
   ```bash
   cp .env.example .env
   ```
3. **Edit .env**:
   Fill in your credentials (API Keys, Tokens, DB URL). See `.env.example`.
4. **Run**:
   ```bash
   go run cmd/bot/main.go
   ```

---

**Tech Stack**: Golang, Google Gemini AI, PostgreSQL (Supabase), Telebot.
