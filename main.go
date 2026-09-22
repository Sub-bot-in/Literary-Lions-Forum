package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"forum/db"
	h "forum/handler"
	r "forum/repository"
	s "forum/service"
)

func main() {
	database, err := db.OpenDB("forum.db")
	if err != nil {
		log.Fatal(err)
	}
	defer database.Close()

	err = db.CreateTables(database)
	if err != nil {
		log.Fatal(err)
	}

	appPort := ":" + os.Getenv("PORT")
	if appPort == ":" {
		appPort = ":8080"
	}

	log.Println("Database initialized successfully")
	log.Printf("Server started %s", appPort)

	userRepo := r.NewUserRepository(database)
	sessionRepo := r.NewSessionRepository(database)

	userService := s.NewUserService(userRepo)
	sessionService := s.NewSessionService(sessionRepo)

	userHandler := h.NewUserHandler(userService, sessionService)

	mux := http.NewServeMux()

	staticHandler := http.FileServer(http.Dir("./static"))

	// 3. Register the handler to your custom mux, stripping the path prefix
	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler))

	mux.HandleFunc("GET /forum", h.MainPage)
	mux.HandleFunc("GET /login", h.AuthPage)
	mux.HandleFunc("POST /forum/account", h.GlobalErrorHandler(userHandler.CreateAccount))
	mux.HandleFunc("POST /forum/login", h.GlobalErrorHandler(userHandler.Login))
	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.HandleFunc("GET /error",  h.ErrorHandler)

	

	srv := &http.Server{
		Addr:         appPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}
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
