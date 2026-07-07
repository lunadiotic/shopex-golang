// Package feature_cart encapsulates the Shopping Cart domain.
// 
// Boundaries:
// This package relies strictly on Redis for high-performance, stateless storage.
// Carts are bound to User IDs (extracted from JWTs) to allow seamless cross-device synchronization.
// 
// Data Structure:
// We use a Redis Hash (HSET/HGETALL) where:
// - The Key is 'cart:{userID}'
// - The Field is the 'productID'
// - The Value is the 'Quantity'
package feature_cart
