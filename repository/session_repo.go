package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	m "forum/models"
	"time"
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

func (r sessionRepository) FindSessionByID(id string, ctx context.Context) (m.Session, error) {
	query := `
		SELECT id, user_id, expires_at
		FROM sessions
		WHERE id = ?
	`

	var session m.Session

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&session.ID,
		&session.UserID,
		&session.ExpiresAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return m.Session{}, m.ErrSessionNotFound
	}

	if err != nil {
		return m.Session{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return session, nil

}

func (r sessionRepository) DeleteSession(id string, ctx context.Context) error {
	_, err := r.db.ExecContext(ctx, `DELETE FROM sessions WHERE id = ?`, id)
	if err != nil {
		return fmt.Errorf("%w: failed to delete session: %w", m.ErrInternalIssue, err)
	}
	return nil
}

func (r sessionRepository) FindUserBySession(sessionID string, now time.Time, ctx context.Context) (m.AuthUser, error) {
	query := `
		SELECT users.id, users.username
		FROM sessions
		JOIN users ON sessions.user_id = users.id
		WHERE sessions.id = ?
		AND sessions.expires_at > ?
	`

	var user m.AuthUser

	err := r.db.QueryRowContext(ctx, query, sessionID, now).Scan(
		&user.ID,
		&user.Username,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return m.AuthUser{}, m.ErrSessionNotFound
	}

	if err != nil {
		return m.AuthUser{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return user, nil
}
