package model

import (
	"time"
)

type Expense struct {
	ID         uint `gorm:"primaryKey"`
	CreatedAt  time.Time
	Nominal    int
	Keterangan string
	SumberDana string
	Kategori   string
	UserID     int64
	WalletID   *uint  // Nullable, linked to source wallet
	Type       string // "expense" or "income"
}
