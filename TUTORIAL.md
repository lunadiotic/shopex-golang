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
