package feature_product

import (
	"context"
	"errors"

	"gorm.io/gorm"
)

// ErrOCCConflict is explicitly returned when a data race is prevented by the Version check.
var ErrOCCConflict = errors.New("optimistic concurrency conflict: the product was updated by another transaction, please retry")
var ErrInsufficientStock = errors.New("insufficient stock")

// pgRepository is our concrete Postgres implementation.
type pgRepository struct {
	db *gorm.DB
}

// NewRepository acts as our constructor for Dependency Injection.
func NewRepository(db *gorm.DB) Repository {
	return &pgRepository{
		db: db,
	}
}

// CreateCategory inserts a new category.
func (r *pgRepository) CreateCategory(ctx context.Context, category *Category) error {
	return r.db.WithContext(ctx).Create(category).Error
}

// CreateProduct inserts a new product.
func (r *pgRepository) CreateProduct(ctx context.Context, product *Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

// ListProducts retrieves all products and explicitly preloads the Category data.
func (r *pgRepository) ListProducts(ctx context.Context) ([]Product, error) {
	var products []Product
	// Preload("Category") tells GORM to fetch the related Category for each Product (JOIN/Subquery).
	err := r.db.WithContext(ctx).Preload("Category").Find(&products).Error
	return products, err
}

// GetProduct retrieves a single product by ID.
func (r *pgRepository) GetProduct(ctx context.Context, id uint) (*Product, error) {
	var product Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	if err != nil {
		return nil, err
	}
	return &product, nil
}

// DecrementStock is the cornerstone of this module. It safely reduces stock using Optimistic Concurrency Control (OCC).
func (r *pgRepository) DecrementStock(ctx context.Context, id uint, quantity int) error {
	// First, fetch the current product state so we know the current stock and Version.
	var product Product
	if err := r.db.WithContext(ctx).First(&product, id).Error; err != nil {
		return err // Product not found or db error
	}

	// Application-level check: do we even have enough stock?
	if product.Stock < quantity {
		return ErrInsufficientStock
	}

	// EXECUTE OCC DECREMENT
	// We execute an UPDATE statement, but we add `Version = current_version` to the WHERE clause.
	// We also increment the version in the SET clause (`Version = Version + 1`).
	result := r.db.WithContext(ctx).
		Model(&Product{}).
		Where("id = ? AND version = ?", id, product.Version).
		Updates(map[string]interface{}{
			"stock":   gorm.Expr("stock - ?", quantity),
			"version": gorm.Expr("version + 1"),
		})

	// If a database error occurred, return it.
	if result.Error != nil {
		return result.Error
	}

	// OCC CONFLICT DETECTION
	// If rows affected is 0, it means someone else updated the product (changing the version) 
	// in the milliseconds between our `First()` query and our `Updates()` query!
	// The data race was successfully prevented.
	if result.RowsAffected == 0 {
		return ErrOCCConflict
	}

	return nil
}

// IncrementStock is similar to DecrementStock, but it adds to the stock. It's used to rollback cancellations.
func (r *pgRepository) IncrementStock(ctx context.Context, id uint, quantity int) error {
	var product Product
	if err := r.db.WithContext(ctx).First(&product, id).Error; err != nil {
		return err 
	}

	result := r.db.WithContext(ctx).
		Model(&Product{}).
		Where("id = ? AND version = ?", id, product.Version).
		Updates(map[string]interface{}{
			"stock":   gorm.Expr("stock + ?", quantity),
			"version": gorm.Expr("version + 1"),
		})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return ErrOCCConflict
	}

	return nil
}
