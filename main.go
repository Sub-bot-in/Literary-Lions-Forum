package main

import (
	"fmt"
	"log"
	"net/http"
	"os"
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

	mux.HandleFunc("GET /health", h.HealthCheck)
	mux.HandleFunc("GET /forum", h.AuthPage)
	mux.HandleFunc("POST /forum/account", h.GlobalErrorHandler(userHandler.CreateAccount))
	mux.HandleFunc("POST /forum/login", h.GlobalErrorHandler(userHandler.Login))

	srv := &http.Server{
		Addr:         appPort,
		Handler:      mux,
		ReadTimeout:  5 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		errMsg := fmt.Sprintf("Server error: %v", err)
		log.Fatal(errMsg)
	}
}
