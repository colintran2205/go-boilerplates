# Go boilerplates

A production-ready monorepo template for building scalable web applications with Go backend and React + Typescript frontend. Built with modern best practices, clean architecture, and comprehensive tooling.

## Features

- Monorepo Structure: Organized with Turborepo for efficient builds and development
- Go Backend: REST API with Echo framework
- Authentication: Integrated Clerk SDK for secure user management
- Database: PostgreSQL with migrations and connection pooling
- Background Jobs: Redis-based async job processing with Asynq
- Observability: New Relic APM integration and structured logging
- Email Service: Transactional emails with Resend and HTML templates
- Testing: Comprehensive test infrastructure with Testcontainers
- API Documentation: OpenAPI/Swagger specification
- Security: Rate limiting, CORS, secure headers, and JWT validation

## Quick Start

### Prerequisites

- Go: >= 1.24
- Node: >= 22
- Bun: >= 1.2
- Postgres: 16+
- Redis: 8+

### Installation

1. Clone the repo

```bash
git clone https://github.com/sriniously/go-boilerplate.git
cd go-boilerplate
```

2. Install dependencies

```bash
bun install
cd apps/backend
go mod download
```

## Development

### Available Commands

```bash
# Backend commands (from backend/ directory)
task help              # Show all available tasks
task run               # Run the application
task migrations:new    # Create a new migration
task migrations:up     # Apply migrations
task test              # Run tests
task tidy              # Format code and manage dependencies

# Frontend commands (from root directory)
bun dev                # Start development servers
bun build              # Build all packages
bun lint               # Lint all packages
```

### Environment Variables

The backend uses environment variables prefixed with BOILERPLATE_. Key variables include:

- BOILERPLATE_DATABASE_* - PostgreSQL connection settings
- BOILERPLATE_SERVER_* - Server configuration
- BOILERPLATE_AUTH_* - Authentication settings
- BOILERPLATE_REDIS_* - Redis connection
- BOILERPLATE_EMAIL_* - Email service configuration
- BOILERPLATE_OBSERVABILITY_* - Monitoring settings

## Architecture

This boilerplate follows clean architecture principles:

- Handlers: HTTP request/response handling
- Services: Business logic implementation
- Repositories: Data access layer
- Models: Domain entities
- Infrastructure: External services (database, cache, email)
