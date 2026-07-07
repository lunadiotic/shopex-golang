package feature_order_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"shopex/internal/feature_cart"
	"shopex/internal/feature_order"
	"shopex/internal/feature_product"
)

// --- Mock Repo ---
type MockRepo struct {
	mock.Mock
}

func (m *MockRepo) ExecuteTx(ctx context.Context, fn func(txRepo feature_order.Repository) error) error {
	// For testing, we just execute the function directly without a real DB transaction
	return fn(m)
}
func (m *MockRepo) CreateOrder(ctx context.Context, order *feature_order.Order) error {
	args := m.Called(ctx, order)
	return args.Error(0)
}
func (m *MockRepo) UpdateOrderStatus(ctx context.Context, orderID uint, status feature_order.OrderStatus) error {
	args := m.Called(ctx, orderID, status)
	return args.Error(0)
}
func (m *MockRepo) GetOrder(ctx context.Context, orderID uint) (*feature_order.Order, error) {
	args := m.Called(ctx, orderID)
	if args.Get(0) != nil {
		return args.Get(0).(*feature_order.Order), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockRepo) ListUserOrders(ctx context.Context, userID uint) ([]feature_order.Order, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) != nil {
		return args.Get(0).([]feature_order.Order), args.Error(1)
	}
	return nil, args.Error(1)
}

// --- Mock Broker ---
type MockBroker struct {
	mock.Mock
}

func (m *MockBroker) PublishOrderCreated(ctx context.Context, orderID uint, userEmail string) error {
	args := m.Called(ctx, orderID, userEmail)
	return args.Error(0)
}
func (m *MockBroker) PublishOrderDelayedCancel(ctx context.Context, orderID uint, delayMinutes int) error {
	args := m.Called(ctx, orderID, delayMinutes)
	return args.Error(0)
}

// --- Mock Cart UseCase ---
type MockCartUC struct {
	mock.Mock
}

func (m *MockCartUC) AddItem(ctx context.Context, userID uint, productID uint, quantity int) error { return nil }
func (m *MockCartUC) UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error { return nil }
func (m *MockCartUC) RemoveItem(ctx context.Context, userID uint, productID uint) error { return nil }
func (m *MockCartUC) GetCart(ctx context.Context, userID uint) ([]feature_cart.CartItem, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) != nil {
		return args.Get(0).([]feature_cart.CartItem), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockCartUC) ClearCart(ctx context.Context, userID uint) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// --- Mock Product UseCase ---
type MockProductUC struct {
	mock.Mock
}

func (m *MockProductUC) CreateCategory(ctx context.Context, name, desc string) (*feature_product.Category, error) { return nil, nil }
func (m *MockProductUC) CreateProduct(ctx context.Context, name, desc string, price float64, stock int, catID uint) (*feature_product.Product, error) { return nil, nil }
func (m *MockProductUC) ListProducts(ctx context.Context) ([]feature_product.Product, error) { return nil, nil }
func (m *MockProductUC) GetProduct(ctx context.Context, id uint) (*feature_product.Product, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*feature_product.Product), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *MockProductUC) DecrementStock(ctx context.Context, id uint, quantity int) error {
	args := m.Called(ctx, id, quantity)
	return args.Error(0)
}
func (m *MockProductUC) IncrementStock(ctx context.Context, id uint, quantity int) error {
	args := m.Called(ctx, id, quantity)
	return args.Error(0)
}

// --- TESTS ---

func TestCheckout_EmptyCart(t *testing.T) {
	cartUC := new(MockCartUC)
	uc := feature_order.NewUseCase(nil, nil, cartUC, nil)

	cartUC.On("GetCart", mock.Anything, uint(1)).Return([]feature_cart.CartItem{}, nil).Once()

	_, err := uc.Checkout(context.Background(), 1)
	assert.Error(t, err)
	assert.Equal(t, "cannot checkout with an empty cart", err.Error())
}
