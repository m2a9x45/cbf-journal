package domain

import "time"

type Entry struct {
	ID        int64     `json:"id"`
	UserID    int       `json:"user_id"`
	Moments   []string  `json:"moments"`
	Note      string    `json:"note"`
	CreatedAt time.Time `json:"created_at"`
}
