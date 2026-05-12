# EShopR - E-Commerce API

A modern, scalable REST API for an e-commerce platform built with Go, featuring clean architecture principles and containerized deployment.

## Overview

EShopR is a backend API service designed for e-commerce operations. It provides a robust foundation for managing users, products, orders, and other core e-commerce functionalities with:

- **Clean Architecture**: Organized structure with clear separation of concerns (domain, service, repository, handler layers)
- **Production-Ready**: Comprehensive logging, error handling, and request tracing
- **Containerized**: Docker support for consistent development and deployment
- **Type-Safe**: Built with Go for high performance and reliability

## Prerequisites

- Go 1.25.0 or higher
- Docker & Docker Compose (optional, for containerized deployment)
- Make (for running build commands)
- golangci-lint (optional, for code linting)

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

The application uses environment-based configuration. Create a `.env` file in the project root:

```bash
# App Configuration
APP_ENVIRONMENT=development
APP_PORT=8080

# Database Configuration
DB_HOST=localhost
DB_PORT=5432
DB_USER=your_db_user
DB_PASSWORD=your_db_password
DB_NAME=eshopr
```

Or copy from the example:

```bash
cp .env.example .env
```

## Running the Application

### Local Development

```bash
# Build the application
make build

# Run the application
make run

# Run with go run directly
go run ./cmd/app
```

The API will be available at `http://localhost:8080`

### Using Docker Compose

```bash
# Start the application and dependencies
make docker-up
# Shorthand: make d-up

# Stop the application
make docker-down
# Shorthand: make d-down

# Restart the application
make docker-restart
# Shorthand: make d-restart

# View logs
make docker-logs
# Shorthand: make d-logs
```

## API Endpoints

### Health Check

```bash
GET /health
```

Returns the API health status.

### Root Endpoint

```bash
GET /
```

Returns a welcome message confirming the API is running.

## Project Structure

```
eshopr/
├── cmd/
│   └── app/
│       └── main.go              # Application entry point
├── internal/
│   ├── config/
│   │   └── config.go            # Configuration management
│   ├── middleware/
│   │   └── logger.go            # HTTP middleware (logging, recovery, request ID)
│   ├── pkg/
│   │   └── logger/
│   │       └── logger.go        # Logger utility
│   └── user/
│       ├── domain/
│       │   ├── entity.go        # User domain models
│       │   └── errors.go        # Domain-specific errors
│       ├── dto/                 # Data Transfer Objects
│       ├── handler/             # HTTP request handlers
│       ├── repository/          # Database access layer
│       └── service/             # Business logic layer
├── migrations/                  # Database migrations
├── docker-compose.yml           # Docker Compose configuration
├── Dockerfile                   # Docker image definition
├── Makefile                     # Build and run commands
├── go.mod                       # Go module dependencies
└── README.md                    # This file
```

## Key Features

### Middleware Stack

- **Request ID Middleware**: Unique request tracking
- **Logger Middleware**: HTTP request/response logging
- **Recovery Middleware**: Graceful error handling and panic recovery

### Logging

Structured logging with environment-aware configuration (development/production modes)

### Architecture Layers

- **Domain**: Core business entities and domain logic
- **Service**: Business logic implementation
- **Repository**: Data access and persistence
- **Handler**: HTTP request/response handling
- **Middleware**: Cross-cutting concerns

## Development Commands

All commands are defined in the `Makefile`:

| Command | Description |
|---------|-------------|
| `make build` | Build the application |
| `make run` | Run the application |
| `make lint` | Run code linting |
| `make test` | Run tests |
| `make docker-up` | Start Docker containers |
| `make docker-down` | Stop Docker containers |
| `make docker-restart` | Restart Docker containers |
| `make docker-logs` | View Docker logs |

## Dependencies

- **gin-gonic/gin**: HTTP web framework
- **caarlos0/env**: Environment variable parsing
- **google/uuid**: UUID generation
- **joho/godotenv**: .env file loading

## Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `APP_ENVIRONMENT` | Application environment (development/production) | development |
| `APP_PORT` | API server port | 8080 |

## Database Migrations

Database migrations are located in the `migrations/` directory. Run migrations before starting the application:

```bash
# Migration commands will be added as database integration is implemented
```

## Contributing

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/amazing-feature`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing-feature`)
5. Open a Pull Request

## Code Quality

Run linting before committing:

```bash
make lint
```

Run tests to ensure code quality:

```bash
make test
```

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
