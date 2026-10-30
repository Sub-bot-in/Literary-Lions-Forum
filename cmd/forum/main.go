package main

import (
	"context"
	"html/template"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forum/db"
	h "forum/handler"
	"forum/helper"
	"forum/middleware"
	r "forum/repository"
	s "forum/service"
	view "forum/templates"
)

func main() {
	// configure templates
	funcs := template.FuncMap{
		"lines":   helper.Lines,
		"preview": helper.Preview,
	}
	templates := template.New("").Funcs(funcs)
	var err error

	templates, err = templates.ParseGlob("templates/*.html")
	if err != nil {
		log.Fatal(err)
	}
	templates, err = templates.ParseGlob("templates/partials/*.html")
	if err != nil {
		log.Fatal(err)
	}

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
	log.Printf("Server started http://%s", appAddr)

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
	userHandler := h.NewUserHandler(userService, sessionService)
	postHandler := h.NewPostHandler(
		postService,
		categoryService,
		commentService,
		reactionService,
		templates,
		renderer,
	)
	categoryHandler := h.NewCategoryHandler(categoryService, postService, templates)
	reactionHandler := h.NewReactionHandler(reactionService)

	// routes and middleware
	mux := http.NewServeMux()

	staticHandler := http.FileServer(http.Dir("./static"))

	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/forum", http.StatusSeeOther)
	})
	mux.HandleFunc("GET /login", h.LoginPage)
	mux.HandleFunc("GET /register", h.RegisterPage)
	mux.Handle("POST /logout", h.GlobalErrorHandler(userHandler.Logout))
	mux.HandleFunc("POST /forum/account", h.GlobalErrorHandler(userHandler.CreateAccount))
	mux.HandleFunc("POST /forum/login", h.GlobalErrorHandler(userHandler.Login))
	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.HandleFunc("GET /error", h.ErrorHandler)
	mux.Handle("GET /forum", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.GetAllPosts)))
	mux.Handle("POST /posts", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.CreatePost)))
	mux.HandleFunc("GET /categories", h.GlobalErrorHandler(categoryHandler.GetAll))
	mux.HandleFunc("GET /api/categories/{categoryID}", h.GlobalErrorHandler(categoryHandler.GetJSONByID))
	mux.Handle("GET /categories/{categoryID}", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(categoryHandler.GetByID)))
	mux.Handle("GET /posts/{id}", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.GetPost)))
	mux.Handle("POST /posts/{id}/comments", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.CreateComment)))
	mux.Handle("POST /like", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(reactionHandler.Like)))
	mux.Handle("POST /dislike", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(reactionHandler.Dislike)))
	mux.Handle("POST /unreact", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(reactionHandler.Unreact)))

	// configure server
	srv := &http.Server{
		Addr:         appAddr,
		Handler:      mux,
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
	go func() {
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server error: %v", err)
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
