package feature_user

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

// userUseCase is the concrete implementation of the UseCase interface.
type userUseCase struct {
	// repo is injected. This allows us to pass a mocked version during testing.
	repo Repository
}

// NewUseCase is the constructor, enforcing Dependency Injection.
func NewUseCase(repo Repository) UseCase {
	return &userUseCase{
		repo: repo,
	}
}

// Register handles hashing the user's password and asking the repository to save them.
func (uc *userUseCase) Register(ctx context.Context, email, password string) (*User, error) {
	// Bcrypt is an industry standard for hashing passwords. We use DefaultCost.
	// Hashing passwords ensures that even if our database is compromised, passwords remain safe.
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &User{
		Email:        email,
		PasswordHash: string(hashedBytes),
		Role:         "customer", // Default role
	}

	// Persist the user via the Repository interface.
	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, errors.New("failed to create user (email might already exist)")
	}

	return user, nil
}

// Login verifies the user's credentials and generates a stateless JWT.
func (uc *userUseCase) Login(ctx context.Context, email, password string) (string, error) {
	// Step 1: Find the user by their email.
	user, err := uc.repo.FindByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// Step 2: Compare the provided plain-text password against the hashed password in the DB.
	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	// Step 3: Credentials are valid. Generate a stateless JWT token.
	// The token contains Claims (payload data).
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID,                                   // 'sub' (Subject) is the standard claim for User ID.
		"role": user.Role,                                 // Custom claim to pass the role.
		"exp":  time.Now().Add(time.Hour * 24).Unix(),     // Token expires in 24 hours.
	})

	// Fetch our secret from environment variables (this will be 'mock_secret_for_local_dev_only_123' locally).
	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		// Fallback for safety, though we explicitly set it in docker-compose.
		secret = "fallback_secret" 
	}

	// Sign the token with our secure secret key.
	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	// Return the raw token string so the HTTP handler can inject it into a Cookie.
	return tokenString, nil
}

func (uc *userUseCase) GetUserByID(ctx context.Context, id uint) (*User, error) {
	return uc.repo.FindByID(ctx, id)
}
