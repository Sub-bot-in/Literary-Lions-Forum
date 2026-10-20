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

	categoryIDs, err := s.validateCategoryIDs(input.CategoriesIDs, ctx)
	if err != nil {
		return m.Post{}, err
	}

	post := m.Post{
		UserID:    userID,
		Title:     input.Title,
		Content:   input.Content,
		CreatedAt: time.Now(),
	}

	createdPost, err := s.repo.CreatePost(post, categoryIDs, ctx)
	if err != nil {
		return m.Post{}, err
	}
	return createdPost, nil
}

// validateCategoryIDs rejects IDs that don't match an existing category
// and drops duplicates, so the DB never sees a bad category link.
func (s *PostService) validateCategoryIDs(ids []int, ctx context.Context) ([]int, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	categories, err := s.categoryRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	valid := make(map[int]bool, len(categories))
	for _, category := range categories {
		valid[category.ID] = true
	}

	seen := make(map[int]bool, len(ids))
	var result []int
	for _, id := range ids {
		if !valid[id] {
			return nil, m.ErrInvalidInput
		}
		if seen[id] {
			continue
		}
		seen[id] = true
		result = append(result, id)
	}

	return result, nil
}

func (s *PostService) GetPostsByCategory(categoryID, page, size int, ctx context.Context) (m.Category, []m.PostView, error) {
	if categoryID < 1 || page < 1 || size < 1 || size > 100 {
		return m.Category{}, nil, m.ErrInvalidInput
	}
	category, err := s.categoryRepo.FindByID(categoryID, ctx)
	if err != nil {
		return m.Category{}, nil, err
	}
	posts, err := s.repo.GetPostsByCategory(categoryID, size, (page-1)*size, ctx)
	if err != nil {
		return m.Category{}, nil, err
	}
	return category, posts, nil
}

func (s *PostService) GetAllPosts(page, size int, ctx context.Context) ([]m.PostView, error) {
	offset := (page - 1) * size

	posts, err := s.repo.GetAllPosts(size, offset, ctx)
	if err != nil {
		return nil, err
	}

	return posts, nil
}
