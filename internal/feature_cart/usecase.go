package feature_cart

import (
	"context"
	"errors"
)

type cartUseCase struct {
	repo Repository
}

// NewUseCase creates a new Cart UseCase, injecting the Repository dependency.
func NewUseCase(repo Repository) UseCase {
	return &cartUseCase{
		repo: repo,
	}
}

// AddItem handles business rules before sending to Redis.
func (uc *cartUseCase) AddItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be strictly positive")
	}

	// In a full microservice/monolith implementation, we might call a `ProductService` here
	// to verify the product actually exists. However, following the blueprint's instruction
	// for decoupled features, we trust the input here, and allow the Checkout phase to do 
	// the final rigid validation (OCC decrement).
	return uc.repo.AddItem(ctx, userID, productID, quantity)
}

// UpdateItem handles business rules before sending to Redis.
func (uc *cartUseCase) UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be strictly positive (or use remove endpoint)")
	}

	return uc.repo.UpdateItem(ctx, userID, productID, quantity)
}

// RemoveItem completely removes a specific item from the cart.
func (uc *cartUseCase) RemoveItem(ctx context.Context, userID uint, productID uint) error {
	return uc.repo.RemoveItem(ctx, userID, productID)
}

// GetCart retrieves the entire cart.
func (uc *cartUseCase) GetCart(ctx context.Context, userID uint) ([]CartItem, error) {
	return uc.repo.GetCart(ctx, userID)
}

// ClearCart empties the cart.
func (uc *cartUseCase) ClearCart(ctx context.Context, userID uint) error {
	return uc.repo.ClearCart(ctx, userID)
}
