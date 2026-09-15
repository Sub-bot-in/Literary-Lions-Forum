package main

import (
	"fmt"
	"log"
	"net/http"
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

	log.Println("Database initialized successfully")
	log.Println("Server started :8080")

	userRepo := r.NewUserRepository(database)

	userService := s.NewUserService(userRepo)

	userHandler := h.NewUserHandler(userService)

	mux := http.NewServeMux()

	staticHandler := http.FileServer(http.Dir("./static"))

	// 3. Register the handler to your custom mux, stripping the path prefix
	mux.Handle("/static/", http.StripPrefix("/static/", staticHandler))

	mux.HandleFunc("GET /forum", h.MainPage)
	mux.HandleFunc("GET /login", h.AuthPage)
	mux.HandleFunc("POST /forum/account", h.GlobalErrorHandler(userHandler.CreateAccount))
	mux.HandleFunc("POST /forum/login", h.GlobalErrorHandler(userHandler.Login))

	srv := &http.Server{
		Addr:         ":8080",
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
