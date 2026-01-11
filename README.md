# Go Basic Server

A production-ready Go web server template demonstrating clean architecture patterns with Gin and GORM. This project serves as a reference implementation showcasing layered architecture, dependency injection, and separation of concerns.

![Go Version](https://img.shields.io/badge/Go-1.21+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green.svg)

## Tech Stack

- **Framework**: [Gin](https://gin-gonic.com/) - HTTP web framework
- **ORM**: [GORM](https://gorm.io/) - Object-Relational Mapping
- **Database**: PostgreSQL (via GORM)
- **Architecture**: Layered Architecture (Handler → Service → Repository)

## Features

- ✅ Clean architecture with clear separation of concerns
- ✅ Dependency injection pattern
- ✅ Repository pattern for data access abstraction
- ✅ Interface-based design for testability
- ✅ Environment-based configuration
- ✅ Auto-migration setup
- ✅ RESTful API structure

## Quick Start

### Prerequisites

- Go 1.21+
- PostgreSQL (or use Docker)
- Make (optional)

### Setup

1. Clone the repository
```bash
git clone <your-repo-url>
cd go_basic
```

2. Install dependencies
```bash
go mod download
```

3. Configure environment variables
```bash
cp .env.example .env
# Edit .env with your database credentials
```

4. Run the server
```bash
go run cmd/server/main.go
```

The server will start on `http://localhost:8080` (or the port specified in `APP_PORT`).

## API Endpoints

- `GET /health` - Health check endpoint
- `POST /users` - Create a new user
- `GET /users` - Get all users

### Example Request

```bash
# Create user
curl -X POST http://localhost:8080/users \
  -H "Content-Type: application/json" \
  -d '{"name":"John Doe","email":"john@example.com"}'

# Get users
curl http://localhost:8080/users
```

## Project Structure

See [ARCHITECTURE.md](./ARCHITECTURE.md) for detailed explanation of the folder structure and design decisions.

```
go_basic/
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── app/             # Application initialization & DI
│   ├── config/          # Configuration management
│   ├── domain/          # Domain models
│   ├── handlers/        # HTTP handlers (presentation layer)
│   ├── services/        # Business logic layer
│   ├── repositories/    # Data access layer
│   └── routes/          # Route definitions
└── go.mod
```

## Design Principles

- **Dependency Inversion**: High-level modules depend on abstractions (interfaces)
- **Single Responsibility**: Each layer has a single, well-defined purpose
- **Open/Closed**: Easy to extend with new features without modifying existing code
- **Interface Segregation**: Small, focused interfaces (e.g., `UserRepository`)

## Contributing

This is a reference template. Feel free to fork and adapt it to your needs.

## License

MIT

