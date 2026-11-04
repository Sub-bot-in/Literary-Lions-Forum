package handler

import (
	"forum/helper"
	"forum/middleware"
	m "forum/models"
	"net/http"
	"strconv"
)

func (h *PostHandler) CreatePost(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	input := m.CreatePostInput{
		Title:   r.FormValue("title"),
		Content: r.FormValue("content"),
	}

	categoryValues := r.Form["category_id"]

	for _, value := range categoryValues {
		categoryID, err := strconv.Atoi(value)
		if err != nil {
			return m.ErrInvalidInput
		}
		input.CategoriesIDs = append(input.CategoriesIDs, categoryID)
	}

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	_, err := h.service.CreatePost(user.ID, input, ctx)
	if err != nil {
		return err
	}

	http.Redirect(w, r, "/forum", http.StatusSeeOther)
	return nil
}

func (h *PostHandler) GetAllPosts(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	page, size, err := helper.GetPaginationParams(r)
	if err != nil {
		return m.ErrInvalidInput
	}

	user, loggedIn := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	userID := 0
	if loggedIn {
		userID = user.ID
	}

	posts, hasNext, err := h.service.GetAllPosts(page, size, userID, ctx)
	if err != nil {
		return err
	}
	for i := range posts {
		posts[i].Reactions.IsLoggedIn = loggedIn
		posts[i].Reactions.IsPost = true
		posts[i].Reactions.TargetID = posts[i].ID
		posts[i].Reactions.ReturnTo = r.URL.RequestURI()
	}

	categories, err := h.categoryService.GetAll(ctx)
	if err != nil {
		return err
	}

	data := m.ForumPageData{
		IsLoggedIn: loggedIn,
		Posts:      posts,
		Categories: categories,
		Pagination: helper.NewPaginationData("/forum", r.URL.Query(), page, size, hasNext),
	}

	if loggedIn {
		data.Username = user.Username
	}

	return renderPage(w, h.renderer, "main_page", data)
}

func (h *PostHandler) Search(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	page, size, err := helper.GetPaginationParams(r)
	if err != nil {
		return m.ErrInvalidInput
	}
	sort, err := helper.GetSortParam(r)
	if err != nil {
		return m.ErrInvalidInput
	}
	terms, err := helper.GetSearchTerms(r)
	if err != nil {
		return m.ErrInvalidInput
	}

	user, loggedIn := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	userID := 0
	if loggedIn {
		userID = user.ID
	}

	data := m.SearchPageData{
		IsLoggedIn: loggedIn,
		Query:      r.URL.Query().Get("q"),
		Exact:      helper.IsExactSearch(r),
		Searched:   len(terms) > 0,
		Sort:       sort,
	}
	if loggedIn {
		data.Username = user.Username
	}

	if data.Searched {
		posts, hasNext, err := h.service.SearchPosts(terms, page, size, userID, sort, ctx)
		if err != nil {
			return err
		}
		for i := range posts {
			posts[i].Reactions.IsLoggedIn = loggedIn
			posts[i].Reactions.IsPost = true
			posts[i].Reactions.TargetID = posts[i].ID
			posts[i].Reactions.ReturnTo = r.URL.RequestURI()
		}
		data.Posts = posts
		data.Pagination = helper.NewPaginationData("/search", r.URL.Query(), page, size, hasNext)
	}

	return renderPage(w, h.renderer, "search", data)
}

func (h *PostHandler) GetPost(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		return m.ErrBadRequest
	}

	post, err := h.service.GetPostByID(id, ctx)
	if err != nil {
		return err
	}

	user, loggedIn := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	userID := 0
	if loggedIn {
		userID = user.ID
	}

	comments, err := h.commentService.GetCommentsByPostID(id, userID, ctx)
	if err != nil {
		return err
	}
	for i := range comments {
		comments[i].Reactions.IsLoggedIn = loggedIn
		comments[i].Reactions.ReturnTo = r.URL.RequestURI()
	}

	postReactionSummary, err := h.reactionService.GetPostReactionSummary(id, userID, ctx)
	if err != nil {
		return err
	}
	post.Reactions = m.ReactionControls{
		Summary:    postReactionSummary,
		IsLoggedIn: loggedIn,
		IsPost:     true,
		TargetID:   id,
		ReturnTo:   r.URL.RequestURI(),
	}

	data := m.PostPageData{
		IsLoggedIn: loggedIn,
		Post:       post,
		Comments:   comments,
	}

	if loggedIn {
		data.Username = user.Username
	}

	return renderPage(w, h.renderer, "post", data)
}

func (h *PostHandler) CreateComment(w http.ResponseWriter, r *http.Request) error {
	ctx := r.Context()

	postID, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || postID <= 0 {
		return m.ErrBadRequest
	}

	user, ok := ctx.Value(middleware.AuthUserKey).(m.AuthUser)
	if !ok {
		return m.ErrUnauthorized
	}

	_, err = h.commentService.CreateComment(user.ID, postID, r.FormValue("content"), ctx)
	if err != nil {
		return err
	}

	http.Redirect(w, r, "/posts/"+strconv.Itoa(postID), http.StatusSeeOther)
	return nil
}
