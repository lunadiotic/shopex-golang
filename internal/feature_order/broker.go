package feature_order

import (
	"context"
	"encoding/json"
	"fmt"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// RabbitMQ Queues & Exchanges
const (
	ExchangeOrders      = "orders.exchange"
	ExchangeDelayedDLX  = "orders.dlx"
	
	QueueOrderCreated   = "orders.created.queue"
	QueueOrderDelay     = "orders.delay.queue"   // Holds messages until TTL expires
	QueueOrderCancel    = "orders.cancel.queue"  // DLX drops messages here
	
	RoutingKeyCreated   = "order.created"
	RoutingKeyCancel    = "order.cancel"
)

type rabbitBroker struct {
	ch *amqp.Channel
}

// NewMessageBroker creates a broker and fully sets up the RabbitMQ topology
// (Exchanges, Queues, DLX routing).
func NewMessageBroker(conn *amqp.Connection) (MessageBroker, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// 1. Standard Exchange for standard events (like order.created)
	err = ch.ExchangeDeclare(ExchangeOrders, "direct", true, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	// 2. Dead Letter Exchange (DLX) for delayed cancellation
	err = ch.ExchangeDeclare(ExchangeDelayedDLX, "direct", true, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	// 3. Setup standard 'created' queue
	_, err = ch.QueueDeclare(QueueOrderCreated, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	err = ch.QueueBind(QueueOrderCreated, RoutingKeyCreated, ExchangeOrders, false, nil)
	if err != nil {
		return nil, err
	}

	// 4. Setup 'Delay' Queue. No one consumes from this! 
	// Messages sent here sit until TTL expires, then they are kicked to the DLX.
	_, err = ch.QueueDeclare(QueueOrderDelay, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    ExchangeDelayedDLX,
		"x-dead-letter-routing-key": RoutingKeyCancel, // Route to the cancel queue when expired
	})
	if err != nil {
		return nil, err
	}

	// 5. Setup 'Cancel' Queue. The background worker consumes from this.
	_, err = ch.QueueDeclare(QueueOrderCancel, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}
	err = ch.QueueBind(QueueOrderCancel, RoutingKeyCancel, ExchangeDelayedDLX, false, nil)
	if err != nil {
		return nil, err
	}

	return &rabbitBroker{ch: ch}, nil
}

// Event payload structures
type OrderEventPayload struct {
	OrderID   uint   `json:"order_id"`
	UserEmail string `json:"user_email,omitempty"`
}

func (b *rabbitBroker) PublishOrderCreated(ctx context.Context, orderID uint, userEmail string) error {
	payload := OrderEventPayload{OrderID: orderID, UserEmail: userEmail}
	body, _ := json.Marshal(payload)

	err := b.ch.PublishWithContext(ctx,
		ExchangeOrders,    // exchange
		RoutingKeyCreated, // routing key
		false,             // mandatory
		false,             // immediate
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
		})

	if err == nil {
		log.Printf("📧 [RabbitMQ] Published OrderCreated event for Order ID: %d", orderID)
	}
	return err
}

func (b *rabbitBroker) PublishOrderDelayedCancel(ctx context.Context, orderID uint, delayMinutes int) error {
	payload := OrderEventPayload{OrderID: orderID}
	body, _ := json.Marshal(payload)

	// Convert minutes to milliseconds for RabbitMQ Expiration
	expirationMs := fmt.Sprintf("%d", delayMinutes*60*1000)

	// Publish to the Delay Queue directly
	err := b.ch.PublishWithContext(ctx,
		"",              // default exchange
		QueueOrderDelay, // route directly to delay queue
		false,
		false,
		amqp.Publishing{
			ContentType:  "application/json",
			Body:         body,
			DeliveryMode: amqp.Persistent,
			Expiration:   expirationMs, // The message will die after this TTL and be kicked to DLX
		})

	if err == nil {
		log.Printf("⏳ [RabbitMQ] Published Delayed Cancellation (TTL: %d mins) for Order ID: %d", delayMinutes, orderID)
	}
	return err
}
