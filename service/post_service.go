package service

import (
	"context"
	m "forum/models"
	"strings"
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
		UserID:  userID,
		Title:   input.Title,
		Content: input.Content,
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

func (s *PostService) GetPostsByCategory(categoryID, page, size, userID int, sort m.PostSort, ctx context.Context) (m.Category, []m.PostView, bool, error) {
	offset, err := paginationOffset(page, size)
	if categoryID < 1 || err != nil {
		return m.Category{}, nil, false, m.ErrInvalidInput
	}
	if sort != m.SortNewest && userID == 0 {
		return m.Category{}, nil, false, m.ErrUnauthorized
	}
	category, err := s.categoryRepo.FindByID(categoryID, ctx)
	if err != nil {
		return m.Category{}, nil, false, err
	}
	posts, err := s.repo.GetPostsByCategory(categoryID, size+1, offset, userID, sort, ctx)
	if err != nil {
		return m.Category{}, nil, false, err
	}

	hasNext := len(posts) > size
	if hasNext {
		posts = posts[:size]
	}
	return category, posts, hasNext, nil
}

func (s *PostService) GetAllPosts(page, size, userID int, ctx context.Context) ([]m.PostView, bool, error) {
	offset, err := paginationOffset(page, size)
	if err != nil {
		return nil, false, err
	}
	posts, err := s.repo.GetAllPosts(size+1, offset, userID, ctx)
	if err != nil {
		return nil, false, err
	}

	hasNext := len(posts) > size
	if hasNext {
		posts = posts[:size]
	}
	return posts, hasNext, nil
}

func (s *PostService) SearchPosts(query m.SearchQuery, page, size, userID int, sort m.PostSort, ctx context.Context) ([]m.PostView, bool, error) {
	offset, err := paginationOffset(page, size)
	if err != nil {
		return nil, false, err
	}
	if sort != m.SortNewest && userID == 0 {
		return nil, false, m.ErrUnauthorized
	}
	const EXTRA_POST = 1
	posts, err := s.repo.SearchPosts(query, size+EXTRA_POST, offset, userID, sort, ctx)
	if err != nil {
		return nil, false, err
	}

	hasNext := len(posts) > size
	if hasNext {
		posts = posts[:size]
	}
	return posts, hasNext, nil
}

func paginationOffset(page, size int) (int, error) {
	if page < 1 || size < 1 || size > 100 {
		return 0, m.ErrInvalidInput
	}
	maxInt := int(^uint(0) >> 1)
	if page-1 > maxInt/size {
		return 0, m.ErrInvalidInput
	}
	return (page - 1) * size, nil
}

func (s *PostService) GetPostByID(id int, ctx context.Context) (m.PostView, error) {
	post, err := s.repo.GetPostByID(id, ctx)
	if err != nil {
		return m.PostView{}, err
	}

	return post, nil
}
