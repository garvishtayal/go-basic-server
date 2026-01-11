# Architecture & Project Structure

This document explains the folder structure, architectural decisions, and design patterns used in this project.

## Folder Structure

### `/cmd/server`

**Purpose**: Application entry point  
**Contents**: `main.go`

- Thin entry point that loads configuration and bootstraps the application
- Follows Go's standard project layout recommendation
- Separates executable concerns from library code

**Why**: The `cmd/` directory is Go's conventional location for application entry points. This allows multiple binaries in larger projects (`cmd/api`, `cmd/cli`, etc.).

### `/internal`

**Purpose**: Private application code (not importable by other projects)  
**Convention**: Go's `internal/` directory ensures encapsulation - packages here can only be imported by packages within the same parent directory tree.

#### `/internal/app`

**Purpose**: Application initialization and dependency injection  
**Contents**: `app.go`

- Constructs the dependency graph (repo → service → handler)
- Initializes the HTTP router
- Wires all components together

**Design Pattern**: Dependency Injection Container  
**Why**: Centralizes object creation, making dependencies explicit and testable. Easy to swap implementations (e.g., `UserMemoryRepository` vs `UserGormRepository`).

#### `/internal/config`

**Purpose**: Configuration management  
**Contents**: `env.go`, `database.go`

- Environment variable loading and defaults
- Database connection setup
- Centralized configuration access

**Why**: Single source of truth for configuration. Easy to add new config sources (files, secrets managers) without changing application code.

#### `/internal/domain`

**Purpose**: Domain models (business entities)  
**Contents**: `user.go` and other entity definitions

- Pure domain models with business rules
- GORM tags for persistence (separation of concerns)
- No framework-specific dependencies

**Why**: Domain models are the core of your business logic. Keeping them in a separate package ensures they're not polluted with infrastructure concerns.

#### `/internal/handlers`

**Purpose**: HTTP request/response handling (Presentation Layer)  
**Contents**: `user_handler.go` and other HTTP handlers

- Receives HTTP requests
- Validates request format
- Delegates business logic to services
- Formats HTTP responses

**Responsibilities**:
- Request parsing (JSON, query params)
- HTTP status code decisions
- Response formatting

**Why**: Thin controllers/handlers keep the HTTP layer decoupled from business logic. Easy to swap Gin for another framework.

#### `/internal/services`

**Purpose**: Business logic layer  
**Contents**: `user_service.go` and other service implementations

- Contains business rules and validation
- Orchestrates domain operations
- No knowledge of HTTP or database specifics

**Responsibilities**:
- Business validation
- Transaction coordination
- Complex business workflows

**Why**: Services encapsulate business logic independent of delivery mechanism (HTTP, gRPC, CLI). Makes business logic testable without HTTP mocks.

#### `/internal/repositories`

**Purpose**: Data access layer abstraction  
**Contents**: 
- `user_repo.go` - Repository interface
- `user_gorm.go` - GORM implementation
- `user_memory.go` - In-memory implementation (testing/development)

**Design Pattern**: Repository Pattern  
**Interface**: `UserRepository` defines the contract

**Why**: 
- Abstracts data access from business logic
- Enables swapping storage backends (PostgreSQL → MongoDB, SQLite → in-memory)
- Makes services testable with mock repositories
- Single Responsibility: repositories only handle data persistence

**Implementation Strategy**: Interface in `user_repo.go`, implementations in separate files. This demonstrates multiple implementations of the same interface.

#### `/internal/routes`

**Purpose**: Route registration and HTTP routing  
**Contents**: `routes.go`, `user_routes.go`

- Registers routes with the router
- Groups related routes
- Maps HTTP methods to handlers

**Why**: Separating routes from handlers keeps routing logic organized. Easy to add middleware, versioning, or API groups.

## Data Flow

```
HTTP Request
    ↓
[routes] → Route registration
    ↓
[handlers] → Request parsing, validation
    ↓
[services] → Business logic, validation
    ↓
[repositories] → Data access
    ↓
[database] → PostgreSQL via GORM
```

## Dependency Graph

```
main.go
    ↓
app.New()
    ├── config.NewPostgresDB() → *gorm.DB
    ├── repositories.NewUserGormRepository(db) → UserRepository
    ├── services.NewUserService(repo) → UserService
    ├── handlers.NewUserHandler(service) → UserHandler
    └── routes.Register(router, handlers)
```

**Key Insight**: Dependencies flow inward - outer layers depend on inner layers, not the reverse. This ensures business logic is independent of infrastructure.

## Design Patterns Used

### 1. Repository Pattern
- Interface-based data access abstraction
- Multiple implementations (GORM, in-memory)
- Decouples services from storage

### 2. Dependency Injection
- Constructor injection in `app.go`
- Explicit dependencies via function parameters
- Easy to test and mock

### 3. Layered Architecture
- Clear separation: Handler → Service → Repository
- Each layer has a single responsibility
- Dependencies point inward

### 4. Interface Segregation
- Small, focused interfaces (`UserRepository`)
- Easy to implement and mock

## Extensibility Examples

### Adding a New Entity

1. Add domain model → `/internal/domain/`
2. Create repository interface → `/internal/repositories/`
3. Implement repository → `/internal/repositories/`
4. Create service → `/internal/services/`
5. Create handler → `/internal/handlers/`
6. Register routes → `/internal/routes/`
7. Wire in `app.go`

### Switching Storage Backend

Simply swap repository implementation in `app.go`:
```go
// From
userRepo := repositories.NewUserGormRepository(db)

// To
userRepo := repositories.NewUserMemoryRepository()
```

No changes needed in services or handlers.

### Adding Middleware

Add to `routes.go` or create `/internal/middleware/`:
```go
router.Use(middleware.Logger(), middleware.Auth())
```

## Testing Strategy

- **Unit Tests**: Test services with mock repositories
- **Integration Tests**: Test repositories with test database
- **Handler Tests**: Test handlers with mock services
- **E2E Tests**: Test full stack with test server

The architecture supports testing at each layer independently.

## Why This Structure?

1. **Scalability**: Easy to add new features without affecting existing code
2. **Testability**: Each layer can be tested in isolation
3. **Maintainability**: Clear boundaries and responsibilities
4. **Flexibility**: Easy to swap implementations or add new ones
5. **Team Collaboration**: Clear ownership boundaries for different layers

This structure follows Go best practices and common patterns used in production Go applications.

