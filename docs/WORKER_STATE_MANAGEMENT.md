# Worker State Management

## Overview

The Worker State Management module provides real-time tracking and querying of worker states using Redis cache with PostgreSQL as the source of truth. This module is essential for efficient task scheduling and worker availability monitoring.

## Architecture

### Components

1. **WorkerStateManager** (`internal/service/worker_state_manager.go`)
   - Core service for managing worker states
   - Uses Redis for fast state lookups
   - Falls back to PostgreSQL when cache misses occur
   - Automatically syncs state changes to both cache and database

2. **WorkerStateHandler** (`internal/handler/worker_state_handler.go`)
   - HTTP API endpoints for worker state operations
   - Provides RESTful interface for state queries and updates

3. **Redis Integration** (`internal/infrastructure/redis/redis.go`)
   - Extended with set operations (SAdd, SRem, SMembers)
   - Supports key expiration for automatic cache cleanup

## Features

### State Management

- **Get State**: Retrieve current state of a worker (from cache or database)
- **Set State**: Update worker status (idle, busy, offline)
- **Set State with Task**: Update worker status and associate with a task
- **Refresh State**: Force refresh worker state from database to cache
- **Remove State**: Remove worker state from cache

### Worker Queries

- **Get Available Workers**: Find all idle workers, optionally filtered by capabilities
- **Get Workers by Status**: Find all workers with a specific status
- **Capability Matching**: Filter workers based on required capability tags

## API Endpoints

### GET /api/workers/:workerId/state
Get the current state of a specific worker.

**Response:**
```json
{
  "worker_id": "worker-123",
  "status": "idle",
  "capabilities": {
    "tags": ["python", "data-processing"],
    "description": "Data processing worker",
    "custom_attributes": {}
  },
  "current_task_id": "",
  "last_heartbeat": "2025-10-28T10:30:00Z",
  "updated_at": "2025-10-28T10:30:00Z"
}
```

### GET /api/workers/available
Get all available (idle) workers, optionally filtered by capability tags.

**Query Parameters:**
- `tags` (optional, array): Filter by capability tags

**Example:**
```
GET /api/workers/available?tags=python&tags=ml
```

**Response:**
```json
{
  "worker_ids": ["worker-123", "worker-456"],
  "count": 2,
  "filters": {
    "tags": ["python", "ml"]
  }
}
```

### GET /api/workers/status/:status
Get all workers with a specific status.

**Parameters:**
- `status`: One of `idle`, `busy`, or `offline`

**Response:**
```json
{
  "worker_ids": ["worker-123", "worker-456"],
  "count": 2,
  "status": "idle"
}
```

### PUT /api/workers/:workerId/state
Update the state of a worker.

**Request Body:**
```json
{
  "status": "busy",
  "task_id": "task-789"
}
```

**Response:**
```json
{
  "message": "Worker state updated successfully",
  "worker_id": "worker-123",
  "status": "busy",
  "task_id": "task-789"
}
```

### POST /api/workers/:workerId/state/refresh
Force refresh worker state from database to cache.

**Response:**
```json
{
  "message": "Worker state refreshed successfully",
  "worker_id": "worker-123"
}
```

## Redis Data Structure

### Worker State Cache
- **Key Pattern**: `worker:state:{worker_id}`
- **Type**: String (JSON)
- **TTL**: 24 hours
- **Content**: Complete worker state including capabilities

### Worker Status Lists
- **Key Pattern**: `worker:list:{status}`
- **Type**: Set
- **TTL**: 24 hours
- **Content**: Set of worker IDs with the given status

## Usage Examples

### Initialize Worker State Manager

```go
import (
    "github.com/decentralized-agent-scheduler/orchestrator/internal/service"
    "github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/redis"
)

// Create worker state manager
stateManager := service.NewWorkerStateManager(
    redisClient,
    workerRepo,
    logger,
)
```

### Update Worker State

```go
// Set worker to busy with task assignment
err := stateManager.SetStateWithTask(
    ctx,
    "worker-123",
    domain.WorkerStatusBusy,
    "task-789",
)

// Set worker to idle
err := stateManager.SetState(
    ctx,
    "worker-123",
    domain.WorkerStatusIdle,
)
```

### Query Available Workers

```go
// Get all idle workers
workerIDs, err := stateManager.GetAvailableWorkers(ctx, nil)

// Get idle workers with specific capabilities
capabilities := &service.WorkerCapabilities{
    Tags: []string{"python", "ml"},
}
workerIDs, err := stateManager.GetAvailableWorkers(ctx, capabilities)
```

### Get Worker State

```go
state, err := stateManager.GetState(ctx, "worker-123")
if err != nil {
    // Handle error
}

fmt.Printf("Worker %s is %s\n", state.WorkerID, state.Status)
```

## Integration with Other Modules

### Worker Connection Manager
When a worker connects or disconnects, the connection manager updates the worker status in the database. The state manager automatically syncs these changes to the cache.

### Task Scheduler
The task scheduler uses the state manager to:
1. Find available workers for task assignment
2. Update worker status when tasks are assigned
3. Update worker status when tasks complete

### Worker Registry
When workers register or update capabilities, the state manager can refresh the cached state to reflect the changes.

## Performance Considerations

### Caching Strategy
- **Cache-Aside Pattern**: Read from cache first, fall back to database on miss
- **Write-Through Pattern**: Update both cache and database on state changes
- **TTL**: 24-hour expiration prevents stale data accumulation

### Optimization
- Status-based lists enable fast queries for workers by status
- Capability matching is performed in-memory after fetching worker IDs
- Batch operations minimize Redis round trips

## Error Handling

The state manager handles various error scenarios:
- **Cache Miss**: Automatically fetches from database
- **Database Error**: Returns error to caller
- **Cache Update Failure**: Logs warning but doesn't fail the operation
- **Invalid Status**: Validated at API layer

## Testing

Run tests with:
```bash
go test ./internal/service/... -v -run TestWorkerStateManager
```

The test suite covers:
- Capability matching logic
- State transitions
- Cache operations
- Error scenarios

## Requirements Satisfied

This implementation satisfies the following requirements from the specification:

- **3.1**: Maintains current state of each worker (idle, busy, offline)
- **3.2**: Updates worker status when task execution begins
- **3.3**: Updates worker status when task completes
- **3.4**: Updates worker status when worker goes offline
- **3.5**: Provides interface to query worker status

## Future Enhancements

Potential improvements for future iterations:
- Worker state history tracking
- State transition analytics
- Predictive worker availability
- Advanced capability matching with scoring
- State change event notifications
