package feature_payment_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"shopex/internal/feature_order"
	"shopex/internal/feature_payment"
	"shopex/internal/feature_user"
)

// --- Mocks ---

type MockGateway struct {
	mock.Mock
}

func (m *MockGateway) GenerateSnapTransaction(ctx context.Context, orderID uint, amount float64, userEmail string) (*feature_payment.PaymentDetails, error) {
	args := m.Called(ctx, orderID, amount, userEmail)
	if args.Get(0) != nil {
		return args.Get(0).(*feature_payment.PaymentDetails), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockGateway) VerifyWebhookSignature(orderID, statusCode, grossAmount, signatureKey, serverKey string) bool {
	args := m.Called(orderID, statusCode, grossAmount, signatureKey, serverKey)
	return args.Bool(0)
}

type MockOrderUC struct {
	mock.Mock
}

func (m *MockOrderUC) Checkout(ctx context.Context, userID uint) (*feature_order.Order, error) { return nil, nil }
func (m *MockOrderUC) CancelOrderIfUnpaid(ctx context.Context, orderID uint) error { return nil }
func (m *MockOrderUC) GetUserOrders(ctx context.Context, userID uint) ([]feature_order.Order, error) { return nil, nil }

func (m *MockOrderUC) GetOrder(ctx context.Context, orderID uint) (*feature_order.Order, error) {
	args := m.Called(ctx, orderID)
	if args.Get(0) != nil {
		return args.Get(0).(*feature_order.Order), args.Error(1)
	}
	return nil, args.Error(1)
}

func (m *MockOrderUC) MarkOrderPaid(ctx context.Context, orderID uint) error {
	args := m.Called(ctx, orderID)
	return args.Error(0)
}

type MockUserUC struct {
	mock.Mock
}

func (m *MockUserUC) Register(ctx context.Context, email, password string) (*feature_user.User, error) { return nil, nil }
func (m *MockUserUC) Login(ctx context.Context, email, password string) (string, error) { return "", nil }
func (m *MockUserUC) GetUserByID(ctx context.Context, id uint) (*feature_user.User, error) {
	args := m.Called(ctx, id)
	if args.Get(0) != nil {
		return args.Get(0).(*feature_user.User), args.Error(1)
	}
	return nil, args.Error(1)
}


// --- Tests ---

func TestCreatePayment_Success(t *testing.T) {
	mockGW := new(MockGateway)
	mockOrder := new(MockOrderUC)
	mockUser := new(MockUserUC)
	uc := feature_payment.NewUseCase(mockGW, mockOrder, mockUser)

	// Mock returning an UNPAID order belonging to user 1
	mockOrder.On("GetOrder", mock.Anything, uint(99)).Return(&feature_order.Order{ID: 99, UserID: 1, TotalAmount: 500, Status: feature_order.StatusUnpaid}, nil).Once()
	
	// Mock returning the user
	mockUser.On("GetUserByID", mock.Anything, uint(1)).Return(&feature_user.User{Email: "test@example.com"}, nil).Once()

	// Mock gateway response
	mockGW.On("GenerateSnapTransaction", mock.Anything, uint(99), float64(500), "test@example.com").
		Return(&feature_payment.PaymentDetails{Token: "snap123", RedirectURL: "https://midtrans.com/pay"}, nil).Once()

	details, err := uc.CreatePayment(context.Background(), 1, 99)
	assert.NoError(t, err)
	assert.Equal(t, "snap123", details.Token)
}

func TestHandleWebhook_Success(t *testing.T) {
	mockGW := new(MockGateway)
	mockOrder := new(MockOrderUC)
	uc := feature_payment.NewUseCase(mockGW, mockOrder, nil)

	payload := map[string]interface{}{
		"order_id":           "ORDER-99",
		"status_code":        "200",
		"gross_amount":       "500.00",
		"signature_key":      "valid_signature",
		"transaction_status": "settlement",
	}

	// 1. Signature verifies
	mockGW.On("VerifyWebhookSignature", "ORDER-99", "200", "500.00", "valid_signature", mock.Anything).Return(true).Once()
	
	// 2. Marks order as paid
	mockOrder.On("MarkOrderPaid", mock.Anything, uint(99)).Return(nil).Once()

	err := uc.HandleMidtransWebhook(context.Background(), payload)
	assert.NoError(t, err)
}

func TestHandleWebhook_InvalidSignature(t *testing.T) {
	mockGW := new(MockGateway)
	uc := feature_payment.NewUseCase(mockGW, nil, nil)

	payload := map[string]interface{}{
		"order_id":           "ORDER-99",
		"status_code":        "200",
		"gross_amount":       "500.00",
		"signature_key":      "invalid_sig",
		"transaction_status": "settlement",
	}

	mockGW.On("VerifyWebhookSignature", mock.Anything, mock.Anything, mock.Anything, mock.Anything, mock.Anything).Return(false).Once()

	err := uc.HandleMidtransWebhook(context.Background(), payload)
	assert.Error(t, err)
	assert.Equal(t, "invalid webhook signature", err.Error())
}
