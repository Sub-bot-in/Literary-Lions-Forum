package repository

import (
	"context"
	"fmt"
	m "forum/models"
)

func (r reactionsRepository) GetPostReactionSummary(postID, userID int, ctx context.Context) (m.ReactionSummary, error) {
	query := `
		SELECT COUNT(CASE WHEN value = 1 THEN 1 END),
		       COUNT(CASE WHEN value = -1 THEN 1 END),
		       COALESCE(MAX(CASE WHEN user_id = ? THEN value END), 0)
		FROM post_reactions
		WHERE post_id = ?
	`

	var summary m.ReactionSummary
	if err := r.db.QueryRowContext(ctx, query, userID, postID).Scan(
		&summary.Likes,
		&summary.Dislikes,
		&summary.UserReaction,
	); err != nil {
		return m.ReactionSummary{}, fmt.Errorf("%w: failed to get post reaction summary: %w", m.ErrInternalIssue, err)
	}

	return summary, nil
}

func (r reactionsRepository) SetPostReaction(reaction m.PostReaction, ctx context.Context) error {
	query := `
		INSERT INTO post_reactions (post_id, user_id, value)
		VALUES (?, ?, ?)
		ON CONFLICT (post_id, user_id) DO UPDATE SET value = excluded.value
	`

	_, err := r.db.ExecContext(ctx, query, reaction.PostID, reaction.UserID, reaction.Value)
	if err != nil {
		return fmt.Errorf("%w: failed to set post reaction: %w", m.ErrInternalIssue, err)
	}

	return nil
}

func (r reactionsRepository) DeletePostReaction(userID, postID int, ctx context.Context) error {
	query := `DELETE FROM post_reactions WHERE post_id = ? AND user_id = ?`

	_, err := r.db.ExecContext(ctx, query, postID, userID)
	if err != nil {
		return fmt.Errorf("%w: failed to delete post reaction: %w", m.ErrInternalIssue, err)
	}

	return nil
}

func (r reactionsRepository) SetCommentReaction(reaction m.CommentReaction, ctx context.Context) error {
	query := `
		INSERT INTO comment_reactions (comment_id, user_id, value)
		VALUES (?, ?, ?)
		ON CONFLICT (comment_id, user_id) DO UPDATE SET value = excluded.value
	`

	_, err := r.db.ExecContext(ctx, query, reaction.CommentID, reaction.UserID, reaction.Value)
	if err != nil {
		return fmt.Errorf("%w: failed to set comment reaction: %w", m.ErrInternalIssue, err)
	}

	return nil
}

func (r reactionsRepository) DeleteCommentReaction(userID, commentID int, ctx context.Context) error {
	query := `DELETE FROM comment_reactions WHERE comment_id = ? AND user_id = ?`

	_, err := r.db.ExecContext(ctx, query, commentID, userID)
	if err != nil {
		return fmt.Errorf("%w: failed to delete comment reaction: %w", m.ErrInternalIssue, err)
	}

	return nil
}
