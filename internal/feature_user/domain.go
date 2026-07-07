// Package feature_user defines the domain and interfaces for our User feature.
package feature_user

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// User represents the core entity for our authentication system.
// It maps directly to the 'users' table via GORM tags.
type User struct {
	// ID is the primary key.
	ID uint `gorm:"primaryKey"`
	// Email must be unique and is used for login.
	Email string `gorm:"uniqueIndex;not null"`
	// PasswordHash stores the securely hashed bcrypt password (never plain text!).
	PasswordHash string `gorm:"not null"`
	// Role defines user permissions (e.g., 'customer', 'admin').
	Role string `gorm:"default:'customer'"`
	// CreatedAt and UpdatedAt are automatically managed by GORM.
	CreatedAt time.Time
	UpdatedAt time.Time
	// DeletedAt allows for soft deletes (user is marked deleted but kept in DB).
	DeletedAt gorm.DeletedAt `gorm:"index"`
}

// ============================================================================
// INTERFACES (Interface-First Design)
// Defining these first allows us to strictly mock dependencies for testing.
// ============================================================================

// Repository defines the abstract database operations for the User entity.
type Repository interface {
	// Create inserts a new User into the database.
	Create(ctx context.Context, user *User) error
	// FindByEmail retrieves a User by their unique email address.
	FindByEmail(ctx context.Context, email string) (*User, error)
	// FindByID retrieves a User by their primary key.
	FindByID(ctx context.Context, id uint) (*User, error)
}

// UseCase defines the business logic operations for the User feature.
// It does NOT know about HTTP handlers or Gin contexts.
type UseCase interface {
	// Register creates a new user, hashes their password, and returns the User object.
	Register(ctx context.Context, email, password string) (*User, error)
	// Login verifies credentials and returns a signed JWT token string.
	Login(ctx context.Context, email, password string) (string, error)
	// GetUserByID fetches a user by their ID.
	GetUserByID(ctx context.Context, id uint) (*User, error)
}
