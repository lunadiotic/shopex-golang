package feature_cart

import (
	"context"
	"errors"
	"fmt"
	
	"shopex/internal/feature_product"
)

type cartUseCase struct {
	repo      Repository
	productUC feature_product.UseCase
}

// NewUseCase creates a new Cart UseCase, injecting the Repository dependency.
func NewUseCase(repo Repository, productUC feature_product.UseCase) UseCase {
	return &cartUseCase{
		repo:      repo,
		productUC: productUC,
	}
}

// AddItem handles business rules before sending to Redis.
func (uc *cartUseCase) AddItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be strictly positive")
	}

	product, err := uc.productUC.GetProduct(ctx, productID)
	if err != nil {
		return fmt.Errorf("failed to fetch product: %w", err)
	}

	// We must also check how many are already in the cart
	cartItems, _ := uc.GetCart(ctx, userID)
	currentQty := 0
	for _, item := range cartItems {
		if item.ProductID == productID {
			currentQty = item.Quantity
			break
		}
	}

	if currentQty + quantity > product.Stock {
		return fmt.Errorf("cannot add %d items, only %d left in stock", quantity, product.Stock)
	}

	return uc.repo.AddItem(ctx, userID, productID, quantity)
}

// UpdateItem handles business rules before sending to Redis.
func (uc *cartUseCase) UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be strictly positive (or use remove endpoint)")
	}

	product, err := uc.productUC.GetProduct(ctx, productID)
	if err != nil {
		return fmt.Errorf("failed to fetch product: %w", err)
	}

	if quantity > product.Stock {
		return fmt.Errorf("cannot update to %d items, only %d left in stock", quantity, product.Stock)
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
