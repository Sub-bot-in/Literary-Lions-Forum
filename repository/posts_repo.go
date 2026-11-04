package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	m "forum/models"
	"strings"
)

func (r postRepository) CreatePost(post m.Post, categoryIDs []int, ctx context.Context) (m.Post, error) {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return m.Post{}, err
	}

	defer tx.Rollback()

	query := `
		INSERT INTO posts (user_id, title, content)
		VALUES (?,?,?)
		RETURNING id, user_id, title, content, created_at
	`

	var createdPost m.Post

	err = tx.QueryRowContext(ctx, query, post.UserID, post.Title, post.Content).Scan(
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

func (r postRepository) GetAllPosts(size, offset, userID int, ctx context.Context) ([]m.PostView, error) {
	return r.getPosts(size, offset, 0, userID, m.SortNewest, m.SearchQuery{}, ctx)
}

func (r postRepository) GetPostsByCategory(categoryID, size, offset, userID int, sort m.PostSort, ctx context.Context) ([]m.PostView, error) {
	return r.getPosts(size, offset, categoryID, userID, sort, m.SearchQuery{}, ctx)
}

func (r postRepository) SearchPosts(query m.SearchQuery, size, offset, userID int, sort m.PostSort, ctx context.Context) ([]m.PostView, error) {
	return r.getPosts(size, offset, 0, userID, sort, query, ctx)
}

const (
	wordCondition  = ` AND (posts.title LIKE ? OR posts.content LIKE ?)`
	exactCondition = ` AND (instr(posts.title, ?) > 0 OR instr(posts.content, ?) > 0)`
)

func searchConditions(query m.SearchQuery) (string, []any) {
	var sql strings.Builder
	var args []any
	for _, term := range query.Terms {
		if query.Exact {
			sql.WriteString(exactCondition)
			args = append(args, term, term)
		} else {
			sql.WriteString(wordCondition)
			pattern := "%" + term + "%"
			args = append(args, pattern, pattern)
		}
	}
	return sql.String(), args
}

var postOrderBy = map[m.PostSort]string{
	m.SortNewest: "posts.created_at DESC, posts.id DESC",
	m.SortOldest: "posts.created_at ASC, posts.id ASC",
	m.SortLikes:  "likes_count DESC, posts.created_at DESC, posts.id DESC",
}

func (r postRepository) getPosts(size, offset, categoryID, userID int, sort m.PostSort, search m.SearchQuery, ctx context.Context) ([]m.PostView, error) {
	orderBy, ok := postOrderBy[sort]
	if !ok {
		return nil, fmt.Errorf("%w: unknown post sort %q", m.ErrInvalidInput, sort)
	}
	searchSQL, searchArgs := searchConditions(search)
	query := `
        SELECT posts.id, posts.title, posts.content, posts.created_at,
               users.username, COUNT(comments.id),
               (SELECT COUNT(*) FROM post_reactions WHERE post_id = posts.id AND value = 1) AS likes_count,
               (SELECT COUNT(*) FROM post_reactions WHERE post_id = posts.id AND value = -1),
               COALESCE((SELECT value FROM post_reactions WHERE post_id = posts.id AND user_id = ?), 0)
        FROM posts
        JOIN users ON posts.user_id = users.id
        LEFT JOIN comments ON comments.post_id = posts.id
        WHERE (? = 0 OR EXISTS (
            SELECT 1 FROM post_categories
            WHERE post_categories.post_id = posts.id
              AND post_categories.category_id = ?
        ))` + searchSQL + `
        GROUP BY posts.id, posts.title, posts.content, posts.created_at, users.username
        ORDER BY ` + orderBy + `
        LIMIT ? OFFSET ?
    `

	args := append([]any{userID, categoryID, categoryID}, searchArgs...)
	args = append(args, size, offset)

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to get posts: %w", m.ErrInternalIssue, err)
	}
	defer rows.Close()

	var posts []m.PostView
	var postIDs []int

	for rows.Next() {
		var post m.PostView

		err := rows.Scan(
			&post.ID,
			&post.Title,
			&post.Content,
			&post.CreatedAt,
			&post.Username,
			&post.CommentsCount,
			&post.Reactions.Summary.Likes,
			&post.Reactions.Summary.Dislikes,
			&post.Reactions.Summary.UserReaction,
		)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to scan post: %w", m.ErrInternalIssue, err)
		}

		posts = append(posts, post)
		postIDs = append(postIDs, post.ID)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: failed to read posts: %w", m.ErrInternalIssue, err)
	}

	// Finish the first query before loading categories.
	if err := rows.Close(); err != nil {
		return nil, fmt.Errorf("%w: failed to close rows: %w", m.ErrInternalIssue, err)
	}

	// Get categories for all posts in one query.
	categoriesByPost, err := r.GetCategoriesForPosts(postIDs, ctx)
	if err != nil {
		return nil, err
	}

	// Assign categories to each post.
	for i := range posts {
		posts[i].Categories = categoriesByPost[posts[i].ID]
	}

	return posts, nil
}

func (r postRepository) GetCategoriesForPosts(postIDs []int, ctx context.Context) (map[int][]m.Category, error) {
	result := make(map[int][]m.Category)

	if len(postIDs) == 0 {
		return result, nil
	}

	placeholders := make([]string, len(postIDs))
	args := make([]any, len(postIDs))

	for i, id := range postIDs {
		placeholders[i] = "?"
		args[i] = id
	}

	query := fmt.Sprintf(`
        SELECT post_categories.post_id, categories.id, categories.name
        FROM post_categories
        JOIN categories ON post_categories.category_id = categories.id
        WHERE post_categories.post_id IN (%s)
        ORDER BY categories.name
    `, strings.Join(placeholders, ", "))

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("%w: failed to get post categories: %w", m.ErrInternalIssue, err)
	}
	defer rows.Close()

	for rows.Next() {
		var postID int
		var category m.Category

		err := rows.Scan(
			&postID,
			&category.ID,
			&category.Name,
		)
		if err != nil {
			return nil, fmt.Errorf("%w: failed to scan category: %w", m.ErrInternalIssue, err)
		}

		result[postID] = append(result[postID], category)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("%w: failed to read categories: %w", m.ErrInternalIssue, err)
	}

	return result, nil
}

func (r postRepository) GetPostByID(id int, ctx context.Context) (m.PostView, error) {
	query := `
        SELECT posts.id, posts.title, posts.content, posts.created_at,
               users.username, COUNT(comments.id)
        FROM posts
        JOIN users ON posts.user_id = users.id
        LEFT JOIN comments ON comments.post_id = posts.id
        WHERE posts.id = ?
        GROUP BY posts.id, posts.title, posts.content, posts.created_at, users.username
    `

	var post m.PostView

	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&post.ID,
		&post.Title,
		&post.Content,
		&post.CreatedAt,
		&post.Username,
		&post.CommentsCount,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return m.PostView{}, m.ErrPostNotFound
	}

	if err != nil {
		return m.PostView{}, fmt.Errorf("%w: failed to get post: %v", m.ErrInternalIssue, err)
	}

	categoriesByPost, err := r.GetCategoriesForPosts([]int{id}, ctx)
	if err != nil {
		return m.PostView{}, err
	}

	post.Categories = categoriesByPost[id]

	return post, nil
}
