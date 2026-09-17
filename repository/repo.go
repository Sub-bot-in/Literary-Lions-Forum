package repository

import (
	"context"
	"database/sql"
	m "forum/models"
)

type userRepository struct {
	db *sql.DB
}

type sessionRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return userRepository{db: db}
}

func NewSessionRepository(db *sql.DB) SessionRepository {
	return sessionRepository{db: db}
}

type UserRepository interface {
	CreateUser(string, string, string, context.Context) (m.User, error)
	FindUserByUsername(string, context.Context) (m.User, error)
	FindUserByEmail(string, context.Context) (m.User, error)
}

type SessionRepository interface {
	CreateSession(m.Session, context.Context) (m.Session, error)
	FindSessionByID(string, context.Context) (m.Session, error)
	DeleteSession(string, context.Context) error
}
