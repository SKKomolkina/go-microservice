package utils

import (
	"log"
	"time"
)

func AsyncLog(action string, userID int) {
	time.Sleep(5 * time.Millisecond)

	log.Printf("[AUDIT] Action: %s | UserID: %d | Time: %s",
		action, userID, time.Now().Format(time.RFC3339))
}
