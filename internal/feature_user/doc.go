// Package feature_user encapsulates the User and Authentication domain.
// 
// Boundaries:
// This package is completely self-contained. It handles user registration,
// login, password hashing (bcrypt), and stateless JWT generation.
// 
// Dependencies:
// - GORM for database interactions (PostgreSQL).
// - jwt-go for creating the JWT tokens.
// - bcrypt for securely storing passwords.
package feature_user
