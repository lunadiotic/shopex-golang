# The Shopex Developer's Journey

Most programming tutorials lie to you. They show you the final, perfectly polished code as if the developer wrote it perfectly on the first try. 

This book is different. You are going to build an Enterprise Go E-Commerce API by following the **exact Git commit history** of a real project. You will write code, encounter real bugs (like Docker race conditions), fix them, and refactor the system as it grows.

**This is a build-along tutorial.** Every single file is provided with 100% complete code. If you copy and paste these files exactly as written, your application will work perfectly.

---

## Chapter 1: Project Initialization
*(Based on commit: `3caec01 chore: initialize project infrastructure and go module`)*

Let's begin exactly where the original developer began. We need to set up our folder, our Go module, and our infrastructure (Database, Redis, RabbitMQ) using Docker.

### Step 1.1: Initialize the Project
Open your terminal and type:
```bash
mkdir shopex-api
cd shopex-api
go mod init shopex
```
Next, let's grab the core packages we know we will need immediately:
```bash
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/redis/go-redis/v9
go get github.com/rabbitmq/amqp091-go
```

### Step 1.2: The Infrastructure (`docker-compose.yml`)
Create a file named `docker-compose.yml` in your root folder and paste this exact configuration:

```yaml
services:
  enterprise_db:
    image: postgres:15-alpine
    ports:
      - "5432:5432"
    environment:
      POSTGRES_USER: shopex_user
      POSTGRES_PASSWORD: shopex_password
      POSTGRES_DB: shopex_db
    volumes:
      - postgres_data:/var/lib/postgresql/data

  enterprise_cache:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  enterprise_broker:
    image: rabbitmq:3-management-alpine
    ports:
      - "5672:5672"
      - "15672:15672"

volumes:
  postgres_data:
```
*Run `docker-compose up -d` in your terminal to start the databases.*

### Step 1.3: The First Server (`cmd/api/main.go`)
Create the folders for the API:
```bash
mkdir -p cmd/api
```
Create `cmd/api/main.go` and paste this **complete code**:

```go
// The package 'main' declares this file as a standalone executable program rather than a library.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// Step 1: Initialize Database Connection (PostgreSQL via GORM)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to the PostgreSQL database: %v", err)
	}
	fmt.Println("✅ Successfully connected to PostgreSQL database.")
	_ = db // Suppress unused error for now

	// Step 2: Initialize Cache Connection (Redis)
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		Password: "shopex_redis_secret",
		DB: 0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis cache: %v", err)
	}
	fmt.Println("✅ Successfully connected to Redis cache.")

	// Step 3: Initialize Message Broker Connection (RabbitMQ)
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()
	fmt.Println("✅ Successfully connected to RabbitMQ broker.")

	// Step 4: Initialize HTTP Server (Gin Gonic)
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{
			"status": "Enterprise E-Commerce Core System is Online",
		})
	})

	fmt.Println("🚀 Starting API Server on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}
```

### Step 1.4: The Makefile
Create a `Makefile` in the root directory:
```makefile
run:
	go run cmd/api/main.go
```
*Run `make run` in your terminal. You should see the database connect and the server start!*

---

## Chapter 2: The First Vertical Slice (Auth)
*(Based on commit: `5935064 feat: add user authentication vertical slice`)*

With the infrastructure running, let's build the **User Registration and Login**. We use Clean Architecture, separating the code into 4 strict files.

### Step 2.1: Create the Feature Folders
```bash
mkdir -p internal/feature_user
mkdir -p internal/middleware
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
```

### Step 2.2: The Domain Layer (`domain.go`)
Create `internal/feature_user/domain.go`. Paste this complete code:
```go
package feature_user

import (
	"context"
	"time"
	"gorm.io/gorm"
)

type User struct {
	ID           uint           `gorm:"primaryKey"`
	Email        string         `gorm:"uniqueIndex;not null"`
	PasswordHash string         `gorm:"not null"`
	Role         string         `gorm:"default:'customer'"`
	CreatedAt    time.Time
	UpdatedAt    time.Time
	DeletedAt    gorm.DeletedAt `gorm:"index"`
}

type Repository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
}

type UseCase interface {
	Register(ctx context.Context, email, password string) (*User, error)
	Login(ctx context.Context, email, password string) (string, error)
}
```

### Step 2.3: The Data Layer (`repository.go`)
Create `internal/feature_user/repository.go`. Paste this complete code:
```go
package feature_user

import (
	"context"
	"gorm.io/gorm"
)

type pgRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &pgRepository{db: db}
}

func (r *pgRepository) Create(ctx context.Context, user *User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *pgRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	if err != nil {
		return nil, err
	}
	return &user, nil
}
```

### Step 2.4: The Business Logic Layer (`usecase.go`)
Create `internal/feature_user/usecase.go`. Paste this complete code:
```go
package feature_user

import (
	"context"
	"errors"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"golang.org/x/crypto/bcrypt"
)

type userUseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) UseCase {
	return &userUseCase{repo: repo}
}

func (uc *userUseCase) Register(ctx context.Context, email, password string) (*User, error) {
	hashedBytes, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, errors.New("failed to hash password")
	}

	user := &User{
		Email:        email,
		PasswordHash: string(hashedBytes),
		Role:         "customer",
	}

	if err := uc.repo.Create(ctx, user); err != nil {
		return nil, errors.New("failed to create user (email might already exist)")
	}

	return user, nil
}

func (uc *userUseCase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := uc.repo.FindByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password))
	if err != nil {
		return "", errors.New("invalid email or password")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":  user.ID,
		"role": user.Role,
		"exp":  time.Now().Add(time.Hour * 24).Unix(),
	})

	secret := os.Getenv("JWT_SECRET")
	if secret == "" {
		secret = "fallback_secret" 
	}

	tokenString, err := token.SignedString([]byte(secret))
	if err != nil {
		return "", errors.New("failed to generate token")
	}

	return tokenString, nil
}
```

### Step 2.5: The HTTP Layer (`handler.go`)
Create `internal/feature_user/handler.go`. Paste this complete code:
```go
package feature_user

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase UseCase
}

func RegisterRoutes(r *gin.Engine, uc UseCase) {
	h := &HTTPHandler{useCase: uc}
	userGroup := r.Group("/users")
	{
		userGroup.POST("/register", h.Register)
		userGroup.POST("/login", h.Login)
		userGroup.POST("/logout", h.Logout)
	}
}

type reqUser struct {
	Email    string `json:"email" binding:"required,email"`
	Password string `json:"password" binding:"required,min=6"`
}

func (h *HTTPHandler) Register(c *gin.Context) {
	var req reqUser
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user, err := h.useCase.Register(c.Request.Context(), req.Email, req.Password)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, gin.H{
		"message": "user registered successfully",
		"user": gin.H{"id": user.ID, "email": user.Email, "role": user.Role},
	})
}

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

	c.SetCookie("jwt_token", token, 86400, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "login successful"})
}

func (h *HTTPHandler) Logout(c *gin.Context) {
	c.SetCookie("jwt_token", "", -1, "/", "", false, true)
	c.JSON(http.StatusOK, gin.H{"message": "logout successful"})
}
```

### Step 2.6: Wiring it into Main
Return to `cmd/api/main.go`. We must import our new package, run `AutoMigrate` to create the SQL table, and register the Gin routes. **Replace** your `main.go` file with this exact code:

```go
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"

	"github.com/gin-gonic/gin"
	amqp "github.com/rabbitmq/amqp091-go"
	"github.com/redis/go-redis/v9"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	
	"shopex/internal/feature_user" // <--- Import our new feature!
)

func main() {
	// Step 1: Database
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC"
	}
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		log.Fatalf("Failed to connect to the PostgreSQL database: %v", err)
	}
	
	// <--- NEW: Automatically create the 'users' table in Postgres!
	db.AutoMigrate(&feature_user.User{}) 
	
	fmt.Println("✅ Successfully connected to PostgreSQL database.")

	// Step 2: Redis
	rdb := redis.NewClient(&redis.Options{
		Addr: "localhost:6379",
		Password: "shopex_redis_secret",
		DB: 0,
	})
	if err := rdb.Ping(context.Background()).Err(); err != nil {
		log.Fatalf("Failed to connect to Redis cache: %v", err)
	}
	fmt.Println("✅ Successfully connected to Redis cache.")

	// Step 3: RabbitMQ
	conn, err := amqp.Dial("amqp://guest:guest@localhost:5672/")
	if err != nil {
		log.Fatalf("Failed to connect to RabbitMQ: %v", err)
	}
	defer conn.Close()
	fmt.Println("✅ Successfully connected to RabbitMQ broker.")

	// Step 4: Gin Server & Wiring Clean Architecture
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Enterprise E-Commerce Core System is Online"})
	})

	// <--- NEW: Wire up the Clean Architecture Layers
	userRepo := feature_user.NewRepository(db)
	userUseCase := feature_user.NewUseCase(userRepo)
	feature_user.RegisterRoutes(r, userUseCase) // Connect the HTTP Handler

	fmt.Println("🚀 Starting API Server on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}
```

### What happens next?
The developer successfully built the Auth feature. But when they tried to deploy the API container in Docker... **it completely crashed**. 

In **Chapter 3**, we will discover a nasty Docker race condition and see exactly how the developer debugged and fixed it!
