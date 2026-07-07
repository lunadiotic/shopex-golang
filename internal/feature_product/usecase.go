package feature_product

import (
	"context"
	"errors"
)

// productUseCase is the concrete implementation of the UseCase interface.
type productUseCase struct {
	repo Repository
}

// NewUseCase creates a new Product UseCase, injecting the Repository dependency.
func NewUseCase(repo Repository) UseCase {
	return &productUseCase{
		repo: repo,
	}
}

// CreateCategory handles the business rules before passing to the repository.
func (uc *productUseCase) CreateCategory(ctx context.Context, name, description string) (*Category, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}

	category := &Category{
		Name:        name,
		Description: description,
	}

	if err := uc.repo.CreateCategory(ctx, category); err != nil {
		return nil, errors.New("failed to create category (name might already exist)")
	}

	return category, nil
}

// CreateProduct creates a new catalog item.
func (uc *productUseCase) CreateProduct(ctx context.Context, name, description string, price float64, stock int, categoryID uint) (*Product, error) {
	if name == "" {
		return nil, errors.New("product name is required")
	}
	if price <= 0 {
		return nil, errors.New("price must be greater than zero")
	}
	if stock < 0 {
		return nil, errors.New("stock cannot be negative")
	}

	product := &Product{
		Name:        name,
		Description: description,
		Price:       price,
		Stock:       stock,
		CategoryID:  categoryID,
		Version:     1, // Initial OCC version
	}

	if err := uc.repo.CreateProduct(ctx, product); err != nil {
		return nil, errors.New("failed to create product (does the category exist?)")
	}

	return product, nil
}

// ListProducts retrieves the full catalog.
func (uc *productUseCase) ListProducts(ctx context.Context) ([]Product, error) {
	return uc.repo.ListProducts(ctx)
}

// GetProduct retrieves a single product.
func (uc *productUseCase) GetProduct(ctx context.Context, id uint) (*Product, error) {
	return uc.repo.GetProduct(ctx, id)
}

// DecrementStock safely reduces stock, propagating OCC errors back to the caller (e.g. Cart/Checkout).
func (uc *productUseCase) DecrementStock(ctx context.Context, id uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("decrement quantity must be strictly positive")
	}

	// We pass execution down to the repository where the raw OCC SQL is executed.
	err := uc.repo.DecrementStock(ctx, id, quantity)
	if err != nil {
		// We bubble the exact error up (ErrOCCConflict or ErrInsufficientStock)
		// so the HTTP handler can decide if it should return a 409 Conflict or 400 Bad Request.
		return err
	}

	return nil
}

// IncrementStock handles returning stock during an order cancellation.
func (uc *productUseCase) IncrementStock(ctx context.Context, id uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("increment quantity must be strictly positive")
	}

	// We pass execution down to the repository. If OCC conflict occurs, it will bubble up.
	// Since order cancellation happens in the background, we typically want to retry on OCC conflict.
	return uc.repo.IncrementStock(ctx, id, quantity)
}
