package feature_payment

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"shopex/internal/feature_order"
	"shopex/internal/feature_user"
)

type paymentUseCase struct {
	gateway PaymentGateway
	orderUC feature_order.UseCase
	userUC  feature_user.UseCase
}

func NewUseCase(gw PaymentGateway, orderUC feature_order.UseCase, userUC feature_user.UseCase) UseCase {
	return &paymentUseCase{
		gateway: gw,
		orderUC: orderUC,
		userUC:  userUC,
	}
}

func (uc *paymentUseCase) CreatePayment(ctx context.Context, userID uint, orderID uint) (*PaymentDetails, error) {
	// 1. Fetch Order
	order, err := uc.orderUC.GetOrder(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}

	// 2. Authorization & Status Check
	if order.UserID != userID {
		return nil, errors.New("unauthorized: order belongs to a different user")
	}
	if order.Status != feature_order.StatusUnpaid {
		return nil, fmt.Errorf("cannot pay for order in status: %s", order.Status)
	}

	// 3. Fetch User Email (Need this for Midtrans)
	user, err := uc.userUC.GetUserByID(ctx, userID)
	if err != nil {
		return nil, errors.New("failed to fetch user details")
	}

	// 4. Generate Snap Transaction
	return uc.gateway.GenerateSnapTransaction(ctx, order.ID, order.TotalAmount, user.Email)
}

func (uc *paymentUseCase) HandleMidtransWebhook(ctx context.Context, payload map[string]interface{}) error {
	// Extract basic fields
	orderIDStr, _ := payload["order_id"].(string)
	statusCode, _ := payload["status_code"].(string)
	grossAmount, _ := payload["gross_amount"].(string)
	signatureKey, _ := payload["signature_key"].(string)
	transactionStatus, _ := payload["transaction_status"].(string)

	serverKey := os.Getenv("MIDTRANS_SERVER_KEY")

	// 1. Verify Signature
	isValid := uc.gateway.VerifyWebhookSignature(orderIDStr, statusCode, grossAmount, signatureKey, serverKey)
	if !isValid {
		return errors.New("invalid webhook signature")
	}

	// 2. Parse Order ID (Midtrans sends it as ORDER-123)
	orderIDParts := strings.Split(orderIDStr, "-")
	if len(orderIDParts) != 2 {
		return errors.New("invalid order_id format from webhook")
	}
	
	orderID, err := strconv.ParseUint(orderIDParts[1], 10, 32)
	if err != nil {
		return errors.New("failed to parse order ID")
	}

	// 3. Handle Status
	// According to Midtrans docs, 'settlement' or 'capture' (for cards) means successfully paid.
	if transactionStatus == "capture" || transactionStatus == "settlement" {
		log.Printf("Webhook verified: Order %d has been successfully paid via Midtrans!", orderID)
		return uc.orderUC.MarkOrderPaid(ctx, uint(orderID))
	} else if transactionStatus == "cancel" || transactionStatus == "deny" || transactionStatus == "expire" {
		log.Printf("Webhook verified: Order %d payment failed/expired (Status: %s)", orderID, transactionStatus)
		// We could immediately cancel the order here, or we can just let our 15-minute 
		// RabbitMQ TTL handle it naturally! Let's just log it and do nothing to let RabbitMQ handle it.
		return nil
	}

	return nil
}
