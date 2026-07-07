package feature_cart

import (
	"context"
	"fmt"
	"strconv"

	"github.com/redis/go-redis/v9"
)

// redisRepository is the concrete implementation of Repository using go-redis.
type redisRepository struct {
	client *redis.Client
}

// NewRepository creates a new Redis repository.
func NewRepository(client *redis.Client) Repository {
	return &redisRepository{
		client: client,
	}
}

// getCartKey generates the deterministic Redis key for a specific user's cart.
func getCartKey(userID uint) string {
	return fmt.Sprintf("cart:%d", userID)
}

// AddItem uses HINCRBY to safely increment the quantity of a specific product in the cart.
func (r *redisRepository) AddItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	key := getCartKey(userID)
	field := strconv.FormatUint(uint64(productID), 10)
	
	// HIncrBy atomically increments the integer value of a hash field.
	// If the field doesn't exist, it sets it to the quantity.
	return r.client.HIncrBy(ctx, key, field, int64(quantity)).Err()
}

// UpdateItem uses HSET to safely set the exact quantity of a specific product in the cart.
func (r *redisRepository) UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	key := getCartKey(userID)
	field := strconv.FormatUint(uint64(productID), 10)
	
	// HSet sets the exact value of a hash field.
	return r.client.HSet(ctx, key, field, quantity).Err()
}

// RemoveItem completely deletes a specific product from the cart.
func (r *redisRepository) RemoveItem(ctx context.Context, userID uint, productID uint) error {
	key := getCartKey(userID)
	field := strconv.FormatUint(uint64(productID), 10)
	
	// HDel deletes the field from the hash.
	return r.client.HDel(ctx, key, field).Err()
}

// GetCart retrieves the entire cart for a user.
func (r *redisRepository) GetCart(ctx context.Context, userID uint) ([]CartItem, error) {
	key := getCartKey(userID)
	
	// HGetAll retrieves all fields and values of the hash.
	// Returns a map[string]string where Key = ProductID, Value = Quantity.
	res, err := r.client.HGetAll(ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var items []CartItem
	for prodIDStr, qtyStr := range res {
		prodID, _ := strconv.ParseUint(prodIDStr, 10, 32)
		qty, _ := strconv.Atoi(qtyStr)
		
		items = append(items, CartItem{
			ProductID: uint(prodID),
			Quantity:  qty,
		})
	}
	
	// If the cart doesn't exist, HGetAll returns an empty map, which results in an empty slice here.
	return items, nil
}

// ClearCart completely deletes the user's cart from Redis.
func (r *redisRepository) ClearCart(ctx context.Context, userID uint) error {
	key := getCartKey(userID)
	// Del deletes the entire hash key.
	return r.client.Del(ctx, key).Err()
}
