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

	// routes and middleware
	mux := http.NewServeMux()

	staticHandler := http.FileServer(http.Dir("./static"))

	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler))

	mux.HandleFunc("GET /{$}", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/forum", http.StatusSeeOther)
	})
	///  service pages
	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.Handle("GET /error", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(pageHandler.ErrorPage)))

	///  auth pages
	mux.Handle("GET /login", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(pageHandler.LoginPage)))
	mux.Handle("GET /register", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(pageHandler.RegisterPage)))

	///  auth actions
	mux.HandleFunc("POST /forum/account", h.GlobalErrorHandler(userHandler.CreateAccount))
	mux.HandleFunc("POST /forum/login", h.GlobalErrorHandler(userHandler.Login))
	mux.Handle("POST /logout", h.GlobalErrorHandler(userHandler.Logout))

	///  posts
	mux.Handle("GET /forum", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.GetAllPosts)))
	mux.Handle("GET /search", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.Search)))
	mux.Handle("GET /posts/{id}", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.GetPost)))
	mux.Handle("POST /posts", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.CreatePost)))
	mux.Handle("POST /posts/{id}/comments", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(postHandler.CreateComment)))

	///  categories
	mux.HandleFunc("GET /categories", h.GlobalErrorHandler(categoryHandler.GetAll))
	mux.Handle("GET /categories/{categoryID}", middleware.OptionalAuthMiddleware(sessionService, h.GlobalErrorHandler(categoryHandler.GetByID)))

	///  reactions
	mux.Handle("POST /like", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(reactionHandler.Like)))
	mux.Handle("POST /dislike", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(reactionHandler.Dislike)))
	mux.Handle("POST /unreact", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(reactionHandler.Unreact)))

	///  profile
	mux.Handle("GET /profile", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(userHandler.ProfilePage)))
	mux.Handle("POST /profile/update", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(userHandler.UpdateProfile)))
	mux.Handle("POST /profile/password", middleware.AuthMiddleware(sessionService, h.GlobalErrorHandler(userHandler.ChangePassword)))

	// configure server
	srv := &http.Server{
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
