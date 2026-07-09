# Shopex E-Commerce Core API

An Enterprise-grade E-Commerce backend built with **Golang**, designed for extreme concurrency, strict data consistency, and horizontal scalability.

## 🚀 Technology Stack

- **Language:** Go 1.26
- **Web Framework:** Gin Gonic
- **Primary Database:** PostgreSQL (via GORM)
- **Caching & Carts:** Redis
- **Message Broker:** RabbitMQ
- **Payment Gateway:** Midtrans Go SDK
- **Load Balancing:** NGINX (Reverse Proxy)
- **Containerization:** Docker & Docker Compose

## 🏗 Architecture & Patterns

This system is built using a powerful combination of enterprise design patterns:

### 1. Domain-Driven Design (DDD) & Bounded Contexts
Instead of grouping files technically (e.g., all controllers in one folder), the codebase is organized by **Domain Features** (`feature_user`, `feature_cart`, `feature_order`). Each bounded context contains its own Models, Repositories, UseCases, and Handlers, acting as an isolated micro-domain.

### 2. Clean Architecture (N-Tier)
Inside every Domain Feature folder, we enforce strict layering:
- **Domain Layer:** Core models and interfaces (`domain.go`).
- **Data Layer:** Database implementations (`repository.go`).
- **Business Logic Layer:** The brain of the app (`usecase.go`).
- **Delivery Layer:** HTTP Handlers and Webhooks (`handler.go`).

### 3. The Repository Pattern
We abstract raw database queries (GORM/Redis) behind interfaces in the Domain layer. This ensures the Business Logic is completely decoupled from the underlying storage mechanism, making it highly maintainable.

### 4. Test-Driven Development (TDD)
By utilizing the Repository pattern, we heavily rely on the `testify/mock` library to create "Fake Repositories". This allowed us to write unit tests for our business logic (`usecase_test.go`) without needing a live database.

### Key Technical Achievements
- **Optimistic Concurrency Control (OCC):** The Product Catalog uses a `version` column to strictly prevent overselling during flash sales.
- **Stateless Horizontal Scaling:** The Go API is completely stateless (JWT for auth, Redis for carts), allowing infinite horizontal scaling behind an NGINX Load Balancer.
- **Asynchronous Processing:** Checkout cancellations are handled by an elegant RabbitMQ delayed background worker (15-minute TTL).
- **Cryptographic Webhooks:** Payment webhooks are validated using SHA-512 signatures to guarantee authenticity from Midtrans.

## 🛠 Prerequisites

To run this project locally, you will need:
- [Docker & Docker Compose](https://www.docker.com/) (Required for spinning up the infrastructure)
- [Go 1.26+](https://go.dev/) (Required if you wish to run/test the code outside of Docker)
- [Make](https://www.gnu.org/software/make/) (For running `make test`)

## ⚙️ How to Setup & Develop

1. **Clone the repository**
   ```bash
   git clone <repository_url>
   cd shopex-golang
   ```

2. **Setup Environment Variables**
   The project securely manages configuration via a `.env` file. We have provided a template.
   ```bash
   cp .env.example .env
   ```
   *(Edit the `.env` file to include your real Midtrans Server/Client keys if you are testing live payments.)*

3. **Start the Infrastructure**
   We use Docker Compose to instantly spin up Postgres, Redis, RabbitMQ, NGINX, and 3 horizontally scaled instances of the Go API.
   ```bash
   docker-compose up --scale api=3 --build -d
   ```
   *The NGINX Load Balancer will now be listening on `http://localhost:8080` and round-robin routing your requests to the 3 Go containers!*

4. **Verify it is running**
   Hit the health check endpoint. You will notice the `X-Server-ID` header changing as NGINX routes your traffic!
   ```bash
   curl -i http://localhost:8080/health
   ```

## 🧪 How to Test

We enforce a strict **Test-Driven Development (TDD)** approach with over 85% Code Coverage.

To run the entire test suite locally (which uses mocked interfaces for Repositories and Gateways):

```bash
make test
```

## 📚 Postman Collection

For manual API exploration, import the `shopex_postman_collection.json` file located in the root directory into your Postman workspace. It includes pre-configured routes for Auth, Products, Carts, Orders, and Payments.

---
*Built with ❤️ using Go.*
