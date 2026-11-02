package service

import (
	"context"
	m "forum/models"
	"time"
	"uuid"
)

func (s *SessionService) CreateSession(userID int, ctx context.Context) (m.Session, error) {
	session := m.Session{
		ID:        uuid.New().String(),
		UserID:    userID,
		ExpiresAt: time.Now().UTC().Add(24 * time.Hour),
	}

	createdSession, err := s.repo.CreateSession(session, ctx)
	if err != nil {
		return m.Session{}, err
	}

	return createdSession, nil
}

func (s *SessionService) FindSessionByID(id string, ctx context.Context) (m.Session, error) {

	session, err := s.repo.FindSessionByID(id, ctx)
	if err != nil {
		return m.Session{}, err
	}

	if session.ExpiresAt.Before(time.Now()) {
		return m.Session{}, m.ErrSessionExpired
	}

	return session, nil
}

func (s *SessionService) FindUserBySessionID(sessionID string, ctx context.Context) (m.AuthUser, error) {
	return s.repo.FindUserBySession(sessionID, time.Now().UTC(), ctx)
}

func (s *SessionService) DeleteSession(sessionID string, ctx context.Context) error {
	return s.repo.DeleteSession(sessionID, ctx)
}
