package domain

import "time"

type URL struct {
	ShortCode   string
	OriginalURL string
	ExpiresAt   time.Time
	CreatedAt   time.Time
}
