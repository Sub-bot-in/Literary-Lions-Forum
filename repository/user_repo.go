package repository

import (
	"context"
	"fmt"
	"forum/models"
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
		return m.User{}, fmt.Errorf("%w: something happened during query execution: %w", err)
	}

	return user, nil
}

func FindUserByEmail(email string) (models.User, error) {
	return models.User{}, nil
}

func FindUserByUsername(username string) (models.User, error) {
	return models.User{}, nil
}
