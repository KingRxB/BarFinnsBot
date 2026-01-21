package database

import (
	"financial-bot/internal/model"
	"log"
	"os"

	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func InitDB() *gorm.DB {
	dsn := os.Getenv("SUPABASE_DB_URL")
	if dsn == "" {
		log.Fatal("SUPABASE_DB_URL is not set")
	}

	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}

	err = db.AutoMigrate(&model.Expense{}, &model.Wallet{})
	if err != nil {
		log.Printf("Warning: Database migration message: %v", err)
	}

	// Seed Wallets if not exist (only for admin ID, strictly speaking, but here we seed globally or on demand? Better on demand or just generic seed now)
	// For simplicity, we won't auto-seed indiscriminately here. We will let the finance service handle "EnsureWalletsExist" or do it here if we had the UserID.
	// Since creating a new wallet requires UserID, we will defer seeding to when the user first valid interaction happens or just seed generic logic if needed.
	// Actually, the user wants "Set rekening gua ada shopeepay, tunai, dana, dan mandiri".
	// We'll let the FinanceService handle the seeding logic when called.

	log.Println("Database connected and migrated successfully")
	return db
}
