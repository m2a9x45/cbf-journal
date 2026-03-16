package domain

import "time"

type Story struct {
	ID         string    `json:"id"`
	UserID     int       `json:"user_id"`
	Month      string    `json:"month"`
	Highlights []string  `json:"highlights"`
	EntryIDs   []int64   `json:"entry_ids"`
	CreatedAt  time.Time `json:"created_at"`
}
