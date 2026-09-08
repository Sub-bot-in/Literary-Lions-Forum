package repository

import (
	"context"
	"database/sql"
	m "forum/models"
)

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return userRepository{db: db}
}

type UserRepository interface {
	CreateUser(string, string, string, context.Context) (m.User, error)
	FindUserByUsername(string, context.Context) (m.User, error)
	FindUserByEmail(string, context.Context) (m.User, error)
}
