package dao

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/lib/pq"
	"lewisdukelow.com/cbf-journal/domain"
)

func CreateStory(ctx context.Context, story *domain.Story) error {
	query := `INSERT INTO stories (id, user_id, month, highlights, entry_ids) VALUES ($1, $2, $3, $4, $5)`
	_, err := DB.ExecContext(ctx, query,
		story.ID,
		story.UserID,
		story.Month,
		pq.Array(story.Highlights),
		pq.Array(story.EntryIDs),
	)
	if err != nil {
		return fmt.Errorf("failed to create story: %w", err)
	}

	return nil
}

func GetStoryByID(ctx context.Context, storyID string, userID int) (*domain.Story, error) {
	query := `SELECT id, user_id, month, highlights, entry_ids, created_at FROM stories WHERE id = $1 AND user_id = $2`
	row := DB.QueryRowContext(ctx, query, storyID, userID)

	var story domain.Story
	if err := row.Scan(
		&story.ID,
		&story.UserID,
		&story.Month,
		pq.Array(&story.Highlights),
		pq.Array(&story.EntryIDs),
		&story.CreatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read story: %w", err)
	}

	return &story, nil
}
