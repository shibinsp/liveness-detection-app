package database

import (
	"database/sql"
	"log"
)

// RunMigrations executes all database migrations
func RunMigrations(db *sql.DB) error {
	migrations := []struct {
		name string
		sql  string
	}{
		{
			name: "create_schema_migrations_table",
			sql: `
				CREATE TABLE IF NOT EXISTS schema_migrations (
					version INTEGER PRIMARY KEY,
					applied_at DATETIME DEFAULT CURRENT_TIMESTAMP
				);
			`,
		},
		{
			name: "create_users_table",
			sql: `
				CREATE TABLE IF NOT EXISTS users (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					email TEXT UNIQUE NOT NULL,
					password_hash TEXT NOT NULL,
					created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
					updated_at DATETIME DEFAULT CURRENT_TIMESTAMP
				);
				CREATE INDEX IF NOT EXISTS idx_users_email ON users(email);
			`,
		},
		{
			name: "create_liveness_sessions_table",
			sql: `
				CREATE TABLE IF NOT EXISTS liveness_sessions (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					user_id INTEGER NOT NULL,
					result TEXT NOT NULL CHECK(result IN ('real', 'fake')),
					confidence REAL NOT NULL,
					timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
					metadata TEXT,
					FOREIGN KEY(user_id) REFERENCES users(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON liveness_sessions(user_id);
				CREATE INDEX IF NOT EXISTS idx_sessions_timestamp ON liveness_sessions(timestamp);
			`,
		},
		{
			name: "create_detection_logs_table",
			sql: `
				CREATE TABLE IF NOT EXISTS detection_logs (
					id INTEGER PRIMARY KEY AUTOINCREMENT,
					session_id INTEGER NOT NULL,
					frame_number INTEGER NOT NULL,
					detection_result TEXT CHECK(detection_result IN ('real', 'fake')),
					confidence_score REAL,
					timestamp DATETIME DEFAULT CURRENT_TIMESTAMP,
					FOREIGN KEY(session_id) REFERENCES liveness_sessions(id) ON DELETE CASCADE
				);
				CREATE INDEX IF NOT EXISTS idx_logs_session_id ON detection_logs(session_id);
			`,
		},
	}

	for _, migration := range migrations {
		if err := runMigration(db, migration.name, migration.sql); err != nil {
			return err
		}
	}

	log.Println("All migrations completed successfully")
	return nil
}

func runMigration(db *sql.DB, name, sql string) error {
	// Check if migration already applied
	var version int
	err := db.QueryRow("SELECT version FROM schema_migrations WHERE version = (SELECT MAX(version) FROM schema_migrations)").Scan(&version)
	
	// If no migrations exist, version will be 0, which is fine
	if err != nil && err != sql.ErrNoRows {
		log.Printf("Checking migration status: %v", err)
	}

	// For simplicity, we'll just execute all migrations
	// In production, you'd want to track which migrations have been applied
	tx, err := db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if _, err := tx.Exec(sql); err != nil {
		return err
	}

	// Record migration (simplified - in production, use version numbers)
	if _, err := tx.Exec("INSERT OR IGNORE INTO schema_migrations (version, applied_at) VALUES (?, CURRENT_TIMESTAMP)", len(migrations)); err != nil {
		return err
	}

	if err := tx.Commit(); err != nil {
		return err
	}

	log.Printf("Migration applied: %s", name)
	return nil
}

