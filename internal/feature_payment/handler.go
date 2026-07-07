package feature_payment

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase UseCase
}

// RegisterRoutes wires up the payment endpoints.
func RegisterRoutes(r *gin.Engine, uc UseCase, authMiddleware gin.HandlerFunc) {
	h := &HTTPHandler{useCase: uc}

	payments := r.Group("/payments")
	{
		// Protected: User requests a payment link for their order
		payments.POST("/charge/:order_id", authMiddleware, h.Charge)
		
		// Public: Midtrans servers hit this webhook when a payment status changes
		payments.POST("/webhook/midtrans", h.Webhook)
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
		return uint(v), true
	case uint:
		return v, true
	default:
		return 0, false
	}
}

func (h *HTTPHandler) Charge(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	orderIDStr := c.Param("order_id")
	orderID, err := strconv.ParseUint(orderIDStr, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid order id"})
		return
	}

	details, err := h.useCase.CreatePayment(c.Request.Context(), userID, uint(orderID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"message":      "payment link generated",
		"payment_info": details,
	})
}

func (h *HTTPHandler) Webhook(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
		return
	}

	err := h.useCase.HandleMidtransWebhook(c.Request.Context(), payload)
	if err != nil {
		// Midtrans requires us to return 200 OK so they stop retrying, 
		// but we might log the error for our own debugging.
		c.JSON(http.StatusOK, gin.H{"status": "ignored", "reason": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
