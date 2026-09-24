package db

import "database/sql"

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
