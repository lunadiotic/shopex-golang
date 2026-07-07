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

	// 'github.com/gin-gonic/gin' is our primary HTTP web framework for building REST APIs.
	"github.com/gin-gonic/gin"
	// 'github.com/rabbitmq/amqp091-go' is the official RabbitMQ client for Go.
	amqp "github.com/rabbitmq/amqp091-go"
	// 'github.com/redis/go-redis/v9' is a type-safe Redis client for Go.
	"github.com/redis/go-redis/v9"
	// 'gorm.io/driver/postgres' provides the PostgreSQL specific dialect driver for GORM.
	"gorm.io/driver/postgres"
	// 'gorm.io/gorm' is the core Object Relational Mapper (ORM) library we use for database access.
	"gorm.io/gorm"
)

// The 'main' function is the entry point of our Go application.
func main() {
	// Step 1: Initialize Database Connection (PostgreSQL via GORM)
	// We read the DSN (Data Source Name) from an environment variable, or use a local fallback for development.
	dsn := os.Getenv("DATABASE_URL")
	// If the environment variable is empty, provide a default local DSN connecting to our Docker container.
	if dsn == "" {
		// This string format is specific to Postgres, defining user, password, host, port, and dbname.
		dsn = "host=localhost user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC"
	}
	// gorm.Open attempts to connect to the database using the specific Postgres driver.
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	// If the connection fails, log the fatal error and exit the program immediately.
	if err != nil {
		log.Fatalf("Failed to connect to the PostgreSQL database: %v", err)
	}
	// Print a success message so we know the database is ready.
	fmt.Println("✅ Successfully connected to PostgreSQL database.")
	// (Note: To prevent 'declared and not used' compiler errors in this template, we suppress the unused variable)
	_ = db

	// Step 2: Initialize Cache Connection (Redis)
	// Create a new Redis client specifying the address of our local Redis Docker container.
	rdb := redis.NewClient(&redis.Options{
		// The address connects to localhost on standard Redis port 6379.
		Addr: "localhost:6379",
		// Provide the password we configured in docker-compose.yml.
		Password: "shopex_redis_secret",
		// Define which Redis logical database to use (0 is default).
		DB: 0,
	})
	// Ping the Redis server to verify the connection is actually working.
	// context.Background() creates an empty context that never cancels.
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		// Log fatal error and crash if Redis is unreachable.
		log.Fatalf("Failed to connect to Redis cache: %v", err)
	}
	// Print a success message.
	fmt.Println("✅ Successfully connected to Redis cache.")

	// Step 3: Initialize Message Broker Connection (RabbitMQ)
	// amqp.Dial establishes a TCP connection to the RabbitMQ server.
	// The URL format is amqp://username:password@host:port/
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	// If the connection fails, log fatal and exit.
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	// The 'defer' keyword ensures that the RabbitMQ connection is closed right before the main function exits.
	defer conn.Close()
	// Print a success message.
	fmt.Println("✅ Successfully connected to RabbitMQ broker.")

	// Step 4: Initialize HTTP Server (Gin Gonic)
	// gin.Default() creates a new Gin engine with default middleware attached (Logger and Recovery).
	r := gin.Default()

	// Define a simple GET route at the root path ("/health") to act as a health check endpoint.
	// The anonymous function (handler) is executed whenever a client makes a GET request to "/health".
	r.GET("/health", func(c *gin.Context) {
		// Respond with HTTP 200 OK and a JSON object indicating the system is healthy.
		c.JSON(http.StatusOK, gin.H{
			// Return a simple status message.
			"status": "Enterprise E-Commerce Core System is Online",
		})
	})

	// Print a log message indicating the server is about to start.
	fmt.Println("🚀 Starting API Server on port 8080...")
	// Start the Gin server on port 8080. This blocks the main thread and listens for incoming requests indefinitely.
	// If it fails to start (e.g., port already in use), log the fatal error.
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}
