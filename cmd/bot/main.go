package main

import (
	"context"
	"financial-bot/internal/ai"
	"financial-bot/internal/bot"
	"financial-bot/internal/database"
	"financial-bot/internal/service"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/joho/godotenv"
	tele "gopkg.in/telebot.v3"
)

func main() {
	// Load .env
	if err := godotenv.Load(); err != nil {
		log.Println("Warning: .env file not found")
	}

	// Init DB
	db := database.InitDB()

	// Init AI
	aiParser, err := ai.NewExpenseParser(context.Background())
	if err != nil {
		log.Fatal("Failed to init AI:", err)
	}
	defer aiParser.Close()

	// Init Finance Service
	financeService := service.NewFinanceService(db)

	// Init Bot
	botToken := os.Getenv("TELEGRAM_BOT_TOKEN")
	if botToken == "" {
		log.Fatal("TELEGRAM_BOT_TOKEN is not set")
	}

	pref := tele.Settings{
		Token:  botToken,
		Poller: &tele.LongPoller{Timeout: 10 * time.Second},
	}

	b, err := tele.NewBot(pref)
	if err != nil {
		log.Fatal(err)
	}

	// Register Handlers
	handler := bot.NewHandler(b, aiParser, financeService)
	handler.Register()

	log.Println("Bot is running...")

	// Start HTTP Server for Render / Health Check
	go func() {
		port := os.Getenv("PORT")
		if port == "" {
			port = "8000"
		}
		log.Printf("Starting HTTP server on port %s", port)
		http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
			w.Write([]byte("Bara Financial Bot is Running!"))
		})
		if err := http.ListenAndServe(":"+port, nil); err != nil {
			log.Fatal(err)
		}
	}()

	b.Start()
}
