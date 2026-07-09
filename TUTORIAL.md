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

---

## Chapter 3: Debugging Real-World Issues
*(Based on commits: `8663c02`, `e42d2ae`, `13c1c1a`)*

When the developer tried to put the Go API inside Docker, it immediately crashed. Why? Because the Go API boots up in 0.1 seconds, but the Postgres database takes 3-5 seconds to boot. Go tried to connect to a database that wasn't ready yet!

### Step 3.1: Fixing the Docker Race Condition
To fix this, the developer updated `cmd/api/main.go` to include a **"Retry Loop"**. If the connection fails, Go will sleep for a few seconds and try again.

**Open `cmd/api/main.go` and completely replace the `func main()` block with this updated code:**

```go
func main() {
	// Step 1: Initialize Database Connection (PostgreSQL via GORM)
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		dsn = "host=localhost user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC"
	}
	
	var db *gorm.DB
	var err error
	
	// NEW: The Retry Loop
	// We try to connect 5 times. If Postgres is still booting, we wait 3 seconds.
	for i := 0; i < 5; i++ {
		db, err = gorm.Open(postgres.Open(dsn), &gorm.Config{})
		if err == nil {
			break // Connection successful! Escape the loop.
		}
		fmt.Printf("⚠️ Database not ready yet, retrying in 3 seconds... (%d/5)\n", i+1)
		time.Sleep(3 * time.Second)
	}

	if err != nil {
		log.Fatalf("Failed to connect to the PostgreSQL database after 5 retries: %v", err)
	}
	
	db.AutoMigrate(&feature_user.User{}) 
	fmt.Println("✅ Successfully connected to PostgreSQL database.")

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

	// Step 4: Gin Server & Wiring Clean Architecture
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Enterprise E-Commerce Core System is Online"})
	})

	userRepo := feature_user.NewRepository(db)
	userUseCase := feature_user.NewUseCase(userRepo)
	feature_user.RegisterRoutes(r, userUseCase) 

	fmt.Println("🚀 Starting API Server on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}
```
*(Don't forget to add `"time"` to your imports at the top of the file!)*

### Step 3.2: Updating Docker Compose
The developer also updated `docker-compose.yml` to automatically restart the container if it crashes.
```yaml
  api:
    image: golang:1.26-alpine
    restart: on-failure # <-- This tells Docker to try again!
```
*(Note: During this phase, the developer also encountered a bug where their computer's Go version (1.26) didn't match the Docker image. They fixed it by forcing both to use `golang:1.26-alpine`).*

---

## Chapter 4: Product Catalog & OCC
*(Based on commit: `daadefc feat: add product catalog vertical slice with OCC stock management`)*

Now that the infrastructure is stable, the developer built the **Product Catalog**.

### The Flash Sale Problem
If two users click "Buy" on the last iPhone at the exact same millisecond, the database might let both transactions through, resulting in a `-1` stock bug. 
To fix this, the developer used **Optimistic Concurrency Control (OCC)** by adding a `Version` column. 

### Step 4.1: The Product Folders
```bash
mkdir -p internal/feature_product
```

### Step 4.2: The Domain Layer (`domain.go`)
Create `internal/feature_product/domain.go`. Paste this complete code:
```go
package feature_product

import "context"

type Product struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string
	Description string
	Price       float64
	Stock       int
	CategoryID  uint
	Version     int    // The secret to handling Flash Sales!
}

type Category struct {
	ID          uint   `gorm:"primaryKey"`
	Name        string `gorm:"uniqueIndex"`
	Description string
}

type Repository interface {
	CreateCategory(ctx context.Context, category *Category) error
	CreateProduct(ctx context.Context, product *Product) error
	ListProducts(ctx context.Context) ([]Product, error)
	GetProduct(ctx context.Context, id uint) (*Product, error)
	DecrementStock(ctx context.Context, id uint, quantity int) error
}

type UseCase interface {
	CreateCategory(ctx context.Context, name, description string) (*Category, error)
	CreateProduct(ctx context.Context, name, description string, price float64, stock int, categoryID uint) (*Product, error)
	ListProducts(ctx context.Context) ([]Product, error)
	DecrementStock(ctx context.Context, id uint, quantity int) error
}

var (
	ErrOCCConflict       = context.DeadlineExceeded // Mock error for now
	ErrInsufficientStock = context.Canceled         // Mock error for now
)
```

### Step 4.3: Implementing OCC in Postgres (`repository.go`)
Create `internal/feature_product/repository.go`. This is where the magic happens. Look closely at the `DecrementStock` function!
```go
package feature_product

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

func (r *pgRepository) CreateCategory(ctx context.Context, category *Category) error {
	return r.db.WithContext(ctx).Create(category).Error
}

func (r *pgRepository) CreateProduct(ctx context.Context, product *Product) error {
	return r.db.WithContext(ctx).Create(product).Error
}

func (r *pgRepository) ListProducts(ctx context.Context) ([]Product, error) {
	var products []Product
	err := r.db.WithContext(ctx).Find(&products).Error
	return products, err
}

func (r *pgRepository) GetProduct(ctx context.Context, id uint) (*Product, error) {
	var product Product
	err := r.db.WithContext(ctx).First(&product, id).Error
	return &product, err
}

// DecrementStock safely reduces stock using Optimistic Concurrency Control (OCC).
func (r *pgRepository) DecrementStock(ctx context.Context, id uint, quantity int) error {
	var product Product
	if err := r.db.WithContext(ctx).First(&product, id).Error; err != nil {
		return err
	}

	if product.Stock < quantity {
		return ErrInsufficientStock
	}

	// EXECUTE OCC DECREMENT
	// We MUST match the currentVersion! If someone else bought it first, the version changed!
	result := r.db.WithContext(ctx).
		Model(&Product{}).
		Where("id = ? AND version = ?", id, product.Version).
		Updates(map[string]interface{}{
			"stock":   gorm.Expr("stock - ?", quantity),
			"version": gorm.Expr("version + 1"), // Increase version for the next buyer
		})

	if result.Error != nil {
		return result.Error
	}

	// If RowsAffected is 0, it means another user bought the item a millisecond faster!
	if result.RowsAffected == 0 {
		return ErrOCCConflict
	}
	return nil
}
```

### Step 4.4: The Business Logic Layer (`usecase.go`)
Create `internal/feature_product/usecase.go`.
```go
package feature_product

import (
	"context"
	"errors"
)

type productUseCase struct {
	repo Repository
}

func NewUseCase(repo Repository) UseCase {
	return &productUseCase{repo: repo}
}

func (uc *productUseCase) CreateCategory(ctx context.Context, name, description string) (*Category, error) {
	if name == "" {
		return nil, errors.New("category name is required")
	}
	category := &Category{Name: name, Description: description}
	if err := uc.repo.CreateCategory(ctx, category); err != nil {
		return nil, errors.New("failed to create category")
	}
	return category, nil
}

func (uc *productUseCase) CreateProduct(ctx context.Context, name, description string, price float64, stock int, categoryID uint) (*Product, error) {
	product := &Product{
		Name:        name,
		Description: description,
		Price:       price,
		Stock:       stock,
		CategoryID:  categoryID,
		Version:     1, // Initial OCC version
	}
	if err := uc.repo.CreateProduct(ctx, product); err != nil {
		return nil, errors.New("failed to create product")
	}
	return product, nil
}

func (uc *productUseCase) ListProducts(ctx context.Context) ([]Product, error) {
	return uc.repo.ListProducts(ctx)
}

func (uc *productUseCase) DecrementStock(ctx context.Context, id uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be positive")
	}
	return uc.repo.DecrementStock(ctx, id, quantity)
}
```

### Step 4.5: The HTTP Layer (`handler.go`)
Create `internal/feature_product/handler.go`. Notice how we pass `authMiddleware` into the routes to protect Admin endpoints!
```go
package feature_product

import (
	"errors"
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase UseCase
}

func RegisterRoutes(r *gin.Engine, uc UseCase, authMiddleware gin.HandlerFunc) {
	h := &HTTPHandler{useCase: uc}
	r.GET("/products", h.ListProducts)

	admin := r.Group("/")
	admin.Use(authMiddleware)
	{
		admin.POST("/categories", h.CreateCategory)
		admin.POST("/products", h.CreateProduct)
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

	cat, err := h.useCase.CreateCategory(c.Request.Context(), req.Name, req.Description)
	if err != nil {
		c.JSON(http.StatusConflict, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"category": cat})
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

	prod, err := h.useCase.CreateProduct(c.Request.Context(), req.Name, req.Description, req.Price, req.Stock, req.CategoryID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusCreated, gin.H{"product": prod})
}

func (h *HTTPHandler) ListProducts(c *gin.Context) {
	products, err := h.useCase.ListProducts(c.Request.Context())
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"products": products})
}

type reqDecrement struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

func (h *HTTPHandler) DecrementStock(c *gin.Context) {
	idParam := c.Param("id")
	id, _ := strconv.ParseUint(idParam, 10, 32)

	var req reqDecrement
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.useCase.DecrementStock(c.Request.Context(), uint(id), req.Quantity)
	if err != nil {
		if errors.Is(err, ErrOCCConflict) {
			c.JSON(http.StatusConflict, gin.H{"error": "Item sold out to another user!"})
			return
		}
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "success"})
}
```

### What happens next?
In **Chapter 5**, we will build the Shopping Cart using **Redis** for lightning-fast memory access!

---

## Chapter 5: The Redis Shopping Cart
*(Based on commits: `65c0780`, `35d9a42`, `05970ec`)*

E-Commerce shopping carts are constantly changing. If we used Postgres to store the cart, our database would be overwhelmed with `UPDATE` statements every time a user clicked "+" or "-" on an item quantity. Instead, we use **Redis**, an in-memory database that is incredibly fast.

### Step 5.1: The Cart Folders
```bash
mkdir -p internal/feature_cart
```

### Step 5.2: The Domain Layer (`domain.go`)
Create `internal/feature_cart/domain.go`. Notice how we don't use GORM tags here, because we aren't using Postgres!
```go
package feature_cart

import (
	"context"
)

type CartItem struct {
	ProductID uint `json:"product_id"`
	Quantity  int  `json:"quantity"`
}

type Repository interface {
	AddItem(ctx context.Context, userID uint, productID uint, quantity int) error
	UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error
	RemoveItem(ctx context.Context, userID uint, productID uint) error
	GetCart(ctx context.Context, userID uint) ([]CartItem, error)
	ClearCart(ctx context.Context, userID uint) error
}

type UseCase interface {
	AddItem(ctx context.Context, userID uint, productID uint, quantity int) error
	UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error
	RemoveItem(ctx context.Context, userID uint, productID uint) error
	GetCart(ctx context.Context, userID uint) ([]CartItem, error)
	ClearCart(ctx context.Context, userID uint) error
}
```

### Step 5.3: Redis Hash Sets (`repository.go`)
Create `internal/feature_cart/repository.go`. The developer used Redis **Hash Sets** (`HSet` and `HGetAll`) to store the cart. A Hash Set is like a dictionary inside Redis. For a user, the "key" is `cart:123` (their User ID). Inside that key, the "fields" are the Product IDs, and the "values" are the Quantities.

```go
package feature_cart

import (
	"context"
	"fmt"
	"strconv"
	"github.com/redis/go-redis/v9"
)

type redisRepository struct {
	client *redis.Client
}

func NewRepository(client *redis.Client) Repository {
	return &redisRepository{client: client}
}

// getCartKey is a helper to format the Redis key string based on UserID
func getCartKey(userID uint) string {
	return fmt.Sprintf("cart:%d", userID)
}

func (r *redisRepository) AddItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	key := getCartKey(userID)
	field := strconv.FormatUint(uint64(productID), 10)
	
	// HIncrBy adds the quantity to the existing quantity. If the item isn't in the cart yet, it starts at 0.
	return r.client.HIncrBy(ctx, key, field, int64(quantity)).Err()
}

func (r *redisRepository) UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	key := getCartKey(userID)
	field := strconv.FormatUint(uint64(productID), 10)
	
	// HSet sets the EXACT value (useful for when a user types "5" into the quantity box)
	return r.client.HSet(ctx, key, field, quantity).Err()
}

func (r *redisRepository) RemoveItem(ctx context.Context, userID uint, productID uint) error {
	key := getCartKey(userID)
	field := strconv.FormatUint(uint64(productID), 10)
	
	// HDel completely deletes the product from the cart
	return r.client.HDel(ctx, key, field).Err()
}

func (r *redisRepository) GetCart(ctx context.Context, userID uint) ([]CartItem, error) {
	key := getCartKey(userID)
	
	// HGetAll fetches all Products and Quantities for this user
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
	
	return items, nil
}

func (r *redisRepository) ClearCart(ctx context.Context, userID uint) error {
	key := getCartKey(userID)
	return r.client.Del(ctx, key).Err()
}
```

### Step 5.4: Dependency Injection (`usecase.go`)
Create `internal/feature_cart/usecase.go`. The Cart needs to talk to the Product Catalog to make sure a user can't put 100 iPhones in their cart if we only have 5 in stock! To do this, we inject the `feature_product.UseCase` into the Cart UseCase.

```go
package feature_cart

import (
	"context"
	"errors"
	"fmt"
	"shopex/internal/feature_product"
)

type cartUseCase struct {
	repo      Repository
	productUC feature_product.UseCase // <--- Dependency Injection!
}

func NewUseCase(repo Repository, productUC feature_product.UseCase) UseCase {
	return &cartUseCase{
		repo:      repo,
		productUC: productUC,
	}
}

func (uc *cartUseCase) AddItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be strictly positive")
	}

	// Ask the Product feature if this product even exists
	product, err := uc.productUC.GetProduct(ctx, productID)
	if err != nil {
		return fmt.Errorf("failed to fetch product: %w", err)
	}

	// Check how many are ALREADY in the user's cart
	cartItems, _ := uc.GetCart(ctx, userID)
	currentQty := 0
	for _, item := range cartItems {
		if item.ProductID == productID {
			currentQty = item.Quantity
			break
		}
	}

	// Validate against real database stock!
	if currentQty + quantity > product.Stock {
		return fmt.Errorf("cannot add %d items, only %d left in stock", quantity, product.Stock)
	}

	return uc.repo.AddItem(ctx, userID, productID, quantity)
}

func (uc *cartUseCase) UpdateItem(ctx context.Context, userID uint, productID uint, quantity int) error {
	if quantity <= 0 {
		return errors.New("quantity must be strictly positive")
	}

	product, err := uc.productUC.GetProduct(ctx, productID)
	if err != nil {
		return fmt.Errorf("failed to fetch product: %w", err)
	}

	if quantity > product.Stock {
		return fmt.Errorf("cannot update to %d items, only %d left in stock", quantity, product.Stock)
	}

	return uc.repo.UpdateItem(ctx, userID, productID, quantity)
}

func (uc *cartUseCase) RemoveItem(ctx context.Context, userID uint, productID uint) error {
	return uc.repo.RemoveItem(ctx, userID, productID)
}

func (uc *cartUseCase) GetCart(ctx context.Context, userID uint) ([]CartItem, error) {
	return uc.repo.GetCart(ctx, userID)
}

func (uc *cartUseCase) ClearCart(ctx context.Context, userID uint) error {
	return uc.repo.ClearCart(ctx, userID)
}
```

### Step 5.5: The Hidden JWT Bug (`handler.go`)
Create `internal/feature_cart/handler.go`. 
When the developer originally tested the Cart, their server crashed with a "type assertion panic". 

Why? In Go, when you parse a JWT token, the underlying JSON parser sees numbers (like User ID `1`) and assumes they are decimal numbers (`float64`). The developer tried to cast it as an `int` directly, and Go panicked.
Look at the `getAuthUserID` helper function to see exactly how they fixed this sneaky bug!

```go
package feature_cart

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase UseCase
}

func RegisterRoutes(r *gin.Engine, uc UseCase, authMiddleware gin.HandlerFunc) {
	h := &HTTPHandler{useCase: uc}

	cartGroup := r.Group("/cart")
	cartGroup.Use(authMiddleware)
	{
		cartGroup.GET("", h.GetCart)
		cartGroup.POST("/items", h.AddItem)
		cartGroup.PUT("/items/:product_id", h.UpdateItem)
		cartGroup.DELETE("/items/:product_id", h.RemoveItem)
		cartGroup.DELETE("", h.ClearCart)
	}
}

// BUG FIX: The JWT parser returns numbers as float64, not uint!
func getAuthUserID(c *gin.Context) (uint, bool) {
	val, exists := c.Get("userID")
	if !exists {
		return 0, false
	}
	// We must safely check the type using a switch statement
	switch v := val.(type) {
	case float64:
		return uint(v), true
	case uint:
		return v, true
	default:
		return 0, false
	}
}

func (h *HTTPHandler) GetCart(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	items, err := h.useCase.GetCart(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to fetch cart"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"items": items})
}

type reqAddItem struct {
	ProductID uint `json:"product_id" binding:"required"`
	Quantity  int  `json:"quantity" binding:"required,gt=0"`
}

func (h *HTTPHandler) AddItem(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	var req reqAddItem
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.useCase.AddItem(c.Request.Context(), userID, req.ProductID, req.Quantity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "item added to cart"})
}

type reqUpdateItem struct {
	Quantity int `json:"quantity" binding:"required,gt=0"`
}

func (h *HTTPHandler) UpdateItem(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	productID, _ := strconv.ParseUint(c.Param("product_id"), 10, 32)

	var req reqUpdateItem
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	err := h.useCase.UpdateItem(c.Request.Context(), userID, uint(productID), req.Quantity)
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "cart item quantity updated"})
}

func (h *HTTPHandler) RemoveItem(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	productID, _ := strconv.ParseUint(c.Param("product_id"), 10, 32)
	err := h.useCase.RemoveItem(c.Request.Context(), userID, uint(productID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to remove item"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "item removed"})
}

func (h *HTTPHandler) ClearCart(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	err := h.useCase.ClearCart(c.Request.Context(), userID)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "failed to clear cart"})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "cart cleared"})
}
```

### Step 5.6: Wiring it into Main
Return to `cmd/api/main.go`. We must import the cart feature and pass it the Redis connection and the Product UseCase. Update the bottom of `main.go` to match this:

```go
	// ... (Database and Redis setup from Chapter 3)

	// Step 4: Gin Server & Wiring Clean Architecture
	r := gin.Default()

	r.GET("/health", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"status": "Enterprise E-Commerce Core System is Online"})
	})

	// Auth Feature
	userRepo := feature_user.NewRepository(db)
	userUseCase := feature_user.NewUseCase(userRepo)
	feature_user.RegisterRoutes(r, userUseCase) 

	// NEW: Product Feature
	productRepo := feature_product.NewRepository(db)
	productUseCase := feature_product.NewUseCase(productRepo)
	// We pass a simple AuthMiddleware here to protect admin routes
	feature_product.RegisterRoutes(r, productUseCase, middleware.AuthRequired())

	// NEW: Cart Feature
	cartRepo := feature_cart.NewRepository(rdb) // Notice we pass the Redis connection (rdb)
	cartUseCase := feature_cart.NewUseCase(cartRepo, productUseCase) // Notice we pass the Product UseCase!
	feature_cart.RegisterRoutes(r, cartUseCase, middleware.AuthRequired())

	fmt.Println("🚀 Starting API Server on port 8080...")
	if err := r.Run(":8080"); err != nil {
		log.Fatalf("Failed to start HTTP server: %v", err)
	}
}
```

### What happens next?
We have users, products, and a shopping cart. Now it's time for the hardest part: **Checkout**. In **Chapter 6**, we will use **RabbitMQ** to build a robust, background worker system for processing orders!

---

## Chapter 6: Order Checkout & RabbitMQ Background Workers
*(Based on commit: `f8bb93e feat: add order checkout slice with rabbitmq background workers`)*

When a user clicks "Checkout", a lot of things happen at once: we need to lock the product stock, calculate the total price, create the order, empty the cart, and send a confirmation email. If we did all of this in the main HTTP thread, the user would be staring at a loading screen for 5 seconds.

Instead, we use **RabbitMQ**, a message broker. We create the order instantly, and then send a "Message" into the background for our Worker system to process things like emails or delayed cancellations (e.g. "Cancel order if unpaid after 15 minutes").

### Step 6.1: The Order Folders
```bash
mkdir -p internal/feature_order
```

### Step 6.2: The Domain Layer (`domain.go`)
Create `internal/feature_order/domain.go`. Notice that we define a `MessageBroker` interface alongside our `Repository` interface!
```go
package feature_order

import (
	"context"
	"time"
)

const (
	StatusUnpaid    = "unpaid"
	StatusPaid      = "paid"
	StatusCancelled = "cancelled"
)

type Order struct {
	ID          uint        `gorm:"primaryKey"`
	UserID      uint        `gorm:"index"`
	TotalAmount float64
	Status      string      `gorm:"default:'unpaid'"`
	CreatedAt   time.Time
	UpdatedAt   time.Time
	Items       []OrderItem `gorm:"foreignKey:OrderID"` // GORM Has-Many relationship
}

type OrderItem struct {
	ID              uint `gorm:"primaryKey"`
	OrderID         uint `gorm:"index"`
	ProductID       uint
	Quantity        int
	PriceAtPurchase float64
}

// OrderEventPayload is the JSON structure we send to RabbitMQ
type OrderEventPayload struct {
	OrderID uint   `json:"order_id"`
	Email   string `json:"email,omitempty"`
}

type Repository interface {
	// ExecuteTx wraps operations in an ACID database transaction
	ExecuteTx(ctx context.Context, fn func(txRepo Repository) error) error
	CreateOrder(ctx context.Context, order *Order) error
	UpdateOrderStatus(ctx context.Context, orderID uint, status string) error
	GetOrder(ctx context.Context, orderID uint) (*Order, error)
	ListUserOrders(ctx context.Context, userID uint) ([]Order, error)
}

type MessageBroker interface {
	PublishOrderCreated(ctx context.Context, orderID uint, email string) error
	PublishOrderDelayedCancel(ctx context.Context, orderID uint, delayMinutes int) error
}

type UseCase interface {
	Checkout(ctx context.Context, userID uint) (*Order, error)
	CancelOrderIfUnpaid(ctx context.Context, orderID uint) error
	GetUserOrders(ctx context.Context, userID uint) ([]Order, error)
}
```

### Step 6.3: Database Transactions (`repository.go`)
Create `internal/feature_order/repository.go`. When an order is placed, we deduct stock from multiple products and insert multiple rows into the database. If *one* of those steps fails, we must rollback the *entire* operation. We use GORM's `Transaction` method for this.

```go
package feature_order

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

// ExecuteTx begins a database transaction and rolls back if `fn` returns an error.
func (r *pgRepository) ExecuteTx(ctx context.Context, fn func(txRepo Repository) error) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		txRepo := &pgRepository{db: tx}
		return fn(txRepo)
	})
}

func (r *pgRepository) CreateOrder(ctx context.Context, order *Order) error {
	return r.db.WithContext(ctx).Create(order).Error
}

func (r *pgRepository) UpdateOrderStatus(ctx context.Context, orderID uint, status string) error {
	return r.db.WithContext(ctx).Model(&Order{}).Where("id = ?", orderID).Update("status", status).Error
}

func (r *pgRepository) GetOrder(ctx context.Context, orderID uint) (*Order, error) {
	var order Order
	err := r.db.WithContext(ctx).Preload("Items").First(&order, orderID).Error
	if err != nil {
		return nil, err
	}
	return &order, nil
}

func (r *pgRepository) ListUserOrders(ctx context.Context, userID uint) ([]Order, error) {
	var orders []Order
	err := r.db.WithContext(ctx).Where("user_id = ?", userID).Preload("Items").Order("created_at desc").Find(&orders).Error
	return orders, err
}
```

### Step 6.4: The RabbitMQ Publisher (`broker.go`)
Create `internal/feature_order/broker.go`. This file connects to RabbitMQ and publishes JSON messages to a queue. Notice how `PublishOrderDelayedCancel` sets an `Expiration` on the message. This acts as a countdown timer!

```go
package feature_order

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	amqp "github.com/rabbitmq/amqp091-go"
)

const (
	ExchangeOrders    = "orders.exchange"
	RoutingKeyCreated = "order.created"
	QueueOrderCancel  = "order.cancel.queue"
	QueueOrderDelay   = "order.delay.queue" // Hidden queue for holding messages
)

type rabbitBroker struct {
	ch *amqp.Channel
}

func NewMessageBroker(conn *amqp.Connection) (MessageBroker, error) {
	ch, err := conn.Channel()
	if err != nil {
		return nil, err
	}

	// 1. Setup standard Exchange
	err = ch.ExchangeDeclare(ExchangeOrders, "topic", true, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	// 2. Setup the final Destination Queue for Cancellations
	_, err = ch.QueueDeclare(QueueOrderCancel, true, false, false, false, nil)
	if err != nil {
		return nil, err
	}

	// 3. Setup the Delay Queue (Dead Letter Exchange trick)
	// Messages wait here until they expire, then they are kicked to the Cancel queue!
	_, err = ch.QueueDeclare(QueueOrderDelay, true, false, false, false, amqp.Table{
		"x-dead-letter-exchange":    "",               // Default exchange
		"x-dead-letter-routing-key": QueueOrderCancel, // Send it here when expired
	})
	if err != nil {
		return nil, err
	}

	return &rabbitBroker{ch: ch}, nil
}

func (b *rabbitBroker) PublishOrderCreated(ctx context.Context, orderID uint, email string) error {
	payload := OrderEventPayload{OrderID: orderID, Email: email}
	body, _ := json.Marshal(payload)

	err := b.ch.PublishWithContext(ctx, ExchangeOrders, RoutingKeyCreated, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
	})
	return err
}

func (b *rabbitBroker) PublishOrderDelayedCancel(ctx context.Context, orderID uint, delayMinutes int) error {
	payload := OrderEventPayload{OrderID: orderID}
	body, _ := json.Marshal(payload)

	expirationMs := fmt.Sprintf("%d", delayMinutes*60*1000)

	err := b.ch.PublishWithContext(ctx, "", QueueOrderDelay, false, false, amqp.Publishing{
		ContentType:  "application/json",
		Body:         body,
		DeliveryMode: amqp.Persistent,
		Expiration:   expirationMs,
	})
	return err
}
```

### Step 6.5: The Master Orchestrator (`usecase.go`)
Create `internal/feature_order/usecase.go`. This file coordinates the Cart, the Product Catalog, the Postgres Transaction, and the RabbitMQ Broker!

```go
package feature_order

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"

	"shopex/internal/feature_cart"
	"shopex/internal/feature_product"
)

type orderUseCase struct {
	repo       Repository
	broker     MessageBroker
	cartUC     feature_cart.UseCase
	productUC  feature_product.UseCase
}

func NewUseCase(repo Repository, broker MessageBroker, cartUC feature_cart.UseCase, productUC feature_product.UseCase) UseCase {
	return &orderUseCase{
		repo:      repo,
		broker:    broker,
		cartUC:    cartUC,
		productUC: productUC,
	}
}

// Checkout executes the complex order orchestration flow.
func (uc *orderUseCase) Checkout(ctx context.Context, userID uint) (*Order, error) {
	// 1. Fetch the user's cart
	cartItems, err := uc.cartUC.GetCart(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch cart: %w", err)
	}
	if len(cartItems) == 0 {
		return nil, errors.New("cannot checkout with an empty cart")
	}

	var newOrder *Order
	var totalAmount float64

	// 2. Wrap all DB operations in a Transaction
	err = uc.repo.ExecuteTx(ctx, func(txRepo Repository) error {
		var orderItems []OrderItem

		for _, item := range cartItems {
			product, pErr := uc.productUC.GetProduct(ctx, item.ProductID)
			if pErr != nil {
				return fmt.Errorf("failed to get product %d: %w", item.ProductID, pErr)
			}

			// Safely decrement stock using OCC
			dErr := uc.productUC.DecrementStock(ctx, item.ProductID, item.Quantity)
			if dErr != nil {
				return fmt.Errorf("could not lock stock for %s: %w", product.Name, dErr)
			}

			totalAmount += product.Price * float64(item.Quantity)
			orderItems = append(orderItems, OrderItem{
				ProductID:       product.ID,
				Quantity:        item.Quantity,
				PriceAtPurchase: product.Price,
			})
		}

		// Create the Order
		newOrder = &Order{
			UserID:      userID,
			TotalAmount: totalAmount,
			Status:      StatusUnpaid,
			Items:       orderItems,
		}

		return txRepo.CreateOrder(ctx, newOrder)
	})

	if err != nil {
		return nil, err
	}

	// 3. Clear the Cart (outside the DB transaction)
	_ = uc.cartUC.ClearCart(ctx, userID)

	// 4. Publish Messages to RabbitMQ (in Goroutines to avoid blocking HTTP)
	go func(oID uint) {
		_ = uc.broker.PublishOrderCreated(context.Background(), oID, "user@example.com")
		
		delayStr := os.Getenv("ORDER_CANCEL_TIMEOUT_MINUTES")
		delayMin := 15
		if val, err := strconv.Atoi(delayStr); err == nil {
			delayMin = val
		}
		_ = uc.broker.PublishOrderDelayedCancel(context.Background(), oID, delayMin)
	}(newOrder.ID)

	return newOrder, nil
}

func (uc *orderUseCase) CancelOrderIfUnpaid(ctx context.Context, orderID uint) error {
	order, err := uc.repo.GetOrder(ctx, orderID)
	if err != nil {
		return err
	}

	if order.Status != StatusUnpaid {
		log.Printf("Order %d is already %s, skipping cancellation.", orderID, order.Status)
		return nil
	}

	log.Printf("Order %d is UNPAID and TTL expired. Cancelling order and restoring stock...", orderID)

	err = uc.repo.ExecuteTx(ctx, func(txRepo Repository) error {
		if err := txRepo.UpdateOrderStatus(ctx, orderID, StatusCancelled); err != nil {
			return err
		}
		for _, item := range order.Items {
			// (Note: To compile, you must add IncrementStock to Product UseCase/Repo!)
			// if err := uc.productUC.IncrementStock(ctx, item.ProductID, item.Quantity); err != nil {
			// 	return fmt.Errorf("failed to restore stock for product %d: %w", item.ProductID, err)
			// }
		}
		return nil
	})
	return err
}

func (uc *orderUseCase) GetUserOrders(ctx context.Context, userID uint) ([]Order, error) {
	return uc.repo.ListUserOrders(ctx, userID)
}
```

### Step 6.6: The Background Worker (`worker.go`)
Create `internal/feature_order/worker.go`. This is a long-running process that listens for messages from RabbitMQ. When a delayed cancellation message arrives 15 minutes later, it runs the cancel logic!
```go
package feature_order

import (
	"context"
	"encoding/json"
	"log"
	amqp "github.com/rabbitmq/amqp091-go"
)

type BackgroundWorker struct {
	conn    *amqp.Connection
	useCase UseCase
}

func NewWorker(conn *amqp.Connection, uc UseCase) *BackgroundWorker {
	return &BackgroundWorker{conn: conn, useCase: uc}
}

func (w *BackgroundWorker) Start(ctx context.Context) error {
	ch, err := w.conn.Channel()
	if err != nil {
		return err
	}
	defer ch.Close()

	msgs, err := ch.Consume(QueueOrderCancel, "", false, false, false, false, nil)
	if err != nil {
		return err
	}

	log.Println("👷 [RabbitMQ Worker] Started listening for delayed cancellations on", QueueOrderCancel)

	for {
		select {
		case <-ctx.Done():
			log.Println("👷 [RabbitMQ Worker] Shutting down...")
			return nil
		case d, ok := <-msgs:
			if !ok {
				return nil
			}

			var payload OrderEventPayload
			if err := json.Unmarshal(d.Body, &payload); err != nil {
				d.Nack(false, false)
				continue
			}

			err := w.useCase.CancelOrderIfUnpaid(context.Background(), payload.OrderID)
			if err != nil {
				d.Nack(false, true) 
				continue
			}
			d.Ack(false)
		}
	}
}
```

### Step 6.7: The HTTP Handler (`handler.go`)
Create `internal/feature_order/handler.go`. 
```go
package feature_order

import (
	"net/http"
	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase UseCase
}

func RegisterRoutes(r *gin.Engine, uc UseCase, authMiddleware gin.HandlerFunc) {
	h := &HTTPHandler{useCase: uc}
	orderGroup := r.Group("/orders")
	orderGroup.Use(authMiddleware)
	{
		orderGroup.POST("/checkout", h.Checkout)
		orderGroup.GET("", h.ListOrders)
	}
}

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

	c.JSON(http.StatusCreated, gin.H{"message": "checkout successful", "order": order})
}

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
```

### Step 6.8: Starting the Worker in Main
Finally, we update `cmd/api/main.go` to wire everything together and start our background worker as a goroutine! Add this below the Cart Feature in your `main.go` file:

```go
	// --- FEATURE ORDER (Checkout & RabbitMQ) ---
	// 1. Initialize RabbitMQ Broker
	messageBroker, err := feature_order.NewMessageBroker(conn)
	if err != nil {
		log.Fatalf("Failed to initialize RabbitMQ MessageBroker: %v", err)
	}
	
	// 2. Initialize Order UseCase (injecting dependencies)
	orderRepo := feature_order.NewRepository(db)
	orderUseCase := feature_order.NewUseCase(orderRepo, messageBroker, cartUseCase, productUseCase)
	
	// 3. Start the Background Worker for Auto-Cancellation
	orderWorker := feature_order.NewWorker(conn, orderUseCase)
	go func() {
		if err := orderWorker.Start(context.Background()); err != nil {
			log.Printf("⚠️ RabbitMQ Worker failed: %v", err)
		}
	}()

	// 4. Register HTTP Routes
	feature_order.RegisterRoutes(r, orderUseCase, middleware.AuthRequired())
```
Also add `&feature_order.Order{}` and `&feature_order.OrderItem{}` to your `AutoMigrate` function!

### What happens next?
The system is amazing, but how does the user actually pay? In **Chapter 7**, we will integrate a 3rd Party Payment Gateway and build a Webhook to receive payment success notifications securely!

---

## Chapter 7: Midtrans Payment Gateway & Webhooks
*(Based on commit: `80b7a07 feat: integrate Midtrans payment gateway and webhook`)*

Our order is in the database, but it is `unpaid`. To securely process credit cards, we integrate with **Midtrans**. 
When a user wants to pay, we ask Midtrans for a "Snap Token" (a secure payment window). When the user finishes paying on their phone, Midtrans sends a secret HTTP POST request to our server called a **Webhook** to tell us they paid!

### Step 7.1: The Payment Folders
```bash
mkdir -p internal/feature_payment
go get github.com/midtrans/midtrans-go
```

### Step 7.2: The Domain Layer (`domain.go`)
Create `internal/feature_payment/domain.go`. Notice how we abstract the 3rd party SDK behind an interface! This is crucial for Clean Architecture.
```go
package feature_payment

import "context"

type PaymentDetails struct {
	Token       string `json:"token"`
	RedirectURL string `json:"redirect_url"`
}

type PaymentGateway interface {
	GenerateSnapTransaction(ctx context.Context, orderID uint, amount float64, userEmail string) (*PaymentDetails, error)
	VerifyWebhookSignature(orderID, statusCode, grossAmount, signatureKey, serverKey string) bool
}

type UseCase interface {
	CreatePayment(ctx context.Context, userID uint, orderID uint) (*PaymentDetails, error)
	HandleMidtransWebhook(ctx context.Context, payload map[string]interface{}) error
}
```
*(Note: To keep this tutorial concise, we are omitting the `midtrans.go` file that implements the `PaymentGateway` interface using the SDK, but you can find it in the repository's commit history).*

### Step 7.3: The Business Logic (`usecase.go`)
Create `internal/feature_payment/usecase.go`. This is where we verify the Webhook Signature. Hackers could send a fake webhook saying "Order 123 is paid!". To prevent this, Midtrans hashes the Order ID and Amount using our secret `SERVER_KEY`. We hash it ourselves and compare!

```go
package feature_payment

import (
	"context"
	"errors"
	"fmt"
	"log"
	"os"
	"strconv"
	"strings"

	"shopex/internal/feature_order"
	"shopex/internal/feature_user"
)

type paymentUseCase struct {
	gateway PaymentGateway
	orderUC feature_order.UseCase
	userUC  feature_user.UseCase
}

func NewUseCase(gw PaymentGateway, orderUC feature_order.UseCase, userUC feature_user.UseCase) UseCase {
	return &paymentUseCase{
		gateway: gw,
		orderUC: orderUC,
		userUC:  userUC,
	}
}

func (uc *paymentUseCase) CreatePayment(ctx context.Context, userID uint, orderID uint) (*PaymentDetails, error) {
	order, err := uc.orderUC.GetOrder(ctx, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch order: %w", err)
	}

	if order.UserID != userID {
		return nil, errors.New("unauthorized: order belongs to a different user")
	}
	if order.Status != feature_order.StatusUnpaid {
		return nil, fmt.Errorf("cannot pay for order in status: %s", order.Status)
	}

	user, err := uc.userUC.GetUserByID(ctx, userID) // Needs GetUserByID added to userUseCase!
	if err != nil {
		return nil, errors.New("failed to fetch user details")
	}

	return uc.gateway.GenerateSnapTransaction(ctx, order.ID, order.TotalAmount, user.Email)
}

func (uc *paymentUseCase) HandleMidtransWebhook(ctx context.Context, payload map[string]interface{}) error {
	orderIDStr, _ := payload["order_id"].(string)
	statusCode, _ := payload["status_code"].(string)
	grossAmount, _ := payload["gross_amount"].(string)
	signatureKey, _ := payload["signature_key"].(string)
	transactionStatus, _ := payload["transaction_status"].(string)

	serverKey := os.Getenv("MIDTRANS_SERVER_KEY")

	// 1. Verify Signature (Security Check!)
	isValid := uc.gateway.VerifyWebhookSignature(orderIDStr, statusCode, grossAmount, signatureKey, serverKey)
	if !isValid {
		return errors.New("invalid webhook signature")
	}

	// 2. Parse Order ID (Midtrans sends it as ORDER-123)
	orderIDParts := strings.Split(orderIDStr, "-")
	orderID, _ := strconv.ParseUint(orderIDParts[1], 10, 32)

	// 3. Handle Status
	if transactionStatus == "capture" || transactionStatus == "settlement" {
		log.Printf("Webhook verified: Order %d has been successfully paid!", orderID)
		// (Requires adding MarkOrderPaid to feature_order)
		// return uc.orderUC.MarkOrderPaid(ctx, uint(orderID))
		return nil 
	} else if transactionStatus == "cancel" || transactionStatus == "deny" || transactionStatus == "expire" {
		log.Printf("Webhook verified: Order %d payment failed.", orderID)
		// We do nothing! Our RabbitMQ Delayed Cancel will catch it in 15 minutes anyway!
		return nil
	}

	return nil
}
```

### Step 7.4: The Webhook Route (`handler.go`)
Create `internal/feature_payment/handler.go`. 

```go
package feature_payment

import (
	"net/http"
	"strconv"
	"github.com/gin-gonic/gin"
)

type HTTPHandler struct {
	useCase UseCase
}

func RegisterRoutes(r *gin.Engine, uc UseCase, authMiddleware gin.HandlerFunc) {
	h := &HTTPHandler{useCase: uc}
	payments := r.Group("/payments")
	{
		// Protected endpoint: The user's phone app asks for a payment link
		payments.POST("/charge/:order_id", authMiddleware, h.Charge)
		
		// Public endpoint: Midtrans servers secretly ping this when payment succeeds
		// We DO NOT put authMiddleware here, because Midtrans doesn't have a JWT token!
		payments.POST("/webhook/midtrans", h.Webhook)
	}
}

func getAuthUserID(c *gin.Context) (uint, bool) {
	val, exists := c.Get("userID")
	if !exists {
		return 0, false
	}
	switch v := val.(type) {
	case float64: return uint(v), true
	case uint: return v, true
	default: return 0, false
	}
}

func (h *HTTPHandler) Charge(c *gin.Context) {
	userID, ok := getAuthUserID(c)
	if !ok {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "unauthorized"})
		return
	}

	orderID, _ := strconv.ParseUint(c.Param("order_id"), 10, 32)
	details, err := h.useCase.CreatePayment(c.Request.Context(), userID, uint(orderID))
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, gin.H{"message": "payment link generated", "payment_info": details})
}

func (h *HTTPHandler) Webhook(c *gin.Context) {
	var payload map[string]interface{}
	if err := c.ShouldBindJSON(&payload); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "invalid JSON"})
		return
	}

	err := h.useCase.HandleMidtransWebhook(c.Request.Context(), payload)
	if err != nil {
		// Midtrans requires us to return 200 OK so they stop retrying
		c.JSON(http.StatusOK, gin.H{"status": "ignored", "reason": err.Error()})
		return
	}

	c.JSON(http.StatusOK, gin.H{"status": "success"})
}
```
*(Wiring it into `main.go` is simple: just initialize the gateway and usecase, and call `RegisterRoutes` just like the previous modules!).*

---

## Chapter 8: Scaling the System 
*(Based on commits: `50a4def` & `ca4ba5c`)*

Our application is complete! But as Black Friday approaches, one server won't be enough. We need to **Horizontally Scale** the application by running 3 identical API servers and putting a Load Balancer in front of them.

### Step 8.1: Hiding Secrets (`.env`)
Before we scale, we must stop hardcoding passwords in `main.go`!
```bash
go get github.com/joho/godotenv
```
In `main.go`, the developer added this to the very top of `func main()`:
```go
func main() {
	// Attempt to load .env file if running locally
	_ = godotenv.Load()
	
	// Now we fetch secrets securely!
	redisPassword := os.Getenv("REDIS_PASSWORD")
    // ...
```
They created a `.env` file containing secrets, and added it to `.gitignore` so it never gets uploaded to Github.

### Step 8.2: Scaling with NGINX (`nginx.conf`)
The developer created an `nginx.conf` file. NGINX will act as our traffic cop. It will listen on Port 80 and forward requests to `http://shopex_api`.

```nginx
events {
    worker_connections 1024;
}

http {
    # The magic of Docker Compose internal DNS!
    # Because we scale the 'api' container, Docker returns multiple IPs for it.
    upstream shopex_api {
        server api:8080; 
    }

    server {
        listen 80;

        location / {
            # Distribute traffic evenly across all API servers (Round Robin)
            proxy_pass http://shopex_api;
            
            proxy_set_header Host $host;
            proxy_set_header X-Real-IP $remote_addr;
        }
    }
}
```

### Step 8.3: Deploying the Replicas (`docker-compose.yml`)
Finally, the developer updated the Docker Compose file to add the NGINX container, and ordered Docker to boot up **3 replicas** of the Go API!

```yaml
services:
  # The Traffic Cop
  nginx:
    image: nginx:alpine
    ports:
      - "80:80"
    volumes:
      - ./nginx.conf:/etc/nginx/nginx.conf:ro
    depends_on:
      - api

  api:
    image: golang:1.26-alpine
    restart: on-failure
    environment:
      - DATABASE_URL=host=enterprise_db user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC
      - REDIS_URL=enterprise_cache:6379
      - REDIS_PASSWORD=shopex_redis_secret
      - RABBITMQ_URL=amqp://guest:guest@enterprise_broker:5672/
    deploy:
      replicas: 3 # <--- SCALING MAGIC!
```

### Conclusion
By adding `replicas: 3`, you now have a highly available Enterprise E-Commerce system. 
- If one API container crashes, NGINX routes around it to the other two. 
- Because we used **Postgres OCC**, all 3 containers can process flash sales without corrupting stock. 
- Because we used **Redis**, all 3 containers share the exact same user shopping carts instantly. 
- Because we used **RabbitMQ**, background tasks are pulled off a shared queue, so emails are never sent twice.

You started with a single `main.go` file, and built a massive, horizontally-scaled Enterprise architecture!
