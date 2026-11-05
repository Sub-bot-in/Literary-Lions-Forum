package main

import (
	"context"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forum/db"
	h "forum/handler"
	"forum/middleware"
	r "forum/repository"
	s "forum/service"
	view "forum/templates"
)

func main() {
	renderer, err := view.New("templates")
	if err != nil {
		log.Fatal(err)
	}

	// configure database
	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "forum.db"
	}

	database, err := db.OpenDB(dbPath)
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	if err := db.CheckSchemaVersion(database); err != nil {
		log.Fatal(err)
	}

	// configure server address
	appPort := os.Getenv("PORT")
	appUrl := os.Getenv("APP_URL")
	if appPort == "" {
		appPort = "8080"
	}
	if appUrl == "" {
		appUrl = "0.0.0.0"
	}
	appAddr := appUrl + ":" + appPort

	log.Println("Database connected successfully")

	// configure repositories and services
	userRepo := r.NewUserRepository(database)
	sessionRepo := r.NewSessionRepository(database)
	postRepo := r.NewPostRepository(database)
	categoryRepo := r.NewCategoryRepository(database)
	commentsRepo := r.NewCommentsRepository(database)
	reactionsRepo := r.NewReactionsRepository(database)

	userService := s.NewUserService(userRepo)
	sessionService := s.NewSessionService(sessionRepo)
	postService := s.NewPostService(postRepo, categoryRepo)
	categoryService := s.NewCategoryService(categoryRepo)
	commentService := s.NewCommentService(commentsRepo, postRepo)
	reactionService := s.NewReactionService(reactionsRepo, postRepo, commentsRepo)

	//  handlers
	userHandler := h.NewUserHandler(userService, sessionService, renderer)
	postHandler := h.NewPostHandler(
		postService,
		categoryService,
		commentService,
		reactionService,
		renderer,
	)
	categoryHandler := h.NewCategoryHandler(categoryService, postService, renderer)
	pageHandler := h.NewPageHandler(renderer)
	reactionHandler := h.NewReactionHandler(reactionService)
	errorHandler := h.NewErrorHandler(renderer)

	page := func(handler h.AppHandler) http.Handler {
		return middleware.OptionalAuthMiddleware(sessionService, errorHandler.Page(handler))
	}
	authPage := func(handler h.AppHandler) http.Handler {
		return middleware.AuthMiddleware(sessionService, errorHandler.Page(handler))
	}

	// routes and middleware
	mux := http.NewServeMux()

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/forum", http.StatusSeeOther)
	})
	mux.Handle("GET /", page(h.NotFound))
	mux.Handle("POST /", page(h.MethodNotAllowed))
	///  service pages
	mux.HandleFunc("GET /health", h.HealthCheck)

	///  auth pages
	mux.Handle("GET /login", page(pageHandler.LoginPage))
	mux.Handle("GET /register", page(pageHandler.RegisterPage))

	///  auth actions
	mux.Handle("POST /forum/account", h.PlainText(userHandler.CreateAccount))
	mux.Handle("POST /forum/login", h.PlainText(userHandler.Login))
	mux.Handle("POST /logout", errorHandler.Page(userHandler.Logout))

	///  posts
	mux.Handle("GET /forum", page(postHandler.GetAllPosts))
	mux.Handle("GET /search", page(postHandler.Search))
	mux.Handle("GET /posts/{id}", page(postHandler.GetPost))
	mux.Handle("POST /posts", authPage(postHandler.CreatePost))
	mux.Handle("POST /posts/{id}/comments", authPage(postHandler.CreateComment))

	///  categories
	mux.Handle("GET /categories", h.PlainText(categoryHandler.GetAll))
	mux.Handle("GET /categories/{categoryID}", page(categoryHandler.GetByID))

	///  reactions
	mux.Handle("POST /like", authPage(reactionHandler.Like))
	mux.Handle("POST /dislike", authPage(reactionHandler.Dislike))
	mux.Handle("POST /unreact", authPage(reactionHandler.Unreact))

	///  profile
	mux.Handle("GET /profile", authPage(userHandler.ProfilePage))
	mux.Handle("POST /profile/update", authPage(userHandler.UpdateProfile))
	mux.Handle("POST /profile/password", authPage(userHandler.ChangePassword))

	var app http.Handler = mux
	if os.Getenv("RATE_LIMIT") == "off" {
		log.Println("Rate limiter is off (RATE_LIMIT=off)")
	} else {
		app = middleware.RateLimit(mux)
	}

	root := http.NewServeMux()

	staticHandler := http.FileServer(http.Dir("./static"))

	root.Handle("GET /static/", http.StripPrefix("/static/", staticHandler))
	root.Handle("GET /static/{$}", app)
	root.Handle("/", app)

	csrf := http.NewCrossOriginProtection()
	csrf.SetDenyHandler(page(h.Forbidden))

	// configure server
	srv := &http.Server{
		Handler:      csrf.Handler(root),
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// graceful shutdown & start the server
	rootCtx, stop := signal.NotifyContext(
		context.Background(),
		syscall.SIGINT,
		syscall.SIGTERM,
	)
	defer stop()

	ln, err := net.Listen("tcp", appAddr)
	if err != nil {
		log.Fatal(err)
	}
	log.Printf("Server started http://%s", appAddr)

	go func() {
		if err := srv.Serve(ln); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	<-rootCtx.Done()
	shutdownCtx, cancel := context.WithTimeout(
		context.Background(),
		15*time.Second,
	)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Server shutdown error: %v", err)
	}
}
