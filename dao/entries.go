package dao

import (
	"context"
	"database/sql"
	"fmt"
	"github.com/lib/pq"
	"lewisdukelow.com/cbf-journal/domain"
	"time"
)

func CreateEntry(ctx context.Context, entry *domain.Entry) error {
	query := `INSERT INTO entries (user_id, moments, note) VALUES ($1, $2, $3)`

	_, err := DB.ExecContext(ctx, query,
		entry.UserID,
		pq.Array(entry.Moments),
		entry.Note,
	)
	if err != nil {
		return fmt.Errorf("failed to create entry: %w", err)
	}

	return nil
}

func ListEntriesByUser(ctx context.Context, userID int, monthStart *time.Time, monthEnd *time.Time) ([]domain.Entry, error) {
	baseQuery := `SELECT id, user_id, moments, note, created_at FROM entries WHERE user_id = $1`
	args := []interface{}{userID}
	if monthStart != nil && monthEnd != nil {
		baseQuery += " AND created_at >= $2 AND created_at < $3"
		args = append(args, *monthStart, *monthEnd)
	}
	baseQuery += " ORDER BY created_at DESC"

	rows, err := DB.QueryContext(ctx, baseQuery, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list entries: %w", err)
	}
	defer rows.Close()

	entries := []domain.Entry{}
	for rows.Next() {
		var entry domain.Entry
		if err := rows.Scan(
			&entry.ID,
			&entry.UserID,
			pq.Array(&entry.Moments),
			&entry.Note,
			&entry.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan entry: %w", err)
		}
		entries = append(entries, entry)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate entries: %w", err)
	}

	return entries, nil
}

func GetEntryByID(ctx context.Context, entryID int64, userID int) (*domain.Entry, error) {
	query := `SELECT id, user_id, moments, note, created_at FROM entries WHERE id = $1 AND user_id = $2`
	row := DB.QueryRowContext(ctx, query, entryID, userID)

	var entry domain.Entry
	if err := row.Scan(
		&entry.ID,
		&entry.UserID,
		pq.Array(&entry.Moments),
		&entry.Note,
		&entry.CreatedAt,
	); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, fmt.Errorf("failed to read entry: %w", err)
	}

	return &entry, nil
}

func ListEntriesByIDs(ctx context.Context, userID int, entryIDs []int64) ([]domain.Entry, error) {
	if len(entryIDs) == 0 {
		return []domain.Entry{}, nil
	}

	query := `SELECT id, user_id, moments, note, created_at FROM entries WHERE user_id = $1 AND id = ANY($2)`
	rows, err := DB.QueryContext(ctx, query, userID, pq.Array(entryIDs))
	if err != nil {
		return nil, fmt.Errorf("failed to list entries by ids: %w", err)
	}
	defer rows.Close()

	entries := []domain.Entry{}
	for rows.Next() {
		var entry domain.Entry
		if err := rows.Scan(
			&entry.ID,
			&entry.UserID,
			pq.Array(&entry.Moments),
			&entry.Note,
			&entry.CreatedAt,
		); err != nil {
			return nil, fmt.Errorf("failed to scan entry: %w", err)
		}
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("failed to iterate entries: %w", err)
	}

	return entries, nil
}
