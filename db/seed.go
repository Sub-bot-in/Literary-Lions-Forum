package db

import (
	"database/sql"
	_ "embed"
	"errors"
	"fmt"
)

//go:embed seed/demo.sql
var demoSeed string

var ErrDatabaseNotEmpty = errors.New("database already has users, demo seed needs an empty database")

func SeedCategories(db *sql.DB) error {
	query := `
		INSERT OR IGNORE INTO categories (name)
		VALUES
			('Books'),
			('Genres'),
			('Literary Analysis'),
			('Character Studies'),
			('Author Interviews'),
			('Recommendations')
	`

	_, err := db.Exec(query)
	return err
}

func SeedDemo(db *sql.DB) error {
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("failed to begin demo seed transaction: %w", err)
	}
	defer tx.Rollback()

	var hasUsers bool
	if err := tx.QueryRow("SELECT EXISTS(SELECT 1 FROM users)").Scan(&hasUsers); err != nil {
		return fmt.Errorf("failed to check users table: %w", err)
	}
	if hasUsers {
		return ErrDatabaseNotEmpty
	}

	if _, err := tx.Exec(demoSeed); err != nil {
		return fmt.Errorf("failed to insert demo data: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit demo seed: %w", err)
	}

	return nil
}
