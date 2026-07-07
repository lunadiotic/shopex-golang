// Package feature_order orchestrates the Checkout process.
//
// Boundaries:
// This package bridges the Cart and Product domains. It executes database transactions
// to lock stock, creates Order records, and dispatches messages to RabbitMQ.
//
// Mechanics:
// - It uses a Dead Letter Exchange (DLX) with a TTL to auto-cancel unpaid orders.
// - It depends on the UseCase interfaces of feature_cart and feature_product.
package feature_order
