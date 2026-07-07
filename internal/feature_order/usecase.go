package feature_order

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"shopex/internal/feature_cart"
	"shopex/internal/feature_product"
)

type orderUseCase struct {
	repo       Repository
	broker     MessageBroker
	cartUC     feature_cart.UseCase
	productUC  feature_product.UseCase
}

func NewUseCase(
	repo Repository,
	broker MessageBroker,
	cartUC feature_cart.UseCase,
	productUC feature_product.UseCase,
) UseCase {
	return &orderUseCase{
		repo:      repo,
		broker:    broker,
		cartUC:    cartUC,
		productUC: productUC,
	}
}

// Checkout executes the complex order orchestration flow.
func (uc *orderUseCase) Checkout(ctx context.Context, userID uint) (*Order, error) {
	// 1. Fetch the user's cart from Redis
	cartItems, err := uc.cartUC.GetCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cart: %w", err)
	}
	if len(cartItems) == 0 {
		return nil, errors.New("cannot checkout with an empty cart")
	}

	var newOrder *Order
	var totalAmount float64

	// 2. We use the repository's ExecuteTx to wrap the DB operations in a transaction.
	// If any step fails (e.g., OCC conflict on stock), we return an error, and the DB rolls back entirely.
	err = uc.repo.ExecuteTx(ctx, func(txRepo Repository) error {
		var orderItems []OrderItem

		for _, item := range cartItems {
			// 2a. Fetch product to get the current price
			product, pErr := uc.productUC.GetProduct(ctx, item.ProductID)
			if pErr != nil {
				return fmt.Errorf("failed to get product %d: %w", item.ProductID, pErr)
			}

			// 2b. Safely decrement stock using OCC
			dErr := uc.productUC.DecrementStock(ctx, item.ProductID, item.Quantity)
			if dErr != nil {
				return fmt.Errorf("could not lock stock for %s: %w", product.Name, dErr)
			}

			// 2c. Add to OrderItems
			totalAmount += product.Price * float64(item.Quantity)
			orderItems = append(orderItems, OrderItem{
				ProductID:       product.ID,
				Quantity:        item.Quantity,
				PriceAtPurchase: product.Price, // Snapshot price!
			})
		}

		// 2d. Create the Order
		newOrder = &Order{
			UserID:      userID,
			TotalAmount: totalAmount,
			Status:      StatusUnpaid,
			Items:       orderItems,
		}

		return txRepo.CreateOrder(ctx, newOrder)
	})

	if err != nil {
		return nil, err
	}

	// 3. Clear the Cart (outside the DB transaction, because Redis is a separate datastore)
	_ = uc.cartUC.ClearCart(ctx, userID)

	// 4. Publish Messages to RabbitMQ
	// We fire these in Goroutines so they don't block the HTTP response to the user.
	go func(oID uint) {
		// Event 1: Email Notification
		_ = uc.broker.PublishOrderCreated(context.Background(), oID, "user@example.com")
		
		// Event 2: Delayed Cancellation
		delayStr := os.Getenv("ORDER_CANCEL_TIMEOUT_MINUTES")
		delayMin := 15 // Default
		if val, err := strconv.Atoi(delayStr); err == nil {
			delayMin = val
		}
		_ = uc.broker.PublishOrderDelayedCancel(context.Background(), oID, delayMin)
	}(newOrder.ID)

	return newOrder, nil
}

func (uc *orderUseCase) CancelOrderIfUnpaid(ctx context.Context, orderID uint) error {
	order, err := uc.repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != StatusUnpaid {
		log.Printf("Order %d is already %s, skipping cancellation.", orderID, order.Status)
		return nil // Nothing to do
	}

	log.Printf("Order %d is UNPAID and TTL expired. Cancelling order and restoring stock...", orderID)

	err = uc.repo.ExecuteTx(ctx, func(txRepo Repository) error {
		// Update status
		if err := txRepo.UpdateOrderStatus(ctx, orderID, StatusCancelled); err != nil {
			return err
		}

		// Restore stock for all items
		for _, item := range order.Items {
			if err := uc.productUC.IncrementStock(ctx, item.ProductID, item.Quantity); err != nil {
				return fmt.Errorf("failed to restore stock for product %d: %w", item.ProductID, err)
			}
		}

		return nil
	})

	return err
}

// MarkOrderPaid updates the order status to PAID. It is idempotent.
func (uc *orderUseCase) MarkOrderPaid(ctx context.Context, orderID uint) error {
	order, err := uc.repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	// If already paid, do nothing
	if order.Status == StatusPaid {
		log.Printf("Order %d is already PAID, ignoring webhook update.", orderID)
		return nil
	}

	log.Printf("✅ Marking Order %d as PAID!", orderID)
	return uc.repo.UpdateOrderStatus(ctx, orderID, StatusPaid)
}

// GetOrder fetches a single order.
func (uc *orderUseCase) GetOrder(ctx context.Context, orderID uint) (*Order, error) {
	return uc.repo.GetOrder(ctx, orderID)
}

func (uc *orderUseCase) GetUserOrders(ctx context.Context, userID uint) ([]Order, error) {
	return uc.repo.ListUserOrders(ctx, userID)
}
