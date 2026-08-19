package main

import (
	"database/sql"
	"log"
)

func runMigrations(db *sql.DB) error {
	migrations := []string{
		`
		CREATE TABLE IF NOT EXISTS users (
			id UUID PRIMARY KEY,
			username VARCHAR(255) UNIQUE NOT NULL,
			email VARCHAR(255) UNIQUE NOT NULL,
			password_hash VARCHAR(255) NOT NULL,
			balance DECIMAL(10,2) DEFAULT 0.0,
			is_admin BOOLEAN DEFAULT FALSE,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
			updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
		`,
		`
		CREATE INDEX IF NOT EXISTS idx_users_email ON users(email)
		`,
		`
		CREATE TABLE IF NOT EXISTS transactions (
			id SERIAL PRIMARY KEY,
			user_id UUID REFERENCES users(id),
			amount DECIMAL(10,2) NOT NULL,
			type VARCHAR(50) NOT NULL,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
		`,
		`
		CREATE INDEX IF NOT EXISTS idx_transactions_user_id ON transactions(user_id)
		`,
		`
		CREATE INDEX IF NOT EXISTS idx_transactions_created_at ON transactions(created_at)
		`,
		`
		CREATE TABLE IF NOT EXISTS game_results (
			id SERIAL PRIMARY KEY,
			user_id UUID REFERENCES users(id),
			game_type VARCHAR(50) NOT NULL,
			bet_amount DECIMAL(10,2) NOT NULL,
			win_amount DECIMAL(10,2) DEFAULT 0,
			created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
		`,
		`
		CREATE INDEX IF NOT EXISTS idx_game_results_user_id ON game_results(user_id)
		`,
		`
		CREATE INDEX IF NOT EXISTS idx_game_results_created_at ON game_results(created_at)
		`,
	}

	for _, migration := range migrations {
		if _, err := db.Exec(migration); err != nil {
			log.Printf("Error running migration: %v\n", err)
			return err
		}
	}

	log.Println("✅ Database migrations completed")
	return nil
}
