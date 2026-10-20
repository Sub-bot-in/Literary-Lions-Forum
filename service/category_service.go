package service

import (
	"context"

	m "forum/models"
)

func (s *CategoryService) GetAll(ctx context.Context) ([]m.Category, error) {
	return s.repo.GetAll(ctx)
}

func (s *CategoryService) GetByID(id int, ctx context.Context) (m.Category, error) {
	if id < 1 {
		return m.Category{}, m.ErrInvalidInput
	}
	return s.repo.FindByID(id, ctx)
}
