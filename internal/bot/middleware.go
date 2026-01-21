package bot

import (
	"fmt"
	"log"
	"os"
	"strconv"

	tele "gopkg.in/telebot.v3"
)

func AdminOnly() tele.MiddlewareFunc {
	adminIDStr := os.Getenv("ADMIN_USER_ID")
	adminID, err := strconv.ParseInt(adminIDStr, 10, 64)
	if err != nil {
		log.Printf("Warning: ADMIN_USER_ID is invalid or not set: %v", err)
	}

	return func(next tele.HandlerFunc) tele.HandlerFunc {
		return func(c tele.Context) error {
			// LOGIN DEBUG
			fmt.Printf("ID Telegram Gue: %d\n", c.Sender().ID)

			if c.Sender().ID != adminID {
				// Silently ignore or reply with unauthorized
				// For security, silent ignore is often better, or a generic message
				log.Printf("Unauthorized access attempt from User ID: %d", c.Sender().ID)
				return nil
			}
			return next(c)
		}
	}
}
