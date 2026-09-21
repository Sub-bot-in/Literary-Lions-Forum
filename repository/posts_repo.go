package repository

import (
	"context"
	m "forum/models"
)

func (r postRepository) CreatePost(post m.Post, ctx context.Context) (m.Post, error) {
	query := `
		INSERT INTO posts (user_id, title, content, created_at)
		VALUES (?,?,?,?)
		RETURNING id, user_id, title, content, created_at
	`

	var createdPost m.Post

	err := r.db.QueryRowContext(ctx, query, post.UserID, post.Title, post.Content, post.CreatedAt).Scan(
		&createdPost.ID,
		&createdPost.UserID,
		&createdPost.Title,
		&createdPost.Content,
		&createdPost.CreatedAt,
	)

	if err != nil {
		return m.Post{}, err
	}

	return createdPost, nil
}
