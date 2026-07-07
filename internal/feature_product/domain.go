package feature_product

import (
	"context"
	"time"

	"gorm.io/gorm"
)

// Category represents a logical grouping of Products.
type Category struct {
	ID          uint           `gorm:"primaryKey"`
	Name        string         `gorm:"uniqueIndex;not null"`
	Description string
	// A Category can have many Products (1-to-many relationship)
	Products    []Product      `gorm:"foreignKey:CategoryID"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

// Product represents an item for sale in the e-commerce system.
type Product struct {
	ID          uint           `gorm:"primaryKey"`
	Name        string         `gorm:"index;not null"`
	Description string
	Price       float64        `gorm:"not null"` // Standard practice: use decimals/float for price
	Stock       int            `gorm:"not null;default:0"`
	
	// Foreign Key to Category
	CategoryID  uint           `gorm:"not null;index"`
	// GORM will automatically fetch the related category if requested
	Category    Category       `gorm:"constraint:OnUpdate:CASCADE,OnDelete:SET NULL;"`

	// OPTIMISTIC CONCURRENCY CONTROL (OCC)
	// This version integer increments on every update. It strictly prevents data races 
	// (e.g., two people buying the last item at the exact same millisecond).
	Version     int            `gorm:"not null;default:1"`
	
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

// ============================================================================
// INTERFACES (Interface-First Design)
// ============================================================================

// Repository defines the abstract database operations for the Catalog.
type Repository interface {
	// CreateCategory inserts a new category into the DB.
	CreateCategory(ctx context.Context, category *Category) error
	
	// CreateProduct inserts a new product into the DB.
	CreateProduct(ctx context.Context, product *Product) error
	
	// ListProducts retrieves all products (with their categories preloaded).
	ListProducts(ctx context.Context) ([]Product, error)
	
	// GetProduct retrieves a single product by ID.
	GetProduct(ctx context.Context, id uint) (*Product, error)

	// DecrementStock safely reduces the stock using OCC. 
	// Returns an error if the stock is insufficient or if an OCC conflict (data race) occurs.
	DecrementStock(ctx context.Context, id uint, quantity int) error

	// IncrementStock safely adds stock back (used during order cancellation).
	IncrementStock(ctx context.Context, id uint, quantity int) error
}

// UseCase defines the business logic operations.
type UseCase interface {
	CreateCategory(ctx context.Context, name, description string) (*Category, error)
	CreateProduct(ctx context.Context, name, description string, price float64, stock int, categoryID uint) (*Product, error)
	ListProducts(ctx context.Context) ([]Product, error)
	GetProduct(ctx context.Context, id uint) (*Product, error)
	
	// DecrementStock is the critical business function for inventory management.
	DecrementStock(ctx context.Context, id uint, quantity int) error

	// IncrementStock returns stock to the inventory.
	IncrementStock(ctx context.Context, id uint, quantity int) error
}
