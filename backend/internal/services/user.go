package services

import (
	"database/sql"
	"errors"

	"golang.org/x/crypto/bcrypt"
)

type UserService struct {
	db *sql.DB
}

type User struct {
	ID        int    `json:"id"`
	Email     string `json:"email"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
}

func NewUserService(db *sql.DB) *UserService {
	return &UserService{db: db}
}

func (s *UserService) CreateUser(email, password string) (*User, error) {
	// Validate email
	if email == "" {
		return nil, errors.New("email is required")
	}

	// Hash password
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, err
	}

	// Insert user
	query := `INSERT INTO users (email, password_hash) VALUES (?, ?)`
	
	result, err := s.db.Exec(query, email, string(hashedPassword))
	if err != nil {
		return nil, err
	}
	
	userID, err := result.LastInsertId()
	if err != nil {
		return nil, err
	}
	
	// Get created user
	user, err := s.GetUserByID(int(userID))
	if err != nil {
		return nil, err
	}
	
	return user, nil
}

func (s *UserService) GetUserByEmail(email string) (*User, string, error) {
	var user User
	var passwordHash string

	query := `SELECT id, email, password_hash, created_at, updated_at FROM users WHERE email = ?`
	err := s.db.QueryRow(query, email).Scan(
		&user.ID,
		&user.Email,
		&passwordHash,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, "", errors.New("invalid credentials")
		}
		return nil, "", err
	}

	return &user, passwordHash, nil
}

func (s *UserService) GetUserByID(id int) (*User, error) {
	var user User

	query := `SELECT id, email, created_at, updated_at FROM users WHERE id = ?`
	err := s.db.QueryRow(query, id).Scan(
		&user.ID,
		&user.Email,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, err
	}

	return &user, nil
}

func (s *UserService) VerifyPassword(hashedPassword, password string) error {
	return bcrypt.CompareHashAndPassword([]byte(hashedPassword), []byte(password))
}

