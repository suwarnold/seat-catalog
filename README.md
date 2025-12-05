# Seat Catalog Service

A Go microservice for managing static seat metadata following Clean Architecture principles.

## Overview

The Seat Catalog Service stores and manages static seat metadata that does not change frequently, including:

- **Aircraft model metadata** (A320, B737, ATR72, etc.)
- **Seat groups/zones** (e.g., Exit Row, Front Zone, Premium Zone)
- **Seat attributes** (window, aisle, extra legroom, blocked, bassinet)
- **Seat classifications** for rule engine (e.g., "Zone 1 is paid", "Row 1–3 extra legroom")

## Architecture

This service follows **Uncle Bob's Clean Architecture** principles:

```
seat-catalog/
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── domain/          # Business entities and repository interfaces
│   │   ├── entity/      # Domain entities
│   │   └── repository/  # Repository interfaces
│   ├── usecase/         # Business logic (use cases)
│   ├── handler/         # HTTP handlers (interface adapters)
│   ├── repository/      # Repository implementations
│   ├── router/          # HTTP router configuration
│   └── config/          # Configuration management
├── pkg/
│   └── database/        # Database utilities
└── migrations/          # Database migrations
```

## Clean Architecture

This project implements **Clean Architecture** (also known as Hexagonal Architecture or Ports and Adapters), a software design philosophy introduced by Robert C. Martin (Uncle Bob). The architecture emphasizes separation of concerns and independence from frameworks, databases, and external agencies.

### Core Principles

Clean Architecture organizes code into concentric layers with the following key principles:

1. **Dependency Rule**: Dependencies point inward. Outer layers depend on inner layers, but inner layers never depend on outer layers.
2. **Independence**: Business logic is independent of frameworks, databases, and external interfaces.
3. **Testability**: Business logic can be tested without external dependencies.
4. **Flexibility**: Easy to swap out frameworks, databases, or UI without changing business logic.

### Architecture Layers

The project is structured into four main layers:

#### 1. Domain Layer (Entities) - Innermost Layer
**Location**: `internal/domain/entity/`

- Contains pure business entities with no dependencies on external frameworks
- Represents core business objects: `AircraftModel`, `SeatGroup`, `SeatAttribute`, `SeatClassification`
- These entities are framework-agnostic and contain only business logic

**Example**:
```go
type AircraftModel struct {
    ID          int       `json:"id" db:"id"`
    Code        string    `json:"code" db:"code"`
    Name        string    `json:"name" db:"name"`
    // ... business fields
}
```

#### 2. Domain Interfaces (Repository Contracts)
**Location**: `internal/domain/repository/`

- Defines interfaces (contracts) for data access operations
- Business logic depends on these abstractions, not concrete implementations
- Enables dependency inversion - business logic controls the interface

**Example**:
```go
type AircraftModelRepository interface {
    Create(aircraft *entity.AircraftModel) error
    GetByID(id int) (*entity.AircraftModel, error)
    // ... other methods
}
```

#### 3. Use Cases (Application Business Logic)
**Location**: `internal/usecase/`

- Contains application-specific business rules
- Orchestrates the flow of data to and from entities
- Implements use cases that represent what the application does
- Depends only on domain entities and repository interfaces
- Validates business rules and coordinates domain objects

**Example**:
```go
func (u *aircraftModelUsecase) CreateAircraftModel(aircraft *entity.AircraftModel) error {
    // Business validation
    if aircraft.Code == "" {
        return fmt.Errorf("aircraft code is required")
    }
    // Check uniqueness
    existing, _ := u.aircraftRepo.GetByCode(aircraft.Code)
    if existing != nil {
        return fmt.Errorf("aircraft model with code %s already exists", aircraft.Code)
    }
    // Delegate to repository
    return u.aircraftRepo.Create(aircraft)
}
```

#### 4. Interface Adapters (Frameworks & Drivers) - Outermost Layer
**Location**: `internal/handler/`, `internal/repository/`, `internal/router/`

- Adapts data from external sources (HTTP, database) to the format needed by use cases
- **Handlers**: Convert HTTP requests/responses to use case inputs/outputs
- **Repository Implementations**: Implement domain repository interfaces using SQL Server
- **Router**: Configures HTTP routes and wires handlers

**Example Handler**:
```go
func (h *AircraftModelHandler) CreateAircraftModel(w http.ResponseWriter, r *http.Request) {
    var aircraft entity.AircraftModel
    json.NewDecoder(r.Body).Decode(&aircraft)
    h.usecase.CreateAircraftModel(&aircraft) // Delegates to use case
}
```

### Dependency Flow

```
┌─────────────────────────────────────┐
│   HTTP Request (Gorilla Mux)       │  ← External
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│   Handler (Interface Adapter)      │
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│   Use Case (Business Logic)        │
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│   Repository Interface (Domain)     │
└──────────────┬──────────────────────┘
               │
┌──────────────▼──────────────────────┐
│   Repository Implementation (SQL)  │  ← External
└─────────────────────────────────────┘
```

### Benefits of This Architecture

1. **Testability**: 
   - Use cases can be tested with mock repositories
   - No need for actual database or HTTP server during unit tests

2. **Maintainability**:
   - Business logic is isolated and easy to understand
   - Changes to database or HTTP framework don't affect business logic

3. **Flexibility**:
   - Easy to swap SQL Server for PostgreSQL, MongoDB, or any other database
   - Can change from HTTP REST API to gRPC without touching use cases
   - Can add new interfaces (CLI, GraphQL) without changing core logic

4. **Independence**:
   - Business rules are independent of frameworks
   - Can run business logic without web server or database

### Project Structure Mapping

| Clean Architecture Layer | Project Location | Responsibility |
|-------------------------|------------------|----------------|
| **Entities** | `internal/domain/entity/` | Core business objects |
| **Use Cases** | `internal/usecase/` | Application business rules |
| **Interface Adapters** | `internal/handler/` | HTTP request/response handling |
| **Frameworks & Drivers** | `internal/repository/`, `pkg/database/` | SQL Server, HTTP server |

### Example: Adding a New Feature

To add a new feature following Clean Architecture:

1. **Define Entity** (`internal/domain/entity/`): Create the domain model
2. **Define Repository Interface** (`internal/domain/repository/`): Define data access contract
3. **Implement Use Case** (`internal/usecase/`): Add business logic
4. **Implement Repository** (`internal/repository/`): Concrete database implementation
5. **Create Handler** (`internal/handler/`): HTTP endpoint
6. **Wire Routes** (`internal/router/`): Register endpoint

This ensures business logic remains independent and testable throughout the process.

## Features

- ✅ Clean Architecture implementation
- ✅ Environment-based configuration (local, development, production)
- ✅ SQL Server integration using `jmoiron/sqlx`
- ✅ RESTful API with Gorilla Mux router
- ✅ Full CRUD operations for all entities
- ✅ Input validation and error handling
- ✅ Health check endpoint

## Prerequisites

- Go 1.21 or higher
- SQL Server (2012 or higher)
- Environment variables configured (see Configuration section)

## Installation

1. Clone the repository:
```bash
git clone <repository-url>
cd seat-catalog
```

2. Install dependencies:
```bash
go mod download
```

3. Set up the database:
   - Run the migration scripts in order (see `migrations/README.md` for details):
     - `migrations/000_create_database.sql` - Creates the database
     - `migrations/001_initial_schema.sql` - Creates tables and indexes
     - `migrations/002_seed_data.sql` - (Optional) Inserts sample data for testing

4. Configure environment variables (see Configuration section)

5. Run the application:
```bash
go run cmd/server/main.go
```

## Configuration

The service supports three environments: `local`, `development`, and `production`.

### Environment Configuration

The service loads environment-specific configuration files from the `environment/` directory:

- **Local**: `environment/env.local` (falls back to `.env` if not found)
- **Development**: `environment/env.development`
- **Production**: `environment/env.production`

#### Setting the Environment

Set the `ENV` environment variable before running the service:

```bash
# For local development
export ENV=local
go run cmd/server/main.go

# For development
export ENV=development
go run cmd/server/main.go

# For production
export ENV=production
go run cmd/server/main.go
```

#### Environment Files

The service looks for environment files in this order:

1. `environment/env.{ENV}` (e.g., `environment/env.development`)
2. `.env` (only for `local` environment as fallback)

Example environment file structure:

```env
ENV=development
SERVER_PORT=8080
SERVER_HOST=localhost
DB_HOST=localhost
DB_PORT=1433
DB_USER=sa
DB_PASSWORD=YourPassword123
DB_NAME=seat_catalog
DB_MAX_OPEN_CONNS=25
DB_MAX_IDLE_CONNS=5
DB_CONN_MAX_LIFETIME=300
```

**Note**: Environment variables set in the shell take precedence over values in the environment files.

## API Endpoints

### Aircraft Models

- `POST /api/v1/aircraft-models` - Create aircraft model
- `GET /api/v1/aircraft-models` - Get all aircraft models
- `GET /api/v1/aircraft-models/{id}` - Get aircraft model by ID
- `GET /api/v1/aircraft-models/code/{code}` - Get aircraft model by code
- `PUT /api/v1/aircraft-models/{id}` - Update aircraft model
- `DELETE /api/v1/aircraft-models/{id}` - Delete aircraft model

### Seat Groups

- `POST /api/v1/seat-groups` - Create seat group
- `GET /api/v1/seat-groups` - Get all seat groups
- `GET /api/v1/seat-groups/{id}` - Get seat group by ID
- `GET /api/v1/aircraft-models/{aircraft_id}/seat-groups` - Get seat groups by aircraft
- `PUT /api/v1/seat-groups/{id}` - Update seat group
- `DELETE /api/v1/seat-groups/{id}` - Delete seat group

### Seat Attributes

- `POST /api/v1/seat-attributes` - Create seat attribute
- `GET /api/v1/seat-attributes` - Get all seat attributes
- `GET /api/v1/seat-attributes/{id}` - Get seat attribute by ID
- `GET /api/v1/aircraft-models/{aircraft_id}/seat-attributes` - Get seat attributes by aircraft
- `GET /api/v1/aircraft-models/{aircraft_id}/seats/{row}/{number}` - Get seat attribute by seat position
- `PUT /api/v1/seat-attributes/{id}` - Update seat attribute
- `DELETE /api/v1/seat-attributes/{id}` - Delete seat attribute

### Seat Classifications

- `POST /api/v1/seat-classifications` - Create seat classification
- `GET /api/v1/seat-classifications` - Get all seat classifications
- `GET /api/v1/seat-classifications/{id}` - Get seat classification by ID
- `GET /api/v1/aircraft-models/{aircraft_id}/seat-classifications` - Get seat classifications by aircraft
- `GET /api/v1/aircraft-models/{aircraft_id}/seat-classifications/active` - Get active seat classifications by aircraft
- `PUT /api/v1/seat-classifications/{id}` - Update seat classification
- `DELETE /api/v1/seat-classifications/{id}` - Delete seat classification

### Health Check

- `GET /health` - Health check endpoint

## Example Requests

### Create Aircraft Model

```bash
curl -X POST http://localhost:8080/api/v1/aircraft-models \
  -H "Content-Type: application/json" \
  -d '{
    "code": "A320",
    "name": "Airbus A320",
    "manufacturer": "Airbus",
    "description": "Narrow-body aircraft"
  }'
```

### Create Seat Group

```bash
curl -X POST http://localhost:8080/api/v1/seat-groups \
  -H "Content-Type: application/json" \
  -d '{
    "aircraft_id": 1,
    "name": "Exit Row",
    "code": "EXIT",
    "description": "Emergency exit row seats"
  }'
```

### Create Seat Attribute

```bash
curl -X POST http://localhost:8080/api/v1/seat-attributes \
  -H "Content-Type: application/json" \
  -d '{
    "aircraft_id": 1,
    "seat_row": "1",
    "seat_number": "A",
    "is_window": true,
    "is_aisle": false,
    "extra_legroom": true,
    "is_blocked": false,
    "has_bassinet": false
  }'
```

### Create Seat Classification

```bash
curl -X POST http://localhost:8080/api/v1/seat-classifications \
  -H "Content-Type: application/json" \
  -d '{
    "aircraft_id": 1,
    "seat_group_id": 1,
    "rule_type": "paid",
    "rule_value": "Zone 1",
    "description": "Zone 1 is paid seating",
    "is_active": true
  }'
```

## Response Format

All API responses follow this format:

**Success:**
```json
{
  "success": true,
  "data": { ... }
}
```

**Error:**
```json
{
  "success": false,
  "error": "Error message"
}
```

## Database Schema

The database setup consists of multiple migration scripts:

- `migrations/000_create_database.sql` - Creates the database
- `migrations/001_initial_schema.sql` - Creates all tables, indexes, and constraints
- `migrations/002_seed_data.sql` - Sample data for testing
- `migrations/003_drop_database.sql` - Utility script to drop the database

See `migrations/README.md` for detailed instructions on running the migrations.

## Development

### Running Tests

```bash
go test ./...
```

### Building

```bash
go build -o bin/seat-catalog cmd/server/main.go
```

## License

[Your License Here]

