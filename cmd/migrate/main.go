package main

import (
	"fmt"
	"log"
	"os"

	"forum/db"
)

const (
	OK            = 0
	GENERAL_ERROR = 1
)

func main() {
	exitCode, err := run(os.Args)
	if err != nil {
		log.Println(err)
	}
	os.Exit(exitCode)
}

func run(args []string) (int, error) {
	if len(args) < 2 || args[1] != "up" {
		return GENERAL_ERROR, fmt.Errorf("usage: go run ./cmd/migrate up")
	}

	dbPath := os.Getenv("DB_PATH")
	if dbPath == "" {
		dbPath = "forum.db"
	}

	database, err := db.OpenDB(dbPath)
	if err != nil {
		return GENERAL_ERROR, fmt.Errorf("failed to open database: %w", err)
	}
	defer database.Close()

	if err := db.Migrate(database); err != nil {
		return GENERAL_ERROR, fmt.Errorf("migration failed: %w", err)
	}

	if err := db.SeedCategories(database); err != nil {
		return GENERAL_ERROR, fmt.Errorf("failed to seed categories: %w", err)
	}

	log.Println("All migrations applied successfully!")

	return OK, nil
}
