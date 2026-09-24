package repository

import (
	"context"
	"fmt"
	m "forum/models"
)

func (r postRepository) CreatePost(post m.Post, categoryIDs []int, ctx context.Context) (m.Post, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return m.Post{}, err
	}

	defer tx.Rollback()

	query := `
		INSERT INTO posts (user_id, title, content, created_at)
		VALUES (?,?,?,?)
		RETURNING id, user_id, title, content, created_at
	`

	var createdPost m.Post

	err = tx.QueryRowContext(ctx, query, post.UserID, post.Title, post.Content, post.CreatedAt).Scan(
		&createdPost.ID,
		&createdPost.UserID,
		&createdPost.Title,
		&createdPost.Content,
		&createdPost.CreatedAt,
	)

	if err != nil {
		return m.Post{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	categoryQuery := `
	INSERT INTO post_categories (post_id, category_id)
	VALUES (?, ?)
`
	for _, value := range categoryIDs {
		_, err := tx.ExecContext(ctx, categoryQuery, createdPost.ID, value)
		if err != nil {
			return m.Post{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
		}
	}

	if err := tx.Commit(); err != nil {
		return m.Post{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return createdPost, nil
}

func (r postRepository) GetAllPosts(size, offset int, ctx context.Context) ([]m.PostView, error) {
	query := `
		SELECT posts.id, posts.title, posts.content, users.username, COUNT(comments.id)
		FROM posts
		JOIN users ON posts.user_id = users.id
		LEFT JOIN comments ON comments.post_id = posts.id
		GROUP BY posts.id, posts.title, posts.content, users.username
		ORDER BY posts.created_at DESC
		LIMIT ? OFFSET ?
	`

	rows, err := r.db.QueryContext(ctx, query, size, offset)
	if err != nil {
		return nil, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}
	defer rows.Close()

	var posts []m.PostView

	for rows.Next() {
		var post m.PostView
		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.Username,
			&post.CommentsCount,
		)

		if err != nil {
			return nil, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
		}

		posts = append(posts, post)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return posts, nil
}

func (r postRepository) GetAllCategories(ctx context.Context) ([]m.Category, error) {
	query := `
 		SELECT id, name
   		FROM categories
     	ORDER BY name
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}
	defer rows.Close()

	var categories []m.Category

	for rows.Next() {
		var category m.Category

		err := rows.Scan(
			&category.ID,
			&category.Name,
		)

		if err != nil {
			return nil, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
		}

		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf(
				"%w: something happened during query execution: %w",
				m.ErrInternalIssue,
				err,
			)
		}

		categories = append(categories, category)
	}

	return categories, nil

}
