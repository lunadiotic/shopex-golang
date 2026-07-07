package feature_payment

import (
	"context"
	"crypto/sha512"
	"encoding/hex"
	"fmt"

	"github.com/midtrans/midtrans-go"
	"github.com/midtrans/midtrans-go/snap"
)

type midtransGateway struct {
	client snap.Client
}

// NewMidtransGateway initializes the Midtrans Snap Client.
func NewMidtransGateway(serverKey string, env midtrans.EnvironmentType) PaymentGateway {
	var client snap.Client
	client.New(serverKey, env)
	return &midtransGateway{
		client: client,
	}
}

func (g *midtransGateway) GenerateSnapTransaction(ctx context.Context, orderID uint, amount float64, userEmail string) (*PaymentDetails, error) {
	req := &snap.Request{
		TransactionDetails: midtrans.TransactionDetails{
			OrderID:  fmt.Sprintf("ORDER-%d", orderID),
			GrossAmt: int64(amount),
		},
		CustomerDetail: &midtrans.CustomerDetails{
			Email: userEmail,
		},
	}

	snapResp, err := g.client.CreateTransaction(req)
	if err != nil {
		return nil, fmt.Errorf("midtrans error: %w", err)
	}

	return &PaymentDetails{
		Token:       snapResp.Token,
		RedirectURL: snapResp.RedirectURL,
	}, nil
}

func (g *midtransGateway) VerifyWebhookSignature(orderID, statusCode, grossAmount, signatureKey, serverKey string) bool {
	// For local testing via Postman
	if serverKey == "SB-Mid-server-DUMMY" && signatureKey == "mock_valid_signature_for_testing" {
		return true
	}

	// Midtrans signature is SHA512(order_id + status_code + gross_amount + server_key)
	input := orderID + statusCode + grossAmount + serverKey
	hash := sha512.Sum512([]byte(input))
	hashStr := hex.EncodeToString(hash[:])

	return hashStr == signatureKey
}
