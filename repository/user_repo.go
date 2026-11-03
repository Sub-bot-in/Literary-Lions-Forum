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

func (r userRepository) FindUserByID(id int, ctx context.Context) (m.User, error) {
	query := `
        SELECT id, email, username, password_hash
        FROM users
        WHERE id = ?
    `

	var user m.User

	err := r.db.QueryRowContext(ctx, query, id).Scan(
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

func (r userRepository) UpdateUser(id int, email, username string, ctx context.Context) error {
	query := `
        UPDATE users
        SET email = ?, username = ?
        WHERE id = ?
    `

	_, err := r.db.ExecContext(ctx, query, email, username, id)
	if err != nil {
		return fmt.Errorf("%w: failed to update user: %w", m.ErrInternalIssue, err)
	}

	return nil
}

func (r userRepository) UpdatePassword(id int, passwordHash string, ctx context.Context) error {
	query := `
        UPDATE users
        SET password_hash = ?
        WHERE id = ?
    `

	_, err := r.db.ExecContext(ctx, query, passwordHash, id)
	if err != nil {
		return fmt.Errorf("%w: failed to update password: %w", m.ErrInternalIssue, err)
	}

	return nil
}
