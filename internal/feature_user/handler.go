package feature_user

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// HTTPHandler encapsulates the HTTP routing and handles incoming requests.
type HTTPHandler struct {
	useCase UseCase
}

// RegisterRoutes sets up the endpoints for the User feature on the Gin router.
func RegisterRoutes(r *gin.Engine, uc UseCase) {
	h := &HTTPHandler{
		useCase: uc,
	}

	// Create a route group specifically for users
	userGroup := r.Group("/users")
	{
		userGroup.POST("/register", h.Register)
		userGroup.POST("/login", h.Login)
		userGroup.POST("/logout", h.Logout) // Added as requested
	}
}

// reqUser is a Data Transfer Object (DTO) used to parse incoming JSON payloads.
type reqUser struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

// Register handles POST /users/register
func (h *HTTPHandler) Register(c *gin.Context) {
	var req reqUser
	// ShouldBindJSON parses the request body and validates it against the struct tags.
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Pass execution to the UseCase. Context is passed down.
	user, err := h.useCase.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user registered successfully",
		"user": gin.H{
			"id":    user.ID,
			"email": user.Email,
			"role":  user.Role,
		},
	})
}

// Login handles POST /users/login
func (h *HTTPHandler) Login(c *gin.Context) {
	var req reqUser
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	token, err := h.useCase.Login(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": err.Error()})
		return
	}

	// Security: Inject the JWT via Set-Cookie header.
	// name, value, maxAge (seconds), path, domain, secure, httpOnly
	// We set MaxAge to 86400 (24 hours).
	// Secure should be 'true' in production (HTTPS only), we set it to 'false' here so it works on localhost HTTP.
	// HttpOnly is 'true' preventing JavaScript (like LocalStorage) from accessing the token.
	c.SetCookie("jwt_token", token, 86400, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "login successful",
	})
}

// Logout handles POST /users/logout
// To log a user out statelessly, we simply clear the cookie on the client side.
func (h *HTTPHandler) Logout(c *gin.Context) {
	// By setting maxAge to -1, the browser immediately deletes the cookie.
	c.SetCookie("jwt_token", "", -1, "/", "", false, true)

	c.JSON(http.StatusOK, gin.H{
		"message": "logout successful",
	})
}
