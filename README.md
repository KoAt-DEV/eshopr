# EShopR - E-Commerce Backend API

A modern, scalable REST API for an e-commerce platform built with Go, featuring clean architecture principles, comprehensive middleware, and containerized deployment.

## Overview

EShopR is a backend API service for e-commerce operations. The project provides a foundation with:

- **Clean Architecture**: Organized structure with clear separation of concerns (domain, service, repository, handler layers)
- **Middleware Stack**: Request ID tracking, recovery handling, and comprehensive logging
- **Authentication Ready**: JWT utilities integrated for secure authentication
- **Database Integration**: PostgreSQL support with repository pattern implementation
- **Containerized**: Docker & Docker Compose for consistent development and production deployment
- **Type-Safe**: Built with Go and Gin framework for high performance and reliability

## Tech Stack

- **Framework**: [Gin Web Framework](https://github.com/gin-gonic/gin)
- **Language**: Go 1.25.0+
- **Database**: PostgreSQL
- **Authentication**: JWT (golang-jwt/jwt)
- **Configuration**: Environment variables with caarlos0/env
- **Docker**: Multi-stage builds with Alpine for minimal image size

## Prerequisites

- Go 1.25.0 or higher
- Docker & Docker Compose (for containerized deployment)
- Make (for running build commands)
- PostgreSQL (for local development or use Docker Compose)
- golangci-lint (optional, for code linting)
- goose (for database migrations)

## Installation

### 1. Clone the Repository

```bash
git clone https://github.com/KoAt-DEV/eshopr.git
cd eshopr
```

### 2. Download Dependencies

```bash
go mod download
```

## Configuration

The application uses environment-based configuration. Create or update a `.env` file in the project root:

```env
# App Configuration
APP_PORT=8080
APP_ENV=development  # development or production

# JWT
JWT_ACCESS_SECRET=supersecretaccesstokensecret
JWT_ACCESS_EXPIRE=1h
JWT_REFRESH_SECRET=supersecretrefreshtokensecret
JWT_REFRESH_EXPIRE=720h

# PostgreSQL
POSTGRES_USER=postgresuser
POSTGRES_PASSWORD=password
POSTGRES_DBNAME=eshopr
POSTGRES_HOST=host
POSTGRES_PORT=port
POSTGRES_SSLMODE=disable
POSTGRES_URL=postgres://postgresuser:password@host:port/eshopr?sslmode=disable
```

An `.env.example` file is provided as a template.

## Running the Application

### Local Development (Direct)

```bash
# Build the application
make build

# Run the application
make run

# Lint code
make lint

# Run tests
make test

# Database migrations
make migrate-up    # Run pending migrations
make migrate-down  # Rollback migrations
make migrate-status # Check migration status
```

The API will be available at `http://localhost:8080`

### Using Docker Compose

```bash
# Start services (API)
make docker-up
# or: make d-up

# Stop all services
make docker-down
# or: make d-down

# Restart services
make docker-restart
# or: make d-restart

# View logs
make docker-logs
# or: make d-logs
```

When using Docker Compose, the API is available at `http://localhost:3000`

## API Endpoints

### Health Check

- **GET** `/` - Basic health check
  ```json
  {
    "message": "EShopR API is up and running!"
  }
  ```

- **GET** `/health` - Detailed health check
  ```json
  {
    "message": "API is healthy!"
  }
  ```

### User Management

- **POST** `/api/v1/users/register` - Register a new user
  ```json
  {
    "email": "user@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "password": "securepassword"
  }
  ```

## Project Structure

```
eshopr/
├── cmd/
│   └── app/
│       └── main.go           # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go         # Configuration management
│   ├── database/
│   │   └── postgres.go       # PostgreSQL connection
│   ├── middleware/
│   │   └── logger.go            # HTTP middleware (logging, recovery, request ID)
│   ├── pkg/
│   │   └── logger/           # Logging utilities
│   └── user/                 # User domain module
│       ├── domain/           # Domain entities and errors
│       ├── dto/              # Data Transfer Objects
│       ├── handler/          # HTTP handlers
│       ├── repository/       # Data access layer (PostgreSQL)
│       └── service/          # Business logic
├── migrations/               # Database migrations
├── docker-compose.yml        # Docker Compose configuration
├── Dockerfile                # Multi-stage Docker build
├── Makefile                  # Build commands
├── go.mod                    # Go module definition
└── README.md                 # This file
```

## Features

- ✅ **User Registration** - Sign up with email and password
- ✅ **JWT Authentication** - Token-based authentication with access and refresh tokens
- ✅ **Password Hashing** - Bcrypt password hashing for security
- ✅ **Database Integration** - PostgreSQL with migration support
- ✅ **Structured Logging** - Comprehensive logging with slog
- ✅ **Middleware** - Request ID tracking, recovery, and logging middleware
- ✅ **Clean Architecture** - Domain, service, repository, and handler layers
- ✅ **Docker Support** - Multi-stage builds with Alpine for minimal image size

## Development

### Code Quality

Run linting to ensure code quality:

```bash
make lint
```

### Testing

Run the test suite:

```bash
make test
```

### Docker Build Details

The Dockerfile uses a multi-stage build:
1. **Builder stage**: Compiles the Go application with minimal dependencies
2. **Final stage**: Alpine-based runtime image with CA certificates and curl

## Dependencies

Key project dependencies:
- **gin-gonic/gin** - HTTP web framework
- **caarlos0/env** - Environment variable parsing
- **golang-jwt/jwt** - JWT authentication
- **google/uuid** - UUID generation
- **joho/godotenv** - .env file loading
- **golang.org/x/crypto** - Cryptographic functions
- **pressly/goose** - Database migration tool

See `go.mod` for the complete dependency list.

## Middleware Stack

- **Request ID Middleware**: Assigns unique ID to each request for tracking
- **Logger Middleware**: Logs all HTTP requests and responses with structured data
- **Recovery Middleware**: Catches panics and gracefully returns error responses


## Deployment

The application is containerized and ready for deployment:

```bash
# Build Docker image
docker build -t eshopr:latest .

# Run container
docker run -p 8080:8080 --env-file .env eshopr:latest
```

For production deployments, consider using Kubernetes or your preferred orchestration platform.

## License

This project is licensed under the MIT License.

## Support

For issues, questions, or suggestions, please open an issue on the repository.

---

**Built with ❤️ using Go**
