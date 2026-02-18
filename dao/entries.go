package dao

import (
	"context"
	"fmt"
	"lewisdukelow.com/cbf-journal/domain"
)

func CreateEntry(ctx context.Context, entry *domain.Entry) error {
	query := `INSERT INTO entries (user_id, content) VALUES ($1, $2)`

	_, err := DB.ExecContext(ctx, query,
		entry.UserID,
		entry.Content,
	)
	if err != nil {
		return fmt.Errorf("failed to create entry: %w", err)
	}

	return nil
}
