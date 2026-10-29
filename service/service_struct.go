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

type CommentService struct {
	repo     r.CommentsRepository
	postRepo r.PostRepository
}

type ReactionService struct {
	repo        r.ReactionsRepository
	postRepo    r.PostRepository
	commentRepo r.CommentsRepository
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

func NewCommentService(repo r.CommentsRepository, postRepo r.PostRepository) *CommentService {
	return &CommentService{repo: repo, postRepo: postRepo}
}

func NewReactionService(repo r.ReactionsRepository, postRepo r.PostRepository, commentRepo r.CommentsRepository) *ReactionService {
	return &ReactionService{repo: repo, postRepo: postRepo, commentRepo: commentRepo}
}
