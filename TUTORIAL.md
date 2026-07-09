# Zero to Hero: Building an Enterprise Go API

Welcome to the ultimate step-by-step guide to building a highly scalable E-Commerce backend from scratch. 

This book is written for beginners. You do not just read this book; you **code along** with it. By the end, you will have a working, enterprise-grade Go API on your computer.

---

## Chapter 1: Setup & Initialization

Let's start from absolute zero. We will create our project folder and download the tools we need.

### Step 1.1: Create the Project Folder
Open your terminal (Command Prompt or Terminal) and type the following commands to create a new folder and move inside it:
```bash
mkdir shopex-api
cd shopex-api
```

### Step 1.2: Initialize Go Modules
Go needs a receipt to track the libraries we download. Run this command:
```bash
go mod init shopex
```
*You will see a new file called `go.mod` appear in your folder.*

### Step 1.3: Download Required Libraries
We need three external libraries: Gin (for our web server), GORM (for our database), and BCrypt (for password hashing). Run this command:
```bash
go get github.com/gin-gonic/gin
go get gorm.io/gorm
go get gorm.io/driver/postgres
go get golang.org/x/crypto/bcrypt
```
*You will see a new file called `go.sum` appear. This locks the versions of the libraries you just downloaded.*

---

## Chapter 2: The Infrastructure

Our API needs a Database to store users and products. We will use Docker to easily spin up PostgreSQL.

### Step 2.1: Create the Secrets File
In your code editor, create a new file named `.env` in the root folder. Paste this inside:
```env
DATABASE_URL="host=localhost user=postgres password=secret dbname=shopex port=5432 sslmode=disable TimeZone=UTC"
```
*(This tells our Go app how to log into the database later).*

### Step 2.2: Create the Docker Compose File
Create a new file named `docker-compose.yml` in the root folder. Paste this inside:
```yaml
services:
  postgres_db:
    image: postgres:15-alpine
    ports:
      - "5432:5432"
    environment:
      POSTGRES_USER: postgres
      POSTGRES_PASSWORD: secret
      POSTGRES_DB: shopex
```

### Step 2.3: Start the Database
Go back to your terminal and run:
```bash
docker-compose up -d
```
*Docker will silently download Postgres and start running your database in the background!*

---

## Chapter 3: Users & Authentication

Now we write our Go code! We use "Clean Architecture", meaning we separate our code into 4 strict files: Domain, Repository, UseCase, and Handler.

### Step 3.1: Create the Folders
In your terminal, create the folder structure:
```bash
mkdir -p internal/feature_user
```

### Step 3.2: Create the Domain (`domain.go`)
The Domain file holds our Nouns (Structs) and Rules (Interfaces). 
Create a file at `internal/feature_user/domain.go` and paste this:
```go
package feature_user

import "context"

// 1. The Noun
type User struct {
	ID       uint   `gorm:"primaryKey"`
	Email    string `gorm:"unique"`
	Password string
}

// 2. The Rules for the Database
type Repository interface {
	Create(ctx context.Context, user *User) error
	FindByEmail(ctx context.Context, email string) (*User, error)
}
```

### Step 3.3: Create the Database Logic (`repository.go`)
This file actually talks to Postgres.
Create a file at `internal/feature_user/repository.go` and paste this:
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
    // Saves the user to the Postgres database
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *pgRepository) FindByEmail(ctx context.Context, email string) (*User, error) {
	var user User
    // Searches Postgres for the email
	err := r.db.WithContext(ctx).Where("email = ?", email).First(&user).Error
	return &user, err
}
```

### Step 3.4: Create the Business Logic (`usecase.go`)
This is the "Brain". We never save raw passwords, so we hash them here.
Create a file at `internal/feature_user/usecase.go` and paste this:
```go
package feature_user

import (
	"context"
	"golang.org/x/crypto/bcrypt"
)

type usecase struct {
	repo Repository
}

func NewUseCase(repo Repository) *usecase {
	return &usecase{repo: repo}
}

func (u *usecase) Register(ctx context.Context, email, password string) error {
	// 1. Hash the password securely
	hashedBytes, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)

	// 2. Create the User object
	newUser := &User{
		Email:    email,
		Password: string(hashedBytes),
	}

	// 3. Save it via the Repository
	return u.repo.Create(ctx, newUser)
}
```

---

## Chapter 4: Products & Optimistic Concurrency Control

Now we need a Product Catalog! 

### Step 4.1: Create the Folders
```bash
mkdir -p internal/feature_product
```

### Step 4.2: Create the Domain (`domain.go`)
Create a file at `internal/feature_product/domain.go` and paste this:
```go
package feature_product

import "context"

type Product struct {
	ID      uint   `gorm:"primaryKey"`
	Name    string
	Stock   int
	Version int    // The secret to handling Flash Sales!
}

type Repository interface {
	DecrementStock(ctx context.Context, id uint, quantity int, currentVersion int) error
}
```

### Step 4.3: The Flash Sale Database Logic (`repository.go`)
If two people buy the last iPhone at the exact same millisecond, the `Version` column protects us from overselling.
Create `internal/feature_product/repository.go`:
```go
package feature_product

import (
	"context"
	"errors"
	"gorm.io/gorm"
)

type pgRepository struct {
	db *gorm.DB
}

func NewRepository(db *gorm.DB) Repository {
	return &pgRepository{db: db}
}

// DecrementStock uses Optimistic Concurrency Control
func (r *pgRepository) DecrementStock(ctx context.Context, id uint, quantity int, currentVersion int) error {
	result := r.db.WithContext(ctx).
		Model(&Product{}).
		// We MUST match the currentVersion! If someone else bought it first, the version changed.
		Where("id = ? AND version = ? AND stock >= ?", id, currentVersion, quantity).
		Updates(map[string]interface{}{
			"stock":   gorm.Expr("stock - ?", quantity),
			"version": gorm.Expr("version + 1"), // Increase version for the next buyer
		})

	if result.RowsAffected == 0 {
		return errors.New("optimistic lock exception: out of stock or price changed")
	}
	return nil
}
```

### Up Next...
In Chapter 5, we will build the actual Web Server (main.go) so we can test these features in Postman!
