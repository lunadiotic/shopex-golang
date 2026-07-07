package feature_order

import (
	"context"
	"encoding/json"
	"log"

	amqp "github.com/rabbitmq/amqp091-go"
)

// BackgroundWorker continuously listens for messages from RabbitMQ.
type BackgroundWorker struct {
	conn    *amqp.Connection
	useCase UseCase
}

func NewWorker(conn *amqp.Connection, uc UseCase) *BackgroundWorker {
	return &BackgroundWorker{
		conn:    conn,
		useCase: uc,
	}
}

// Start opens a channel and begins consuming from the cancel queue indefinitely.
// This should be run in a separate goroutine.
func (w *BackgroundWorker) Start(ctx context.Context) error {
	ch, err := w.conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	msgs, err := ch.Consume(
		QueueOrderCancel, // queue
		"",               // consumer
		false,            // auto-ack (we manually ack on success)
		false,            // exclusive
		false,            // no-local
		false,            // no-wait
		nil,              // args
	)
	if err != nil {
		return err
	}

	log.Println("👷 [RabbitMQ Worker] Started listening for delayed cancellations on", QueueOrderCancel)

	for {
		select {
		case <-ctx.Done():
			log.Println("👷 [RabbitMQ Worker] Shutting down...")
			return nil
		case d, ok := <-msgs:
			if !ok {
				return nil
			}

			// We received a delayed message! It means the TTL expired in the Delay queue.
			var payload OrderEventPayload
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				log.Printf("⚠️ [RabbitMQ Worker] Failed to unmarshal message: %v", err)
				d.Nack(false, false)
				continue
			}

			// Execute the business logic to cancel if unpaid
			err := w.useCase.CancelOrderIfUnpaid(context.Background(), payload.OrderID)
			if err != nil {
				log.Printf("⚠️ [RabbitMQ Worker] Failed to process order %d cancellation: %v", payload.OrderID, err)
				// Requeue the message to try again later if it's a database failure
				d.Nack(false, true) 
				continue
			}

			// Success! Acknowledge the message so it is removed from the queue.
			d.Ack(false)
		}
	}
}
