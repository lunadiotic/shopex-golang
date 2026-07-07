package feature_user

import (
	"context"

	"gorm.io/gorm"
)

// pgRepository is our concrete implementation of the Repository interface for PostgreSQL.
type pgRepository struct {
	// db holds the GORM database connection pool.
	db *gorm.DB
}

// NewRepository acts as our constructor, enforcing Dependency Injection.
// We pass the active database connection to it, allowing us to swap it easily.
func NewRepository(db *gorm.DB) Repository {
	return &pgRepository{
		db: db,
	}
}

// Create inserts a new User record into the database.
func (r *pgRepository) Create(ctx context.Context, user *User) error {
	// r.db.WithContext(ctx) ensures we respect HTTP timeouts and cancellations.
	// .Create() executes the INSERT statement using GORM.
	return r.db.WithContext(ctx).Create(user).Error
}

// FindByEmail queries the database for a user matching the exact email.
func (r *pgRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	// .Where("email = ?", email) safely parameterizes the query to prevent SQL injection.
	// .First(&user) attempts to find a single record and loads it into our struct.
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		// If no record is found, GORM returns gorm.ErrRecordNotFound.
		return nil, err
	}
	return &user, nil
}

func (r *pgRepository) FindByID(ctx context.Context, id uint) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).First(&user, id).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
