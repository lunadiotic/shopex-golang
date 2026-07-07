package feature_payment

import (
	"context"
)

// PaymentDetails represents the response to the frontend after generating a payment.
type PaymentDetails struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

// PaymentGateway abstracts the 3rd party payment SDK (Midtrans) so we can mock it.
type PaymentGateway interface {
	// GenerateSnapTransaction calls Midtrans to get the Snap Token and Redirect URL.
	GenerateSnapTransaction(ctx context.Context, orderID uint, amount float64, userEmail string) (*PaymentDetails, error)
	// VerifyWebhookSignature verifies the incoming Webhook signature to ensure it's actually from Midtrans.
	VerifyWebhookSignature(orderID, statusCode, grossAmount, signatureKey, serverKey string) bool
}

// UseCase orchestrates the payment flow.
type UseCase interface {
	// CreatePayment creates a Midtrans transaction for an existing UNPAID order.
	CreatePayment(ctx context.Context, userID uint, orderID uint) (*PaymentDetails, error)
	
	// HandleMidtransWebhook processes the webhook payload from Midtrans.
	HandleMidtransWebhook(ctx context.Context, payload map[string]interface{}) error
}
