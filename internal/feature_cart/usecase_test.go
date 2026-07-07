package feature_cart_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"shopex/internal/feature_cart"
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

func TestUseCase_AddItem(t *testing.T) {
	mockRepo := new(MockRepository)
	uc := feature_cart.NewUseCase(mockRepo)

	t.Run("Success", func(t *testing.T) {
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
}

func TestUseCase_UpdateItem(t *testing.T) {
	mockRepo := new(MockRepository)
	uc := feature_cart.NewUseCase(mockRepo)

	t.Run("Success", func(t *testing.T) {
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
}
