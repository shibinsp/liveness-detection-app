package database

import (
	"database/sql"
	"log"
	"os"
	"path/filepath"
	"sync"

	_ "github.com/mattn/go-sqlite3"
)

var (
	dbInstance *sql.DB
	once       sync.Once
	writeMutex sync.Mutex
)

// Initialize creates and returns a SQLite database connection
func Initialize(dbPath string) (*sql.DB, error) {
	var err error

	once.Do(func() {
		// Create directory if it doesn't exist
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			log.Fatalf("Failed to create database directory: %v", err)
		}

		// Build DSN with PRAGMA settings
		dsn := "file:" + dbPath + "?_journal_mode=WAL&_synchronous=NORMAL&_cache_size=-64000&_foreign_keys=on&_busy_timeout=5000"

		// Open database connection
		dbInstance, err = sql.Open("sqlite3", dsn)
		if err != nil {
			return
		}

		// Configure connection pool for single writer
		dbInstance.SetMaxOpenConns(1)
		dbInstance.SetMaxIdleConns(1)

		// Verify connection
		if err = dbInstance.Ping(); err != nil {
			return
		}

		log.Println("Database connection established successfully")
	})

	return dbInstance, err
}

// GetDB returns the database instance
func GetDB() *sql.DB {
	return dbInstance
}

// WriteLock acquires the write mutex for database operations
func WriteLock() {
	writeMutex.Lock()
}

// WriteUnlock releases the write mutex
func WriteUnlock() {
	writeMutex.Unlock()
}

