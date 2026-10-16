package db

import (
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"log"
	"sort"
	"strconv"
	"strings"
)

//go:embed migrations/*.sql
var migrationsFS embed.FS

type migration struct {
	version  int
	filename string
}

func Migrate(db *sql.DB) error {
	// Create the table to track DB versions & migrations
	_, err := db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version INTEGER PRIMARY KEY,
			name TEXT CHECK (length(name) > 0),
			applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
		);
	`)
	if err != nil {
		return fmt.Errorf("failed to create schema_migrations table: %w", err)
	}

	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	currentVersion, err := schemaVersion(db)
	if err != nil {
		return err
	}

	// If the DB version is newer than the migrations, reject DB
	// (e.g., if the app was downgraded but the DB remained unchanged)
	latestKnownV := latestVersion(migrations)

	if currentVersion > latestKnownV {
		return fmt.Errorf("database schema version %d is newer than this binary (newest known migration: %d)", currentVersion, latestKnownV)
	}

	// Apply pending migrations
	for _, m := range migrations {
		if m.version <= currentVersion {
			continue
		}

		log.Printf("Applying migration %s...", m.filename)

		content, err := fs.ReadFile(migrationsFS, "migrations/"+m.filename)
		if err != nil {
			return fmt.Errorf("failed to read migration file %s: %w", m.filename, err)
		}

		tx, err := db.Begin()
		if err != nil {
			return fmt.Errorf("failed to begin transaction for %s: %w", m.filename, err)
		}

		// Execute the migration
		_, err = tx.Exec(string(content))
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to execute migration %s: %w", m.filename, err)
		}

		// Record the migration
		_, err = tx.Exec("INSERT INTO schema_migrations (version, name) VALUES (?, ?)", m.version, m.filename)
		if err != nil {
			tx.Rollback()
			return fmt.Errorf("failed to record migration %s: %w", m.filename, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("failed to commit migration %s: %w", m.filename, err)
		}

		log.Printf("Successfully applied migration %s", m.filename)
	}

	return nil
}

func CheckSchemaVersion(db *sql.DB) error {
	migrations, err := loadMigrations()
	if err != nil {
		return err
	}

	currentVersion, err := schemaVersion(db)
	if err != nil {
		return err
	}

	latestKnownV := latestVersion(migrations)
	if currentVersion != latestKnownV {
		return fmt.Errorf("database schema version %d does not match newest known migration %d, run: go run ./cmd/migrate up", currentVersion, latestKnownV)
	}

	return nil
}

func loadMigrations() ([]migration, error) {
	// Read migration files
	entries, err := fs.ReadDir(migrationsFS, "migrations")
	if err != nil {
		return nil, fmt.Errorf("failed to read migrations directory: %w", err)
	}

	// Parse and sort files
	var migrations []migration

	for _, entry := range entries {
		if entry.IsDir() {
			return nil, fmt.Errorf("error: '%s' is a directory, but we neeed a migration file", entry.Name())
		}

		if !strings.HasSuffix(entry.Name(), ".sql") {
			return nil, fmt.Errorf("error: migration '%s' has wrong file extension", entry.Name())
		}

		parts := strings.SplitN(entry.Name(), "_", 2)
		if len(parts) != 2 {
			return nil, fmt.Errorf("error: migration '%s' has wrong name format", entry.Name())
		}

		version, err := strconv.Atoi(parts[0])
		if err != nil {
			return nil, fmt.Errorf("error: migration '%s' has wrong name format", entry.Name())
		}

		migrName := strings.TrimSuffix(parts[1], ".sql")
		if !isValidMigrationName(migrName) {
			return nil, fmt.Errorf("error: migration '%s' has wrong name format", entry.Name())
		}

		migrations = append(migrations, migration{
			version:  version,
			filename: entry.Name(),
		})
	}

	sort.Slice(migrations, func(i, j int) bool {
		return migrations[i].version < migrations[j].version
	})

	return migrations, nil
}

func isValidMigrationName(name string) bool {
	letters := 0
	for _, r := range name {
		switch {
		case r >= 'a' && r <= 'z', r >= 'A' && r <= 'Z':
			letters++
		case !(r >= '0' && r <= '9' || r == '_'):
			return false
		}
	}

	return letters >= 2
}

func schemaVersion(db *sql.DB) (int, error) {
	var version int
	err := db.QueryRow("SELECT COALESCE(MAX(version), 0) FROM schema_migrations").Scan(&version)
	if err != nil {
		return 0, fmt.Errorf("failed to get current migration version: %w", err)
	}

	return version, nil
}

func latestVersion(migrations []migration) int {
	if len(migrations) == 0 {
		return 0
	}

	return migrations[len(migrations)-1].version
}
