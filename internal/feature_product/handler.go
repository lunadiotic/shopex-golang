package feature_product

import (
	"errors"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
)

// HTTPHandler encapsulates the routing logic.
type HTTPHandler struct {
	useCase UseCase
}

// RegisterRoutes sets up the catalog endpoints. We accept a middleware function
// so we can selectively protect admin endpoints.
func RegisterRoutes(r *gin.Engine, uc UseCase, authMiddleware gin.HandlerFunc) {
	h := &HTTPHandler{
		useCase: uc,
	}

	// Public routes
	r.GET("/products", h.ListProducts)

	// Protected routes (Admin operations)
	admin := r.Group("/")
	admin.Use(authMiddleware)
	{
		admin.POST("/categories", h.CreateCategory)
		admin.POST("/products", h.CreateProduct)
		// Internal endpoint to test OCC decrement
		admin.POST("/products/:id/decrement_stock", h.DecrementStock)
	}
}

type reqCategory struct {
	Name        string `json:"name" binding:"required"`
	Description string `json:"description"`
}

func (h *HTTPHandler) CreateCategory(c *gin.Context) {
	var req reqCategory
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	category, err := h.useCase.CreateCategory(c.Request.Context(), req.Name, req.Description)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message":  "category created",
		"category": category,
	})
}

type reqProduct struct {
	Name        string  `json:"name" binding:"required"`
	Description string  `json:"description"`
	Price       float64 `json:"price" binding:"required,gt=0"`
	Stock       int     `json:"stock" binding:"min=0"`
	CategoryID  uint    `json:"category_id" binding:"required"`
}

func (h *HTTPHandler) CreateProduct(c *gin.Context) {
	var req reqProduct
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	product, err := h.useCase.CreateProduct(c.Request.Context(), req.Name, req.Description, req.Price, req.Stock, req.CategoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "product created",
		"product": product,
	})
}

func (h *HTTPHandler) ListProducts(c *gin.Context) {
	products, err := h.useCase.ListProducts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to retrieve catalog"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"products": products})
}

type reqDecrement struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

func (h *HTTPHandler) DecrementStock(c *gin.Context) {
	idParam := c.Param("id")
	id, err := strconv.ParseUint(idParam, 10, 32)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid product id"})
		return
	}

	var req reqDecrement
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err = h.useCase.DecrementStock(c.Request.Context(), uint(id), req.Quantity)
	if err != nil {
		// Differentiate between OCC conflicts, insufficient stock, and generic errors.
		if errors.Is(err, ErrOCCConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
			return
		}
		if errors.Is(err, ErrInsufficientStock) {
			c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
			return
		}
		
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "stock decremented successfully"})
}
