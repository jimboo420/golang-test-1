package db

import (
	"log"
)

func RunMigrations() error {
	// Create migrations table
	createMigrationsTable := `
	CREATE TABLE IF NOT EXISTS migrations (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		executed_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err := DB.Exec(createMigrationsTable)
	if err != nil {
		return err
	}
	log.Println("Migrations table created successfully")

	// Create members table
	createMembersTable := `
	CREATE TABLE IF NOT EXISTS members (
		id SERIAL PRIMARY KEY,
		name VARCHAR(255) NOT NULL,
		email VARCHAR(255) UNIQUE NOT NULL,
		phone VARCHAR(50),
		membership_type VARCHAR(50) DEFAULT 'basic',
		created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
		updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	);
	`

	_, err = DB.Exec(createMembersTable)
	if err != nil {
		return err
	}
	log.Println("Members table created successfully")

	// Insert sample data (2 rows)
	insertSampleData := `
	INSERT INTO members (name, email, phone, membership_type) VALUES
		('John Doe', 'john.doe@example.com', '555-0101', 'premium'),
		('Jane Smith', 'jane.smith@example.com', '555-0102', 'basic')
	ON CONFLICT (email) DO NOTHING;
	`

	_, err = DB.Exec(insertSampleData)
	if err != nil {
		return err
	}
	log.Println("Sample data inserted successfully")

	return nil
}