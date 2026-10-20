package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	m "forum/models"
)

func (r categoryRepository) GetAll(ctx context.Context) ([]m.Category, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name FROM categories ORDER BY name`)
	if err != nil {
		return nil, fmt.Errorf("%w: get categories: %w", m.ErrInternalIssue, err)
	}
	defer rows.Close()

	categories := make([]m.Category, 0)
	for rows.Next() {
		var category m.Category
		if err := rows.Scan(&category.ID, &category.Name); err != nil {
			return nil, fmt.Errorf("%w: scan category: %w", m.ErrInternalIssue, err)
		}
		categories = append(categories, category)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: read categories: %w", m.ErrInternalIssue, err)
	}
	return categories, nil
}

func (r categoryRepository) FindByID(id int, ctx context.Context) (m.Category, error) {
	var category m.Category
	err := r.db.QueryRowContext(ctx, `SELECT id, name FROM categories WHERE id = ?`, id).Scan(
		&category.ID,
		&category.Name,
	)
	if errors.Is(err, sql.ErrNoRows) {
		return m.Category{}, m.ErrCategoryNotFound
	}
	if err != nil {
		return m.Category{}, fmt.Errorf("%w: find category: %w", m.ErrInternalIssue, err)
	}
	return category, nil
}
