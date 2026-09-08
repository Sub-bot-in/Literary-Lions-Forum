package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	m "forum/models"
)

func (r userRepository) CreateUser(email, username, passwordHash string, ctx context.Context) (m.User, error) {
	query := `
		INSERT INTO users (email, username, password_hash)
		VALUES (?,?,?)
		RETURNING id, email, username, password_hash
	`

	var user m.User

	err := r.db.QueryRowContext(ctx, query, email, username, passwordHash).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
	)
	if err != nil {
		return m.User{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return user, nil
}

func (r userRepository) FindUserByEmail(email string, ctx context.Context) (m.User, error) {
	query := `
		SELECT id, email, username, password_hash
		FROM users
		WHERE email = ?
	`
	var user m.User

	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return m.User{}, m.ErrUserNotFound
	}

	if err != nil {
		return m.User{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return user, nil

}

func (r userRepository) FindUserByUsername(username string, ctx context.Context) (m.User, error) {
	query := `
		SELECT id, email, username, password_hash
		FROM users
		WHERE username = ?
	`
	var user m.User

	err := r.db.QueryRowContext(ctx, query, username).Scan(
		&user.ID,
		&user.Email,
		&user.Username,
		&user.PasswordHash,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return m.User{}, m.ErrUserNotFound
	}

	if err != nil {
		return m.User{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return user, nil

}
