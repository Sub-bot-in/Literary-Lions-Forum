package service

import (
	r "forum/repository"
)

type UserService struct {
	repo r.UserRepository
}

type SessionService struct {
	repo r.SessionRepository
}

func NewUserService(repo r.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}

func NewSessionService(repo r.SessionRepository) *SessionService {
	return &SessionService{
		repo: repo,
	}
}
