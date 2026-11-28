package db

import (
	"fmt"
)

func ResetDB() error {
	database, err := InitDB()
	if err != nil {
		return fmt.Errorf("initializing database: %w", err)
	}
	defer database.Close()

	fmt.Println("Connected to PostgreSQL.")

	rows, err := database.Query(`
		SELECT
			indexname,
			indexdef
		FROM pg_indexes
		WHERE schemaname = 'public'
		  AND tablename = 'jobs'
		ORDER BY indexname;
	`)
	if err != nil {
		return fmt.Errorf("checking indexes: %w", err)
	}
	defer rows.Close()

	fmt.Println("Indexes in public.jobs:")

	for rows.Next() {
		var name string
		var definition string

		if err := rows.Scan(&name, &definition); err != nil {
			return fmt.Errorf("scanning indexes: %w", err)
		}

		fmt.Printf("Name: %s | Definition: %s\n", name, definition)
	}

	if err := rows.Err(); err != nil {
		return fmt.Errorf("iterating indexes: %w", err)
	}

	return nil
}
