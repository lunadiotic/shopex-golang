package feature_order

import (
	"context"
	"time"

	"gorm.io/gorm"
)

type OrderStatus string

const (
	StatusUnpaid    OrderStatus = "UNPAID"
	StatusPaid      OrderStatus = "PAID"
	StatusCancelled OrderStatus = "CANCELLED"
)

// Order represents a finalized checkout intent.
type Order struct {
	ID          uint           `gorm:"primaryKey"`
	UserID      uint           `gorm:"index;not null"`
	TotalAmount float64        `gorm:"not null"`
	Status      OrderStatus    `gorm:"not null;default:'UNPAID'"`
	
	Items       []OrderItem    `gorm:"foreignKey:OrderID"`
	
	CreatedAt   time.Time
	UpdatedAt   time.Time
	DeletedAt   gorm.DeletedAt `gorm:"index"`
}

// OrderItem represents a snapshot of a product at the time of purchase.
type OrderItem struct {
	ID              uint    `gorm:"primaryKey"`
	OrderID         uint    `gorm:"index;not null"`
	ProductID       uint    `gorm:"index;not null"`
	Quantity        int     `gorm:"not null"`
	PriceAtPurchase float64 `gorm:"not null"` // Crucial: snapshot the price so it doesn't change if the product price changes
	
	CreatedAt       time.Time
}

// ============================================================================
// INTERFACES (Interface-First Design)
// ============================================================================

// Repository handles Postgres persistence for Orders.
type Repository interface {
	// ExecuteTx allows the UseCase to wrap multiple operations (Order creation, Stock decrement) in a single DB transaction.
	ExecuteTx(ctx context.Context, fn func(txRepo Repository) error) error
	
	CreateOrder(ctx context.Context, order *Order) error
	UpdateOrderStatus(ctx context.Context, orderID uint, status OrderStatus) error
	GetOrder(ctx context.Context, orderID uint) (*Order, error)
	ListUserOrders(ctx context.Context, userID uint) ([]Order, error)
}

// MessageBroker defines abstract messaging operations (implemented via RabbitMQ).
type MessageBroker interface {
	PublishOrderCreated(ctx context.Context, orderID uint, userEmail string) error
	PublishOrderDelayedCancel(ctx context.Context, orderID uint, delayMinutes int) error
}

// UseCase defines the business logic.
type UseCase interface {
	// Checkout orchestrated the cart-to-order flow.
	Checkout(ctx context.Context, userID uint) (*Order, error)
	// CancelOrderIfUnpaid is called by the RabbitMQ background worker when the TTL expires.
	CancelOrderIfUnpaid(ctx context.Context, orderID uint) error
	
	// MarkOrderPaid is called by the Payment Webhook when a transaction is settled.
	MarkOrderPaid(ctx context.Context, orderID uint) error
	
	// GetOrder fetches a specific order by ID.
	GetOrder(ctx context.Context, orderID uint) (*Order, error)
	
	// GetUserOrders fetches order history.
	GetUserOrders(ctx context.Context, userID uint) ([]Order, error)
}
