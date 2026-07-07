package feature_order

import (
	"context"

	"gorm.io/gorm"
)

type pgRepository struct {
	db *gorm.DB
}

// NewRepository creates a new Postgres repository for orders.
func NewRepository(db *gorm.DB) Repository {
	return &pgRepository{
		db: db,
	}
}

// ExecuteTx executes a function within a database transaction.
// If the function returns an error, the transaction is rolled back.
func (r *pgRepository) ExecuteTx(ctx context.Context, fn func(txRepo Repository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// We create a new instance of the repository bound to this specific transaction
		txRepo := &pgRepository{db: tx}
		return fn(txRepo)
	})
}

func (r *pgRepository) CreateOrder(ctx context.Context, order *Order) error {
	// GORM will automatically create the associated OrderItems due to the struct setup.
	return r.db.WithContext(ctx).Create(order).Error
}

func (r *pgRepository) UpdateOrderStatus(ctx context.Context, orderID uint, status OrderStatus) error {
	return r.db.WithContext(ctx).Model(&Order{}).Where("id = ?", orderID).Update("status", status).Error
}

func (r *pgRepository) GetOrder(ctx context.Context, orderID uint) (*Order, error) {
	var order Order
	// Preload the items
	err := r.db.WithContext(ctx).Preload("Items").First(&order, orderID).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *pgRepository) ListUserOrders(ctx context.Context, userID uint) ([]Order, error) {
	var orders []Order
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Preload("Items").Order("created_at desc").Find(&orders).Error
	return orders, err
}
