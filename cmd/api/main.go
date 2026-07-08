// The package 'main' declares this file as a standalone executable program rather than a library.
package main

// The 'import' block includes standard library packages and external dependencies we need.
import (
	// 'context' is used to pass cancellation signals and deadlines to database/network calls.
	"context"
	// 'fmt' is used for formatted string printing and outputting to the console.
	"fmt"
	// 'log' is used to output error messages and execution states with timestamps.
	"log"
	// 'net/http' provides HTTP client and server implementations.
	"net/http"
	// 'os' allows us to read environment variables (e.g., DB connection strings).
	"os"
	// 'time' allows us to pause execution for retries.
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/midtrans/midtrans-go"
	amqp "github.com/rabbitmq/amqp091-go"
	// 'github.com/redis/go-redis/v9' is a type-safe Redis client for Go.
	"github.com/redis/go-redis/v9"
	// 'gorm.io/driver/postgres' provides the PostgreSQL specific dialect driver for GORM.
	"gorm.io/driver/postgres"
	// 'gorm.io/gorm' is the core Object Relational Mapper (ORM) library we use for database access.
	"gorm.io/gorm"

	// Import our newly created feature and middleware!
	"shopex/internal/feature_cart"
	"shopex/internal/feature_order"
	"shopex/internal/feature_payment"
	"shopex/internal/feature_product"
	"shopex/internal/feature_user"
	"shopex/internal/middleware"
)

// The 'main' function is the entry point of our Go application.
func main() {
	// Attempt to load .env file if running locally (outside Docker)
	// It's okay if it fails (e.g. in production Docker where env vars are injected directly)
	_ = godotenv.Load()

	// Step 1: Initialize Database Connection (PostgreSQL via GORM)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC"
	}
	
	var db *gorm.DB
	var err error
	// Retry loop: The database container takes a few seconds to boot up. We will retry 5 times.
	for i := 0; i < 5; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			break
		}
		fmt.Printf("⚠️ Database not ready yet, retrying in 3 seconds... (%d/5)\n", i+1)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to the PostgreSQL database after retries: %v", err)
	}
	fmt.Println("✅ Successfully connected to PostgreSQL database.")

	// AutoMigrate will automatically create the tables based on our structs.
	if err := db.AutoMigrate(
		&feature_user.User{},
		&feature_product.Category{},
		&feature_product.Product{},
		&feature_order.Order{},
		&feature_order.OrderItem{},
	); err != nil {
		log.Fatalf("Failed to auto-migrate database schema: %v", err)
	}
	fmt.Println("✅ Database schema migrated successfully.")

	// Step 2: Initialize Cache Connection (Redis)
	// We check environment variable to see if we are in docker
	redisAddr := "localhost:6379"
	if os.Getenv("DATABASE_URL") != "" {
		// If DATABASE_URL is set, we are likely inside docker-compose
		redisAddr = "enterprise_cache:6379"
	}
	rdb := redis.NewClient(&redis.Options{
		Addr:     redisAddr,
		Password: "shopex_redis_secret",
		DB:       0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis cache: %v", err)
	}
	fmt.Println("✅ Successfully connected to Redis cache.")

	// Step 3: Initialize Message Broker Connection (RabbitMQ)
	var conn *amqp.Connection
	// Retry loop: RabbitMQ also takes a few seconds to start up.
	for i := 0; i < 5; i++ {
		conn, err = amqp.Dial("amqp://guest:guest@localhost:5672/")
		if err == nil {
			break
		}
		// In docker-compose, 'localhost' might fail for RabbitMQ since the service name is 'enterprise_broker'.
		// We fallback to the docker-compose service name if localhost fails.
		conn, err = amqp.Dial("amqp://guest:guest@enterprise_broker:5672/")
		if err == nil {
			break
		}
		fmt.Printf("⚠️ RabbitMQ not ready yet, retrying in 3 seconds... (%d/5)\n", i+1)
		time.Sleep(3 * time.Second)
	}
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ after retries: %v", err)
	}
	defer conn.Close()
	fmt.Println("✅ Successfully connected to RabbitMQ broker.")

	// Step 4: Initialize HTTP Server (Gin Gonic)
	r := gin.Default()

	// Global Middleware: Inject Container Hostname (Server ID) into every response
	r.Use(func(c *gin.Context) {
		hostname, err := os.Hostname()
		if err != nil {
			hostname = "unknown-server"
		}
		c.Writer.Header().Set("X-Server-ID", hostname)
		c.Next()
	})

	// Basic health check
	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Enterprise E-Commerce Core System is Online"})
	})

	// ========================================================================
	// DEPENDENCY INJECTION & ROUTING
	// ========================================================================
	
	// 1. Instantiate the Repository (Data Layer)
	userRepo := feature_user.NewRepository(db)
	
	// 2. Instantiate the UseCase (Business Logic Layer)
	userUseCase := feature_user.NewUseCase(userRepo)
	
	// 3. Register the HTTP Handlers, passing in the UseCase
	feature_user.RegisterRoutes(r, userUseCase)

	// --- FEATURE PRODUCT (Catalog) ---
	productRepo := feature_product.NewRepository(db)
	productUseCase := feature_product.NewUseCase(productRepo)
	// We pass the auth middleware so the product handler can protect its admin routes.
	feature_product.RegisterRoutes(r, productUseCase, middleware.AuthRequired())

	// Cart UseCase now requires the Product UseCase to validate stock on Add/Update
	cartRepo := feature_cart.NewRepository(rdb)
	cartUseCase := feature_cart.NewUseCase(cartRepo, productUseCase)

	// Cart requires the Auth Middleware to extract the JWT userID for all endpoints.
	feature_cart.RegisterRoutes(r, cartUseCase, middleware.AuthRequired())

	// --- FEATURE ORDER (Checkout & RabbitMQ) ---
	// 1. Initialize RabbitMQ Broker
	messageBroker, err := feature_order.NewMessageBroker(conn)
	if err != nil {
		log.Fatalf("Failed to initialize RabbitMQ MessageBroker: %v", err)
	}
	
	// 2. Initialize Order UseCase (injecting dependencies)
	orderRepo := feature_order.NewRepository(db)
	orderUseCase := feature_order.NewUseCase(orderRepo, messageBroker, cartUseCase, productUseCase)
	feature_order.RegisterRoutes(r, orderUseCase, middleware.AuthRequired())

	// --- FEATURE PAYMENT ---
	// In production, Midtrans server key should be set in .env
	midtransServerKey := os.Getenv("MIDTRANS_SERVER_KEY")
	paymentGateway := feature_payment.NewMidtransGateway(midtransServerKey, midtrans.Sandbox)
	paymentUseCase := feature_payment.NewUseCase(paymentGateway, orderUseCase, userUseCase)
	feature_payment.RegisterRoutes(r, paymentUseCase, middleware.AuthRequired())

	// --- BACKGROUND WORKERS ---
	orderWorker := feature_order.NewWorker(conn, orderUseCase)
	go func() {
		if err := orderWorker.Start(context.Background()); err != nil {
			log.Printf("⚠️ RabbitMQ Worker failed: %v", err)
		}
	}()

	// Demonstration of Auth Middleware usage:
	// Any route wrapped in `middleware.AuthRequired()` forces the client to have a valid JWT cookie.
	r.GET("/protected", middleware.AuthRequired(), func(c *gin.Context) {
		// Because the middleware parsed the token, we can extract the user ID safely.
		userID, _ := c.Get("userID")
		role, _ := c.Get("role")
		c.JSON(http.StatusOK, gin.H{
			"message": "Welcome to the secret area!",
			"userID":  userID,
			"role":    role,
		})
	})

	// Start the server
	fmt.Println("🚀 Starting API Server on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}
