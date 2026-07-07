package feature_cart_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"shopex/internal/feature_cart"
	"shopex/internal/feature_product"
)

// MockRepository is our mocked Redis layer.
type MockRepository struct {
	mock.Mock
}

func (m *MockRepository) AddItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	args := m.Called(ctx, userID, productID, quantity)
	return args.Error(0)
}

func (m *MockRepository) UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	args := m.Called(ctx, userID, productID, quantity)
	return args.Error(0)
}

func (m *MockRepository) RemoveItem(ctx context.Context, userID uint, productID uint) error {
	args := m.Called(ctx, userID, productID)
	return args.Error(0)
}

func (m *MockRepository) GetCart(ctx context.Context, userID uint) ([]feature_cart.CartItem, error) {
	args := m.Called(ctx, userID)
	if args.Get(0) != nil {
		return args.Get(0).([]feature_cart.CartItem), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockRepository) ClearCart(ctx context.Context, userID uint) error {
	args := m.Called(ctx, userID)
	return args.Error(0)
}

// MockProductUC is our mocked Product layer.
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
func (m *MockProductUC) DecrementStock(ctx context.Context, id uint, quantity int) error { return nil }
func (m *MockProductUC) IncrementStock(ctx context.Context, id uint, quantity int) error { return nil }

func TestUseCase_AddItem(t *testing.T) {
	mockRepo := new(MockRepository)
	mockProductUC := new(MockProductUC)
	uc := feature_cart.NewUseCase(mockRepo, mockProductUC)

	t.Run("Success", func(t *testing.T) {
		mockProductUC.On("GetProduct", mock.Anything, uint(100)).Return(&feature_product.Product{Stock: 10}, nil).Once()
		mockRepo.On("GetCart", mock.Anything, uint(1)).Return([]feature_cart.CartItem{}, nil).Once()
		mockRepo.On("AddItem", mock.Anything, uint(1), uint(100), 2).Return(nil).Once()

		err := uc.AddItem(context.Background(), 1, 100, 2)
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("Invalid Quantity", func(t *testing.T) {
		// Should fail instantly without calling repo
		err := uc.AddItem(context.Background(), 1, 100, 0)
		assert.Error(t, err)
		assert.Equal(t, "quantity must be strictly positive", err.Error())
	})

	t.Run("Exceeds Stock", func(t *testing.T) {
		mockProductUC.On("GetProduct", mock.Anything, uint(101)).Return(&feature_product.Product{Stock: 1}, nil).Once()
		mockRepo.On("GetCart", mock.Anything, uint(1)).Return([]feature_cart.CartItem{}, nil).Once()
		
		err := uc.AddItem(context.Background(), 1, 101, 2)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot add 2 items, only 1 left in stock")
	})
}

func TestUseCase_UpdateItem(t *testing.T) {
	mockRepo := new(MockRepository)
	mockProductUC := new(MockProductUC)
	uc := feature_cart.NewUseCase(mockRepo, mockProductUC)

	t.Run("Success", func(t *testing.T) {
		mockProductUC.On("GetProduct", mock.Anything, uint(100)).Return(&feature_product.Product{Stock: 10}, nil).Once()
		mockRepo.On("UpdateItem", mock.Anything, uint(1), uint(100), 5).Return(nil).Once()

		err := uc.UpdateItem(context.Background(), 1, 100, 5)
		assert.NoError(t, err)

		mockRepo.AssertExpectations(t)
	})

	t.Run("Invalid Quantity", func(t *testing.T) {
		err := uc.UpdateItem(context.Background(), 1, 100, 0)
		assert.Error(t, err)
		assert.Equal(t, "quantity must be strictly positive (or use remove endpoint)", err.Error())
	})
	t.Run("Exceeds Stock", func(t *testing.T) {
		mockProductUC.On("GetProduct", mock.Anything, uint(101)).Return(&feature_product.Product{Stock: 1}, nil).Once()
		err := uc.UpdateItem(context.Background(), 1, 101, 5)
		assert.Error(t, err)
		assert.Contains(t, err.Error(), "cannot update to 5 items, only 1 left in stock")
	})
}
