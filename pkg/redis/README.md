# Redis Package

This package provides Redis client utilities following the same pattern as `pkg/database`.

## Structure

```
pkg/redis/
├── redis.go      # Redis client connection and utilities
└── README.md     # This file
```

## Usage

### Initialize Redis Client

```go
import (
    "seat-catalog/internal/config"
    "seat-catalog/pkg/redis"
)

cfg, _ := config.Load()
redisClient, err := redis.NewClient(&cfg.Redis)
if err != nil {
    log.Fatal(err)
}
defer redis.CloseClient(redisClient)
```

### Basic Cache Operations

The package provides simple cache operations:

#### String Cache

```go
import (
    "context"
    "time"
    "seat-catalog/pkg/redis"
)

ctx := context.Background()

// Set cache with expiration
err := redis.SetCache(ctx, redisClient, "user:123", "John Doe", 1*time.Hour)

// Get cache
value, exists, err := redis.GetCache(ctx, redisClient, "user:123")
if exists {
    fmt.Println("Value:", value)
}

// Delete cache
err := redis.DeleteCache(ctx, redisClient, "user:123")

// Check if key exists
exists, err := redis.ExistsCache(ctx, redisClient, "user:123")
```

#### JSON Cache

```go
type AircraftModel struct {
    ID   int    `json:"id"`
    Code string `json:"code"`
    Name string `json:"name"`
}

aircraft := &AircraftModel{ID: 1, Code: "A320", Name: "Airbus A320"}

// Set JSON cache
err := redis.SetCacheJSON(ctx, redisClient, "aircraft:1", aircraft, 1*time.Hour)

// Get JSON cache
var cachedAircraft AircraftModel
exists, err := redis.GetCacheJSON(ctx, redisClient, "aircraft:1", &cachedAircraft)
if exists {
    fmt.Println("Cached aircraft:", cachedAircraft)
}

// With default expiration (1 hour)
err := redis.SetCacheJSONWithDefaultExpiration(ctx, redisClient, "aircraft:1", aircraft)
```

### Using Redis in Repository Layer

Redis can be used in several ways:

1. **Caching Layer**: Wrap existing repositories with cache
2. **Session Storage**: Store user sessions
3. **Rate Limiting**: Implement rate limiting
4. **Pub/Sub**: For event-driven architecture

### Example: Cached Repository

```go
// internal/repository/aircraft_model_repository_cache.go
package repository

import (
    "context"
    "fmt"
    "time"
    
    "seat-catalog/internal/domain/entity"
    "seat-catalog/internal/domain/repository"
    "seat-catalog/pkg/redis"
    
    redisclient "github.com/redis/go-redis/v9"
)

type cachedAircraftModelRepository struct {
    repo   repository.AircraftModelRepository
    redis  *redisclient.Client
    ctx    context.Context
}

func NewCachedAircraftModelRepository(
    repo repository.AircraftModelRepository,
    redisClient *redisclient.Client,
) repository.AircraftModelRepository {
    return &cachedAircraftModelRepository{
        repo:  repo,
        redis: redisClient,
        ctx:   context.Background(),
    }
}

func (r *cachedAircraftModelRepository) GetByID(id int) (*entity.AircraftModel, error) {
    // Try cache first
    key := fmt.Sprintf("aircraft:%d", id)
    
    var aircraft entity.AircraftModel
    exists, err := redis.GetCacheJSON(r.ctx, r.redis, key, &aircraft)
    if err != nil {
        // Redis error - fallback to database
        return r.repo.GetByID(id)
    }
    
    if exists {
        return &aircraft, nil // Cache hit
    }
    
    // Cache miss - get from database
    aircraft, err = r.repo.GetByID(id)
    if err != nil {
        return nil, err
    }
    
    // Store in cache with 1 hour expiration
    redis.SetCacheJSON(r.ctx, r.redis, key, &aircraft, 1*time.Hour)
    
    return &aircraft, nil
}

func (r *cachedAircraftModelRepository) Create(aircraft *entity.AircraftModel) error {
    err := r.repo.Create(aircraft)
    if err != nil {
        return err
    }
    
    // Invalidate cache after create
    key := fmt.Sprintf("aircraft:%d", aircraft.ID)
    redis.DeleteCache(r.ctx, r.redis, key)
    
    return nil
}

func (r *cachedAircraftModelRepository) Update(aircraft *entity.AircraftModel) error {
    err := r.repo.Update(aircraft)
    if err != nil {
        return err
    }
    
    // Update cache
    key := fmt.Sprintf("aircraft:%d", aircraft.ID)
    redis.SetCacheJSON(r.ctx, r.redis, key, aircraft, 1*time.Hour)
    
    return nil
}

func (r *cachedAircraftModelRepository) Delete(id int) error {
    err := r.repo.Delete(id)
    if err != nil {
        return err
    }
    
    // Invalidate cache
    key := fmt.Sprintf("aircraft:%d", id)
    redis.DeleteCache(r.ctx, r.redis, key)
    
    return nil
}

// Implement other repository methods...
```

## Configuration

Add Redis configuration to your environment files:

```env
REDIS_HOST=localhost
REDIS_PORT=6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_DIAL_TIMEOUT=5
REDIS_READ_TIMEOUT=3
REDIS_WRITE_TIMEOUT=3
REDIS_POOL_SIZE=10
REDIS_MIN_IDLE_CONNS=5
```

## Clean Architecture Placement

Redis belongs in the **Infrastructure Layer** (outermost layer):

- `pkg/redis/` - Infrastructure utilities (like `pkg/database/`)
- Used by repository implementations in `internal/repository/`
- Never directly used by use cases or domain entities
- Follows dependency inversion - repositories depend on Redis, not the other way around

## Dependencies

Add to `go.mod`:

```bash
go get github.com/redis/go-redis/v9
```

