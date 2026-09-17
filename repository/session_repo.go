package repository

import (
	"context"
	"fmt"
	m "forum/models"
)

func (r sessionRepository) CreateSession(session m.Session, ctx context.Context) (m.Session, error) {

	query := `
		INSERT INTO sessions (id, user_id, expires_at)
		VALUES (?,?,?)
		RETURNING id, user_id, expires_at
	`

	var createdSession m.Session

	err := r.db.QueryRowContext(ctx, query, session.ID, session.UserID, session.ExpiresAt).Scan(
		&createdSession.ID,
		&createdSession.UserID,
		&createdSession.ExpiresAt,
	)
	if err != nil {
		return m.Session{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return createdSession, nil
}

// TODO Find and validate session.
func (r sessionRepository) FindSessionByID(id string, ctx context.Context) (m.Session, error) {
	return m.Session{}, nil
}

// TODO Delete session.
func (r sessionRepository) DeleteSession(id string, ctx context.Context) error {
	return nil
}
