package feature_cart

import (
	"context"
)

// CartItem represents a single item sitting in the user's shopping cart.
// Note: We don't use GORM tags here because this will be serialized to/from Redis, not Postgres.
type CartItem struct {
	ProductID uint `json:"product_id"`
	Quantity  int  `json:"quantity"`
}

// ============================================================================
// INTERFACES (Interface-First Design)
// ============================================================================

// Repository defines abstract data operations for the Cart (implemented via Redis).
type Repository interface {
	// AddItem adds a product to the user's cart (increments quantity).
	AddItem(ctx context.Context, userID uint, productID uint, quantity int) error
	
	// UpdateItem sets the exact quantity of a product in the user's cart.
	UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error
	
	// RemoveItem completely removes a product from the user's cart.
	RemoveItem(ctx context.Context, userID uint, productID uint) error
	
	// GetCart retrieves all items in the user's cart.
	GetCart(ctx context.Context, userID uint) ([]CartItem, error)
	
	// ClearCart empties the user's cart (typically called after successful checkout).
	ClearCart(ctx context.Context, userID uint) error
}

// UseCase defines the business logic.
type UseCase interface {
	AddItem(ctx context.Context, userID uint, productID uint, quantity int) error
	UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error
	RemoveItem(ctx context.Context, userID uint, productID uint) error
	GetCart(ctx context.Context, userID uint) ([]CartItem, error)
	ClearCart(ctx context.Context, userID uint) error
}
