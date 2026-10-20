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

type PostService struct {
	repo         r.PostRepository
	categoryRepo r.CategoryRepository
}

type CategoryService struct {
	repo r.CategoryRepository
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

func NewPostService(repo r.PostRepository, categoryRepo r.CategoryRepository) *PostService {
	return &PostService{repo: repo, categoryRepo: categoryRepo}
}

func NewCategoryService(repo r.CategoryRepository) *CategoryService {
	return &CategoryService{repo: repo}
}
