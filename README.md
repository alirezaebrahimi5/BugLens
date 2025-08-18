
# Go DDD Backend Boilerplate for InsightLens

This project is a Domain-Driven Design (DDD) backend architecture template in Go, designed for an advanced UX analytics and error monitoring platform similar to Clarity, Hotjar, and Sentry.

---

## 📂 Project Structure

### **cmd/server/**
**`main.go`**
- Application entry point
- Loads configuration
- Initializes DB, message brokers, and logger
- Registers services and HTTP handlers
- Starts HTTP server

---

### **configs/**
**`config.yaml`**
- Default configuration values (database, Redis, NATS, ports, logging levels)

---

### **deployments/docker/**
**`Dockerfile`**
- Instructions for building Go application image
- Multi-stage build for smaller image size

---

### **deployments/**
**`docker-compose.yml`**
- Local development services (Postgres, Redis, ClickHouse, NATS, ElasticSearch)
- Internal network configuration

---

### **internal/application/{svc}/**
Application layer services — Commands & Queries handling.

**`commands.go`**
- Defines Command structs (e.g., `CreateSession`, `LogError`, `CreateProject`)
- Command handlers to execute domain logic

**`queries.go`**
- Defines Query structs (e.g., `GetSessionByID`, `ListProjects`, `GetErrorStats`)
- Query handlers for fetching data from repositories

**`service.go`**
- Coordinates command/query execution
- Orchestrates transactions and events

---

### **internal/domain/{aggregate}/**
Domain layer — Business rules & core models.

**`aggregate.go`**
- Aggregate root struct (e.g., `Session`, `Project`, `ErrorLog`)
- Business methods and state transitions
- Enforces domain invariants

**`repository.go`**
- Repository interfaces for persisting aggregates
- No database-specific code

**`valueobjects.go`**
- Immutable value objects (e.g., `UserAgent`, `ErrorType`, `SessionPath`)
- Validation logic

---

### **internal/domain/common/**
**`errors.go`**
- Domain error definitions (`DomainError`, `ValidationError`)

**`types.go`**
- Shared domain types (`UUID`, `Timestamp`)

---

### **internal/infrastructure/http/**
**`middleware.go`**
- HTTP middlewares (Auth, Logging, Request ID, Rate Limiting)

**`routes.go`**
- API route definitions and handler registration

**`handlers_*.go`**
- API handlers for sessions, projects, and errors
- Request validation and execution of commands/queries

---

### **internal/infrastructure/persistence/migrations/**
**`0001_init.sql`**
- Initial table creation (`projects`, `sessions`, `error_logs`)

**`0002_indexes.sql`**
- Database indexes for performance

---

### **internal/infrastructure/persistence/pg/**
**`db.go`**
- PostgreSQL connection pool setup

**`*_repo.go`**
- Repository implementations using SQL

---

### **internal/infrastructure/telemetry/**
**`logger.go`**
- Logging setup (Zap, Logrus, etc.)

**`metrics.go`**
- Metrics collection (Prometheus)

---

### **internal/infrastructure/messaging/**
**`nats.go`**
- NATS connection and publish/subscribe event handling

---

### **internal/pkg/config/**
**`config.go`**
- Loads and parses YAML configuration

---

### **internal/pkg/id/**
**`ulid.go`**
- ULID/UUID generation

---

### **internal/pkg/jsonx/**
**`jsonx.go`**
- JSON helper utilities

---

### **internal/pkg/timeutil/**
**`clock.go`**
- Time utilities with abstraction for testability

---

## 🚀 Features
- Clean DDD structure
- Separation of concerns
- Ready for microservices or monolith
- PostgreSQL persistence
- NATS for event messaging
- Prometheus metrics integration
- Docker-ready

## 🛠 How to Use
1. Clone the repo
2. Fill in logic for domain models, services, and handlers
3. Run migrations
4. Start the server

## 📜 License
MIT License
