package service

import (
	"forum/repository"
	r "forum/repository"
)

type UserService struct {
	repo r.UserRepository
}

type SessionService struct {
	repo r.SessionRepository
}

func NewUserService(repo repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func NewSessionService(repo repository.SessionRepository) *SessionService {
	return &SessionService{
		repo: repo,
	}
}
