package middleware

import (
	"fmt"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

// AuthRequired is a Gin middleware that verifies the JWT token present in the HttpOnly cookie.
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		// 1. Attempt to extract the "jwt_token" cookie.
		tokenString, err := c.Cookie("jwt_token")
		if err != nil {
			// No cookie found, reject the request.
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized: missing token"})
			return
		}

		// Fetch secret (matches UseCase)
		secret := os.Getenv("JWT_SECRET")
		if secret == "" {
			secret = "fallback_secret"
		}

		// 2. Parse and validate the token.
		token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
			// Ensure the signing method is what we expect (HMAC).
			if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method: %v", token.Header["alg"])
			}
			// Return our secret key to the parser so it can verify the signature.
			return []byte(secret), nil
		})

		// 3. Handle parsing errors or invalid tokens.
		if err != nil || !token.Valid {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized: invalid token"})
			return
		}

		// 4. Extract claims and inject them into the Gin context for downstream handlers to use.
		if claims, ok := token.Claims.(jwt.MapClaims); ok {
			// We store 'userID' and 'role' in the context.
			// Handlers can retrieve them using c.Get("userID")
			c.Set("userID", claims["sub"])
			c.Set("role", claims["role"])
		} else {
			c.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"error": "unauthorized: invalid claims"})
			return
		}

		// 5. If everything is successful, allow the request to proceed to the next handler.
		c.Next()
	}
}
