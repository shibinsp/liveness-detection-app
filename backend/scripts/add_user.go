package main

import (
	"database/sql"
	"fmt"
	"log"
	"os"

	"liveness-backend/internal/database"

	_ "github.com/mattn/go-sqlite3"
	"golang.org/x/crypto/bcrypt"
)

func main() {
	email := "shibin@gmail.com"
	password := "1234567"

	if len(os.Args) > 1 {
		email = os.Args[1]
	}	
	if len(os.Args) > 2 {
		password = os.Args[2]
	}

	// Initialize database
	dbPath := "./data/liveness.db"
	if envPath := os.Getenv("DATABASE_PATH"); envPath != "" {
		dbPath = envPath
	}

	db, err := database.Initialize(dbPath)
	if err != nil {
		log.Fatalf("Failed to initialize database: %v", err)
	}
	defer db.Close()

	// Check if user already exists
	var existingID int
	err = db.QueryRow("SELECT id FROM users WHERE email = ?", email).Scan(&existingID)
	if err == nil {
		fmt.Printf("❌ User with email %s already exists (ID: %d)\n", email, existingID)
		os.Exit(1)
	} else if err != sql.ErrNoRows {
		log.Fatalf("Error checking user: %v", err)
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("Failed to hash password: %v", err)
	}

	// Insert user
	query := `INSERT INTO users (email, password_hash) VALUES (?, ?)`
	result, err := db.Exec(query, email, string(hashedPassword))
	if err != nil {
		log.Fatalf("Failed to insert user: %v", err)
	}

	userID, err := result.LastInsertId()
	if err != nil {
		log.Fatalf("Failed to get user ID: %v", err)
	}

	fmt.Printf("✅ User created successfully!\n")
	fmt.Printf("   Email: %s\n", email)
	fmt.Printf("   Password: %s\n", password)
	fmt.Printf("   User ID: %d\n", userID)
	fmt.Printf("\nYou can now login with these credentials.\n")
}

