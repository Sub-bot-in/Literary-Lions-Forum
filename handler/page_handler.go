package handler

import (
	"fmt"
	"forum/models"
	"forum/templates"
	"html/template"
	"net/http"
	"time"
)

type ForumPageData struct {
	Username   string
	IsLoggedIn bool

	Categories []models.Category
	Posts      []ForumPost
}

// ForumPost contains a Post together with the information
// needed to display it on the forum page.
type ForumPost struct {
	models.Post

	Username     string
	CategoryName string
	Comments     []ForumComment
}

// ForumComment contains a Comment together with
// the username needed by the template.
type ForumComment struct {
	models.Comment
	Username string
}

func MainPage(w http.ResponseWriter, r *http.Request) {

	// -------------------------------------------------
	// Temporary mock data.
	// Replace this part with SQL/repository calls later.
	// -------------------------------------------------

	now := time.Now()

	users := map[int]string{
		1: "Alice",
		2: "Mark",
		3: "Sophie",
		4: "Daniel",
		5: "Emma",
		6: "Michael",
		7: "Anna",
	}

	categories := []models.Category{
		{
			ID:   1,
			Name: "Books",
		},
		{
			ID:   2,
			Name: "Genres",
		},
		{
			ID:   3,
			Name: "Literary Analysis",
		},
		{
			ID:   4,
			Name: "Character Studies",
		},
		{
			ID:   5,
			Name: "Author Interviews",
		},
		{
			ID:   6,
			Name: "Recommendations",
		},
	}

	postCategories := map[int]int{
		1: 3, // Literary Analysis
		2: 6, // Recommendations
		3: 3, // Literary Analysis
	}

	posts := []models.Post{
		{
			ID:        1,
			UserID:    1,
			Title:     "What did you think about the ending?",
			Content:   "I have just finished the final chapter and I'm not sure how I feel about the ending. Was the protagonist actually free, or was it another form of imprisonment?",
			CreatedAt: now.Add(-2 * time.Hour),
			Likes:     12,
			Dislikes:  1,
		},

		{
			ID:        2,
			UserID:    4,
			Title:     "Books similar to The Name of the Rose?",
			Content:   "I'm looking for historical mysteries with strong philosophical or literary elements. Any recommendations?",
			CreatedAt: now.Add(-5 * time.Hour),
			Likes:     8,
			Dislikes:  0,
		},

		{
			ID:        3,
			UserID:    6,
			Title:     "The role of unreliable narrators",
			Content:   "Which books do you think use unreliable narration particularly well?",
			CreatedAt: now.Add(-24 * time.Hour),
			Likes:     17,
			Dislikes:  2,
		},
	}

	comments := []models.Comment{
		{
			ID:        1,
			UserID:    2,
			PostID:    1,
			Content:   "I think the ending is deliberately ambiguous. The author gives us enough evidence for both interpretations.",
			CreatedAt: now.Add(-90 * time.Minute),
			Likes:     5,
			Dislikes:  0,
		},

		{
			ID:        2,
			UserID:    3,
			PostID:    1,
			Content:   "I interpreted it as freedom. The final scene mirrors the first chapter but with an important difference.",
			CreatedAt: now.Add(-60 * time.Minute),
			Likes:     7,
			Dislikes:  1,
		},

		{
			ID:        3,
			UserID:    5,
			PostID:    2,
			Content:   "Try Umberto Eco's other novels. Foucault's Pendulum might be a good next choice.",
			CreatedAt: now.Add(-4 * time.Hour),
			Likes:     4,
			Dislikes:  0,
		},

		{
			ID:        4,
			UserID:    7,
			PostID:    3,
			Content:   "The Murder of Roger Ackroyd is an obvious classic example.",
			CreatedAt: now.Add(-20 * time.Hour),
			Likes:     9,
			Dislikes:  0,
		},
	}

	// -------------------------------------------------
	// Build data for the HTML template.
	// -------------------------------------------------

	forumPosts := make([]ForumPost, 0, len(posts))

	for _, post := range posts {

		categoryID := postCategories[post.ID]

		categoryName := ""

		for _, category := range categories {
			if category.ID == categoryID {
				categoryName = category.Name
				break
			}
		}

		forumPost := ForumPost{
			Post:         post,
			Username:     users[post.UserID],
			CategoryName: categoryName,
			Comments:     make([]ForumComment, 0),
		}

		for _, comment := range comments {

			if comment.PostID != post.ID {
				continue
			}

			forumPost.Comments = append(
				forumPost.Comments,
				ForumComment{
					Comment:  comment,
					Username: users[comment.UserID],
				},
			)
		}

		forumPosts = append(forumPosts, forumPost)
	}

	// -------------------------------------------------
	// Current login state.
	//
	// For now this is hard-coded.
	// Later it should come from the session/cookie.
	// -------------------------------------------------

	data := ForumPageData{
		Username:   "Not Registered",
		IsLoggedIn: false,

		Categories: categories,
		Posts:      forumPosts,
	}

	// -------------------------------------------------
	// Render template.
	// -------------------------------------------------

	tmpl, _ := template.ParseFiles(
		"templates/index.html",
	)

	/*if err != nil {
		http.Error(
			w,
			"Unable to load forum template",
			http.StatusInternalServerError,
		)
		return
	}*/

	err := tmpl.Execute(w, data)
	//tmpl.Execute(w, data)
	if err != nil {
		fmt.Printf("err: %v\n", err)
		//		 RedirectToError(w, r, http.StatusNotFound)
		return
	}

}
func LoginPage(w http.ResponseWriter, r *http.Request) {
	renderAuthPage(w, "templates/login.html")
}

func RegisterPage(w http.ResponseWriter, r *http.Request) {
	renderAuthPage(w, "templates/register.html")
}

func renderAuthPage(w http.ResponseWriter, path string) {
	tmpl, err := template.ParseFiles(path)
	if err != nil {
		http.Error(w, "Unable to load page", http.StatusInternalServerError)
		return
	}
	if err := tmpl.Execute(w, nil); err != nil {
		fmt.Printf("render page: %v\\n", err)
	}
}

func renderPage(w http.ResponseWriter, renderer *templates.Renderer, page string, data any) error {
	body, err := renderer.Render(page, data)
	if err != nil {
		return err
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, err = w.Write(body)
	return err
}
