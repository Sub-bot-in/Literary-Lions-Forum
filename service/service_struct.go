package service

import "forum/repository"

func NewActorService(repo repository.UserRepository) *UserService {
	return &UserService{
		repo: repo,
	}
}
