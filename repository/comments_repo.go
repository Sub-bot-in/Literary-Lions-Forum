package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	m "forum/models"
)

func (r commentsRepository) CreateComment(comment m.Comment, ctx context.Context) (m.Comment, error) {
	query := `
		INSERT INTO comments (user_id, post_id, content)
		VALUES (?, ?, ?)
		RETURNING id, user_id, post_id, content, created_at
	`

	var createdComment m.Comment

	err := r.db.QueryRowContext(ctx, query, comment.UserID, comment.PostID, comment.Content).Scan(
		&createdComment.ID,
		&createdComment.UserID,
		&createdComment.PostID,
		&createdComment.Content,
		&createdComment.CreatedAt,
	)
	if err != nil {
		return m.Comment{}, fmt.Errorf("%w: something happened during query execution: %w", m.ErrInternalIssue, err)
	}

	return createdComment, nil
}

func (r commentsRepository) GetCommentsByPostID(postID, userID int, ctx context.Context) ([]m.CommentView, error) {
	query := `
		SELECT comments.id, users.username, comments.content, comments.created_at,
		    COUNT(CASE WHEN comment_reactions.value = 1 THEN 1 END),
		    COUNT(CASE WHEN comment_reactions.value = -1 THEN 1 END),
		    COALESCE(MAX(CASE WHEN comment_reactions.user_id = ? THEN comment_reactions.value END), 0)
		FROM comments
		JOIN users ON comments.user_id = users.id
		LEFT JOIN comment_reactions ON comment_reactions.comment_id = comments.id
		WHERE comments.post_id = ?
		GROUP BY comments.id
		ORDER BY comments.created_at ASC
	`

	rows, err := r.db.QueryContext(ctx, query, userID, postID)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to get comments: %w", m.ErrInternalIssue, err)
	}
	defer rows.Close()

	var comments []m.CommentView

	for rows.Next() {
		var comment m.CommentView

		err := rows.Scan(
			&comment.CommentID,
			&comment.Username,
			&comment.Content,
			&comment.CreatedAt,
			&comment.Reactions.Summary.Likes,
			&comment.Reactions.Summary.Dislikes,
			&comment.Reactions.Summary.UserReaction,
		)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to scan comment: %w", m.ErrInternalIssue, err)
		}

		comment.Reactions.TargetID = comment.CommentID
		comments = append(comments, comment)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: failed to read comments: %w", m.ErrInternalIssue, err)
	}

	return comments, nil
}

func (r commentsRepository) GetCommentByID(id int, ctx context.Context) (m.Comment, error) {
	query := `
		SELECT id, user_id, post_id, content, created_at
		FROM comments
		WHERE id = ?
	`

	var comment m.Comment

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&comment.ID,
		&comment.UserID,
		&comment.PostID,
		&comment.Content,
		&comment.CreatedAt,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return m.Comment{}, m.ErrCommentNotFound
	}

	if err != nil {
		return m.Comment{}, fmt.Errorf("%w: failed to get comment: %w", m.ErrInternalIssue, err)
	}

	return comment, nil
}
