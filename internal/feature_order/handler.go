package feature_order

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase UseCase
}

// RegisterRoutes wires up the order endpoints.
// Note: We REQUIRE authMiddleware for all order endpoints.
func RegisterRoutes(r *gin.Engine, uc UseCase, authMiddleware gin.HandlerFunc) {
	h := &HTTPHandler{
		useCase: uc,
	}

	orderGroup := r.Group("/orders")
	orderGroup.Use(authMiddleware)
	{
		orderGroup.POST("/checkout", h.Checkout)
		orderGroup.GET("", h.ListOrders)
	}
}

// getAuthUserID is a helper to extract the strictly-typed userID from the Gin context
func getAuthUserID(c *gin.Context) (uint, bool) {
	val, exists := c.Get("userID")
	if !exists {
		return 0, false
	}
	switch v := val.(type) {
	case float64:
		// JWT MapClaims unmarshals JSON numbers to float64 by default
		return uint(v), true
	case uint:
		return v, true
	default:
		return 0, false
	}
}

// Checkout orchestrates the cart to order process.
func (h *HTTPHandler) Checkout(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	order, err := h.useCase.Checkout(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "checkout successful",
		"order":   order,
	})
}

// ListOrders returns the user's order history.
func (h *HTTPHandler) ListOrders(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	orders, err := h.useCase.GetUserOrders(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve orders"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"orders": orders})
}
