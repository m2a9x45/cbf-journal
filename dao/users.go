package dao

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"lewisdukelow.com/cbf-journal/domain"
)

func CreateUser(ctx context.Context, user *domain.User) error {
	query := `INSERT INTO users (username, password) VALUES ($1, $2)`

	_, err := DB.ExecContext(ctx, query,
		user.Username,
		user.Password,
	)
	if err != nil {
		return fmt.Errorf("failed to create user: %w", err)
	}

	return nil
}

func ReadUserByUsername(ctx context.Context, username string) (*domain.User, error) {
	query := `SELECT * FROM users WHERE username = $1`

	row := DB.QueryRowContext(ctx, query, username)

	var user domain.User

	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}

func ReadUserByID(ctx context.Context, userID int64) (*domain.User, error) {
	query := `SELECT * FROM users WHERE id = $1`

	row := DB.QueryRowContext(ctx, query, userID)

	var user domain.User

	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.Password,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, nil
		}
		return nil, err
	}

	return &user, nil
}
