package model

type Wallet struct {
	ID      uint   `gorm:"primaryKey"`
	UserID  int64  `gorm:"index"`                            // Specific to a user, or global if 0? Let's make it user-specific logic in service, but schema allows UserID.
	Name    string `gorm:"uniqueIndex:idx_user_wallet_name"` // "Shopeepay", "Tunai", etc.
	Balance int64
}

// DefaultWallets returns the default wallet names
func DefaultWallets() []string {
	return []string{"Shopeepay", "Tunai", "Dana", "Mandiri", "BCA"}
}
