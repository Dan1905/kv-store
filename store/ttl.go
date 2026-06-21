package store

import (
	"log"
	"time"
)

const defaultSweepInterval = 1 * time.Second

// StartTTLSweeper launches a background goroutine that deletes expired keys
// every `interval`. Pass 0 to use the default (1s).
// Call with: go StartTTLSweeper(store, 0)  — fire and forget.
func StartTTLSweeper(s *Store, interval time.Duration) {
	if interval <= 0 {
		interval = defaultSweepInterval
	}

	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	log.Printf("TTL sweeper started (interval=%s)", interval)

	for range ticker.C {
		s.deleteExpired()
	}
}