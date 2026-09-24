package service

import (
	"context"
	m "forum/models"
	"strings"
	"time"
)

func (s *PostService) CreatePost(userID int, input m.CreatePostInput, ctx context.Context) (m.Post, error) {

	input.Title = strings.TrimSpace(input.Title)
	input.Content = strings.TrimSpace(input.Content)

	if input.Title == "" || input.Content == "" {
		return m.Post{}, m.ErrInvalidInput
	}

	post := m.Post{
		UserID:    userID,
		Title:     input.Title,
		Content:   input.Content,
		CreatedAt: time.Now(),
	}

	createdPost, err := s.repo.CreatePost(post, input.CategoriesIDs, ctx)
	if err != nil {
		return m.Post{}, err
	}
	return createdPost, nil
}

func (s *PostService) GetAllPosts(page, size int, ctx context.Context) ([]m.PostView, error) {
	offset := (page - 1) * size

	posts, err := s.repo.GetAllPosts(size, offset, ctx)
	if err != nil {
		return nil, err
	}

	return posts, nil
}

func (s *PostService) GetAllCategories(ctx context.Context) ([]m.Category, error) {
	return s.repo.GetAllCategories(ctx)
}
