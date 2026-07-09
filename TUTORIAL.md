# Zero to Hero: Building an Enterprise Go API

Welcome! In this tutorial, you are going to learn how to build a massive, highly scalable E-Commerce backend from scratch. 

We will not just write code; we will explain **why** we are writing it. You will learn Enterprise architecture, how databases work, and most importantly, the "grammar" of the Go programming language.

---

## Chapter 1: The Blueprint & Go Grammar

Before we write a single line of code, we need to understand the language we are speaking and the house we are building.

### 1.1 The Go Language: Grammar for Newbies
Programming languages are just like English. They have nouns, verbs, and sentences. If you understand the grammar, you can read any code.

**1. Structs (The Nouns)**
In Go, if you want to define a "thing" (like a User, a Product, or a Car), you use a `struct`. 
```go
type Car struct {
    Color string
    Speed int
}
```
*Translation:* "There is a type of thing called a Car. It has a Color (which is text) and a Speed (which is a number)."

**2. Functions (The Verbs)**
Functions are actions. They do things. 
```go
func StartEngine() {
    // Vroom!
}
```
Notice the parenthesis `()` *after* the word `StartEngine`. That is where you put the **inputs** for the action. For example, `func Drive(miles int)` means "Drive, and I will tell you how many miles to drive."

**3. Receiver Functions (Methods) & The Anatomy of a Go Function**
Sometimes, an action belongs exclusively to a specific noun. Let's look at a real, complex function from our database code and break down exactly what every single piece of grammar means:

```go
func (r *pgRepository) FindByID(ctx context.Context, id uint) (*User, error) {
    // database code here...
}
```

This looks terrifying to a newbie, but it reads like a simple English sentence once you know the grammar. Let's slice it into 4 parts:

**Part A: The Receiver `(r *pgRepository)`**
In Go, if you put parenthesis **BEFORE** the function name, it is called a **"Receiver"**. It means this function *belongs* to a specific struct (noun). 
- `*pgRepository` is the struct (our Postgres Database noun).
- `r` is just a variable name we give it so we can use it inside the function. 
*Translation:* "This action belongs exclusively to the Postgres Repository."

**Part B: The Name `FindByID`**
This is simply the name of the verb/action.

**Part C: The Arguments/Inputs `(ctx context.Context, id uint)`**
The parenthesis **AFTER** the name are the inputs required to perform the action.
- `id uint`: To find a user, you must give me their ID (which is an unsigned integer/number).
- `ctx context.Context`: This is a built-in Go feature that tracks the lifespan of the request (e.g., if the user cancels their web request, the context tells the database to stop searching).

**Part D: The Returns `(*User, error)`**
In most languages, a function can only give you ONE result back. **Go is famous for returning MULTIPLE results at once.** The parenthesis at the very end tell you exactly what the function will hand back to you when it finishes.
- `*User`: If successful, it hands you back a pointer to the User it found.
- `error`: If something went wrong (like the database crashed), it hands you back an error.
*Translation:* "When I finish, I promise to give you either a User object, OR an error message explaining why I failed."

If you can read that signature, you can read 90% of the Go code in the world!

### 1.2 The Architecture (Clean Architecture & DDD)
When newbies build their first API, they often put all their code into one massive `main.go` file. When the project grows to 10,000 lines, it becomes a nightmare.

To prevent this, we use **Domain-Driven Design (DDD)** and **Clean Architecture**:
1. **Folders by Feature (DDD):** Instead of grouping all database files together, we group files by *Feature*. We will have a `feature_user` folder, a `feature_cart` folder, etc.
2. **The Layers (Clean Architecture):** Inside each feature, we strictly divide the code into 4 files:
   - `domain.go`: The definitions (Structs/Nouns).
   - `repository.go`: The database interactions.
   - `usecase.go`: The actual business logic (The Brains).
   - `handler.go`: The HTTP web server (Translates internet requests to the UseCase).

By separating the "Brains" (`usecase`) from the "Database" (`repository`), we can easily test our logic without needing a real database!

---

## Chapter 2: Infrastructure & Setup

Let's get our hands dirty. We are going to set up our project folder, our database, and our automation tools.

### 2.1 Starting the Project
Open your terminal and create a new folder. Then, initialize a Go module.
```bash
mkdir shopex-api
cd shopex-api
go mod init shopex
```
A `go.mod` file will appear. This is like a receipt that keeps track of all the 3rd-party code libraries we download from the internet.

### 2.2 Automation: The `Makefile`
Typing long commands in the terminal (like `go test -v -cover ./...`) every single day gets annoying. Developers invented a tool called **Make** to solve this.

Create a file named exactly `Makefile` (no extension) in your root folder:
```makefile
test:
	go test -v -cover ./...

run:
	go run cmd/api/main.go
```
Now, instead of typing a huge command, you can just type `make test` in your terminal, and it will run the long command for you automatically! It's simply a shortcut menu.

### 2.3 The Infrastructure: `docker-compose.yml`
Our Go API needs a Database to save Users, a Cache (Redis) for the Shopping Cart, and a Message Broker (RabbitMQ) for background tasks.

Installing these manually on your computer is hard and messy. Instead, we use **Docker**. Docker downloads perfectly pre-configured "containers" (mini virtual computers) that run these services for us.

Create a `docker-compose.yml` file:
```yaml
services:
  # 1. The Database
  postgres_db:
    image: postgres:15-alpine
    ports:
      - "5432:5432"
    env_file:
      - .env

  # 2. The Shopping Cart Memory
  redis_cache:
    image: redis:7-alpine
    ports:
      - "6379:6379"

  # 3. The Message Broker
  rabbitmq:
    image: rabbitmq:3-management-alpine
    ports:
      - "5672:5672"
```
When you run `docker-compose up -d`, Docker will download Postgres, Redis, and RabbitMQ and run them silently in the background!

### 2.4 Secrets: The `.env` File
Never put passwords directly into your code! If you upload your code to GitHub, hackers will steal your database password.

Create a `.env` file (which is a hidden file used to store secrets):
```env
DATABASE_URL="host=localhost user=postgres password=secret dbname=shopex port=5432"
```
Create a `.gitignore` file and add `.env` to it. This tells Git, "Never upload the `.env` file to the internet!"

---

## Chapter 3: Users & Authentication

Every E-Commerce app needs users. Let's build our very first Clean Architecture feature: **User Registration and Login**.

Create a new folder: `internal/feature_user/`

### 3.1 The Domain (`domain.go`)
First, we define our Nouns (Structs) and our Rules (Interfaces).

```go
type User struct {
    ID       uint   `gorm:"primaryKey"`
    Email    string `gorm:"unique"`
    Password string
}

// The Rules for our Database
type Repository interface {
    Create(ctx context.Context, user *User) error
    FindByEmail(ctx context.Context, email string) (*User, error)
}
```
*Note:* The `gorm` tags tell our database how to build the tables (e.g., make sure no two users have the same email).

### 3.2 The Repository (`repository.go`)
Now we write the code that actually talks to Postgres.

```go
type pgRepository struct {
    db *gorm.DB
}

func (r *pgRepository) Create(ctx context.Context, user *User) error {
    // This translates to: INSERT INTO users (email, password) VALUES (...)
    return r.db.WithContext(ctx).Create(user).Error
}
```
Because of the `(r *pgRepository)` receiver, the `Create` function belongs exclusively to Postgres.

### 3.3 The Brains (`usecase.go`)
This is where the magic happens. We never save raw passwords to the database because if we get hacked, the hackers will know everyone's password. 

Instead, we **Hash** them using a library called BCrypt.

```go
import "golang.org/x/crypto/bcrypt"

func (u *usecase) Register(ctx context.Context, email, password string) error {
    // 1. Hash the password
    hashedBytes, _ := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
    
    // 2. Create the User noun
    newUser := &User{
        Email:    email,
        Password: string(hashedBytes),
    }

    // 3. Tell the Repository to save it
    return u.repo.Create(ctx, newUser)
}
```

When a user logs in, we generate a **JWT (JSON Web Token)**. A JWT is like a digital VIP wristband. Once the user proves their password is correct, we hand them this wristband. For every future request (like buying an item), they show us the wristband instead of their password!

---

## Chapter 4: Products & Optimistic Concurrency Control

Now we need things to sell. Let's build the Product Catalog.

Create a new folder: `internal/feature_product/`

### 4.1 The Flash Sale Problem
Imagine we have **1 iPhone** left in stock.
Two users click "Buy" at the exact same millisecond. 
- The database checks the stock for User A: `Stock is 1. Okay to buy!`
- The database checks the stock for User B: `Stock is 1. Okay to buy!`
- Both transactions succeed. The stock goes to `-1`. We just sold a phone we do not have!

This is a classic concurrency bug. To solve it, Enterprise APIs use **Optimistic Concurrency Control (OCC)**.

### 4.2 The Solution: The Version Column
We add a `Version` number to our Product struct.

```go
type Product struct {
    ID    uint
    Name  string
    Stock int
    Version int // <-- The Magic OCC Column!
}
```

Every time the product is updated, the `Version` goes up by 1.

When User A and User B click "Buy" at the exact same time, the database tries to run this SQL command:
```sql
UPDATE products 
SET stock = stock - 1, version = version + 1 
WHERE id = 1 AND version = 1;
```

If User A's command reaches the database one millisecond faster, it succeeds! The stock becomes `0`, and the Version becomes `2`.

When User B's command executes, it looks for a product with `id = 1 AND version = 1`. But the version is now `2`! The database returns `0 Rows Affected`. User B gets an error saying, *"Sorry, out of stock!"*

### 4.3 Implementing OCC in Go
In our `repository.go`, we use GORM to execute this exact logic:

```go
func (r *pgRepository) DecrementStock(ctx context.Context, id uint, quantity int, currentVersion int) error {
    result := r.db.WithContext(ctx).
        Model(&Product{}).
        Where("id = ? AND version = ? AND stock >= ?", id, currentVersion, quantity).
        Updates(map[string]interface{}{
            "stock":   gorm.Expr("stock - ?", quantity),
            "version": gorm.Expr("version + 1"),
        })

    if result.RowsAffected == 0 {
        return errors.New("optimistic lock exception: stock changed or insufficient")
    }
    return nil
}
```
This single block of code is what separates amateur APIs from Enterprise APIs that can handle Black Friday traffic!

### Up Next...
In **Chapter 5**, we will build the Shopping Cart using **Redis** for lightning-fast memory access!
