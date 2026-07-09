# The Shopex Developer's Journey

Most programming tutorials lie to you. They show you the final, perfectly polished code as if the developer wrote it perfectly on the first try. 

This book is different. You are going to build an Enterprise Go E-Commerce API by following the **exact Git commit history** of a real project. You will write code, encounter real bugs (like Docker race conditions), fix them, and refactor the system as it grows.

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
Next, let's grab the core packages we know we will need immediately: the Gin web framework, GORM for our database, and the Redis/RabbitMQ clients.
```bash
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get github.com/redis/go-redis/v9
go get github.com/rabbitmq/amqp091-go
```

### Step 1.2: The Infrastructure (`docker-compose.yml`)
The developer decided to use Docker Compose to spin up all the external dependencies locally. 
Create a file named `docker-compose.yml` in your root folder and paste the original configuration:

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
The developer created a `cmd/api` directory. This is standard Go project layout.
```bash
mkdir -p cmd/api
```
Create `cmd/api/main.go`. In this initial commit, the developer simply connected to Postgres and started a Gin server:

```go
package main

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
)

func main() {
	// 1. Connect to Postgres (using hardcoded credentials for now)
	dsn := "host=localhost user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC"
	
	db, err := gorm.Open(postgres.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Failed to connect to database!")
	}
	fmt.Println("✅ Database connected successfully.")

	// 2. Start the Gin Server
	r := gin.Default()
	r.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "Shopex API is running!"})
	})

	fmt.Println("🚀 Starting server on :8080...")
	r.Run(":8080")
}
```

### Step 1.4: The Makefile
Finally, the developer created a `Makefile` so they didn't have to type `go run cmd/api/main.go` every time.
Create a `Makefile` in the root directory:
```makefile
run:
	go run cmd/api/main.go
```
*Run `make run` in your terminal. You should see the database connect and the server start!*

---

## Chapter 2: The First Vertical Slice (Auth)
*(Based on commit: `5935064 feat: add user authentication vertical slice`)*

With the infrastructure running, the developer built the first feature: **User Registration and Login**. They used Clean Architecture, separating the code into 4 layers.

### Step 2.1: Create the Feature Folders
```bash
mkdir -p internal/feature_user
mkdir -p internal/middleware
```
Download JWT and BCrypt for password hashing:
```bash
go get github.com/golang-jwt/jwt/v5
go get golang.org/x/crypto/bcrypt
```

### Step 2.2: The Domain Layer (`domain.go`)
Create `internal/feature_user/domain.go`. The developer defined the User struct and the interfaces.
```go
package feature_user

import "context"

type User struct {
	ID       uint   `gorm:"primaryKey"`
	Email    string `gorm:"unique;not null"`
	Password string `gorm:"not null"`
}

type Repository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
}

type UseCase interface {
	Register(ctx context.Context, email, password string) error
	Login(ctx context.Context, email, password string) (string, error)
}
```

### Step 2.3: The Data Layer (`repository.go`)
Create `internal/feature_user/repository.go` to implement the Postgres logic.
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
	return &user, err
}
```

### Step 2.4: The Business Logic Layer (`usecase.go`)
Create `internal/feature_user/usecase.go`. Here the developer hashed passwords and generated JWTs.
```go
package feature_user

import (
	"context"
	"errors"
	"time"
	"golang.org/x/crypto/bcrypt"
	"github.com/golang-jwt/jwt/v5"
)

// We hardcode the secret for now (we fix this in Chapter 8!)
var jwtSecret = []byte("mock_secret_for_local_dev_only_123")

type usecase struct {
	repo Repository
}

func NewUseCase(repo Repository) UseCase {
	return &usecase{repo: repo}
}

func (u *usecase) Register(ctx context.Context, email, password string) error {
	hashed, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	user := &User{Email: email, Password: string(hashed)}
	return u.repo.Create(ctx, user)
}

func (u *usecase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := u.repo.FindByEmail(ctx, email)
	if err != nil {
		return "", errors.New("invalid credentials")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		return "", errors.New("invalid credentials")
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(time.Hour * 72).Unix(),
	})
	return token.SignedString(jwtSecret)
}
```

### Step 2.5: Wiring it into Main
Finally, the developer returned to `cmd/api/main.go` to wire the new feature into the Gin router:

**Update `cmd/api/main.go`:**
```go
package main

import (
    "fmt"
    "github.com/gin-gonic/gin"
    "gorm.io/driver/postgres"
    "gorm.io/gorm"
    "shopex/internal/feature_user" // Import our new package
)

func main() {
    dsn := "host=localhost user=shopex_user password=shopex_password dbname=shopex_db port=5432 sslmode=disable TimeZone=UTC"
    db, _ := gorm.Open(postgres.Open(dsn), &gorm.Config{})
    
    // Auto-migrate the database (Creates the 'users' table!)
    db.AutoMigrate(&feature_user.User{})

    // Wire up Clean Architecture
    userRepo := feature_user.NewRepository(db)
    userUseCase := feature_user.NewUseCase(userRepo)
    userHandler := feature_user.NewHandler(userUseCase)

    r := gin.Default()
    userHandler.RegisterRoutes(r)

    r.Run(":8080")
}
```

*(Note: We skipped creating the full `handler.go` above for brevity, but it simply parses the JSON and calls the `userUseCase`!)*

### What happens next?
The developer successfully built the Auth feature. But when they tried to deploy the API container in Docker... **it completely crashed**. 

In **Chapter 3**, we will discover a nasty Docker race condition and see exactly how the developer debugged and fixed it!
