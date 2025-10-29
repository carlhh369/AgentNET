# Repository Layer

This package implements the data persistence layer for the Orchestrator using the Repository pattern.

## Overview

The repository layer provides a clean abstraction over database operations, implementing the interfaces defined in the `domain` package. All repositories use GORM as the ORM and support PostgreSQL-specific features like JSONB and array types.

## Data Models

### User
Represents a user in the system who can submit tasks.

**Fields:**
- `ID`: Unique identifier
- `AccountID`: Account identifier for the user
- `CreatedAt`, `UpdatedAt`: Timestamps

### Worker
Represents an agent executor in the decentralized network.

**Fields:**
- `ID`: Unique identifier
- `AccountID`: Account identifier for the worker
- `Status`: Current status (idle, busy, offline)
- `LastHeartbeat`: Last heartbeat timestamp
- `RegisteredAt`: Registration timestamp
- `Capabilities`: Associated worker capabilities

**Status Values:**
- `idle`: Worker is available for tasks
- `busy`: Worker is currently executing a task
- `offline`: Worker is disconnected

### WorkerCapability
Represents a specific capability of a worker.

**Fields:**
- `WorkerID`: Reference to the worker
- `Tag`: Capability tag (e.g., "python", "data-processing")
- `Description`: Human-readable description
- `CustomAttributes`: Additional attributes stored as JSONB

### Task
Represents a task submitted by a user.

**Fields:**
- `ID`: Unique identifier
- `UserID`: Reference to the user who submitted the task
- `TemplateID`: Reference to the task template
- `Status`: Current status
- `Parameters`: Task parameters stored as JSONB
- `AssignedWorkers`: Array of worker IDs assigned to this task
- `Result`: Task result stored as JSONB
- `ErrorHandling`: Error handling strategy
- `RetryCount`: Number of retry attempts
- `Priority`: Task priority (higher = more important)
- `Timeout`: Timeout in seconds
- `CompletedAt`: Completion timestamp

**Status Values:**
- `pending`: Task is waiting to be scheduled
- `scheduled`: Task has been assigned to workers
- `running`: Task is being executed
- `completed`: Task completed successfully
- `failed`: Task failed
- `timeout`: Task exceeded timeout
- `cancelled`: Task was cancelled

**Error Handling Strategies:**
- `retry`: Retry up to 3 times on failure
- `fail_fast`: Fail immediately without retry
- `reassign`: Reassign to a different worker on failure

### Subtask
Represents a subtask within a workflow.

**Fields:**
- `ID`: Unique identifier
- `ParentTaskID`: Reference to the parent task
- `TemplateID`: Reference to the subtask template
- `Status`: Current status
- `Dependencies`: Array of subtask IDs that must complete first
- `Parameters`: Subtask parameters stored as JSONB
- `Result`: Subtask result stored as JSONB

### WorkRecord
Represents a record of work performed by a worker.

**Fields:**
- `ID`: Unique identifier
- `WorkerID`: Reference to the worker
- `TaskID`: Reference to the task
- `StartTime`: When the work started
- `EndTime`: When the work ended
- `Status`: Final status of the work
- `ExecutionTime`: Duration in seconds

## Repositories

### TaskRepository

Manages task persistence and queries.

**Methods:**
- `Create(ctx, task)`: Create a new task
- `UpdateStatus(ctx, taskID, status)`: Update task status
- `SaveResult(ctx, taskID, result)`: Save task result
- `FindByID(ctx, taskID)`: Find task by ID (includes subtasks)
- `FindByUserID(ctx, userID, limit, offset)`: Find tasks by user with pagination
- `UpdateAssignedWorkers(ctx, taskID, workerIDs)`: Update assigned workers
- `IncrementRetryCount(ctx, taskID)`: Increment retry counter
- `SetCompletedAt(ctx, taskID, time)`: Set completion timestamp

### WorkRecordRepository

Manages work record persistence and statistics.

**Methods:**
- `Create(ctx, record)`: Create a new work record
- `FindByWorkerID(ctx, workerID, limit, offset)`: Find records by worker with pagination
- `FindByTaskID(ctx, taskID)`: Find all records for a task
- `UpdateEndTime(ctx, recordID, endTime, executionTime)`: Update completion info
- `UpdateStatus(ctx, recordID, status)`: Update record status
- `GetWorkerStats(ctx, workerID, startTime, endTime)`: Get worker statistics

**WorkerStats Structure:**
- `TotalTasks`: Total number of tasks
- `SuccessfulTasks`: Number of completed tasks
- `FailedTasks`: Number of failed/timeout tasks
- `TotalExecutionTime`: Sum of execution times (seconds)
- `AverageExecutionTime`: Average execution time (seconds)

### WorkerRepository

Manages worker persistence and capability queries.

**Methods:**
- `Create(ctx, worker)`: Create a new worker
- `FindByID(ctx, workerID)`: Find worker by ID (includes capabilities)
- `FindByAccountID(ctx, accountID)`: Find worker by account ID
- `UpdateStatus(ctx, workerID, status)`: Update worker status
- `UpdateHeartbeat(ctx, workerID, time)`: Update heartbeat timestamp
- `FindByStatus(ctx, status)`: Find all workers with a specific status
- `FindByCapabilityTags(ctx, tags)`: Find workers with all specified tags
- `UpdateCapabilities(ctx, workerID, capabilities)`: Replace worker capabilities
- `Delete(ctx, workerID)`: Soft delete a worker

## Database Migrations

The `migrations.go` file provides automatic schema migration using GORM's AutoMigrate feature.

**Usage:**
```go
import "github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/database"

// Run migrations
err := database.RunMigrations(db)
```

**Features:**
- Creates all tables with proper relationships
- Creates performance indexes for common queries
- Supports PostgreSQL-specific types (JSONB, arrays)
- Idempotent - safe to run multiple times

**Indexes Created:**
- Task queries by status and creation time
- Task queries by user and status
- Work record queries by worker and creation time
- Work record queries by worker and status
- Worker capability queries by tag
- Subtask queries by parent task and status

## Usage Examples

See `example_usage.go` for comprehensive examples of using the repositories.

### Basic Task Flow

```go
// 1. Create a task
task := &domain.Task{
    ID:         "task-123",
    UserID:     "user-001",
    TemplateID: "template-001",
    Status:     domain.TaskStatusPending,
    Parameters: domain.JSONB{"input": "data"},
}
taskRepo.Create(ctx, task)

// 2. Schedule and assign to worker
taskRepo.UpdateStatus(ctx, "task-123", domain.TaskStatusScheduled)
taskRepo.UpdateAssignedWorkers(ctx, "task-123", []string{"worker-456"})

// 3. Create work record
record := &domain.WorkRecord{
    ID:        "record-001",
    WorkerID:  "worker-456",
    TaskID:    "task-123",
    StartTime: time.Now(),
    Status:    domain.TaskStatusRunning,
}
workRecordRepo.Create(ctx, record)

// 4. Complete the task
result := domain.JSONB{"output": "result"}
taskRepo.SaveResult(ctx, "task-123", result)
taskRepo.UpdateStatus(ctx, "task-123", domain.TaskStatusCompleted)
taskRepo.SetCompletedAt(ctx, "task-123", time.Now())

// 5. Update work record
endTime := time.Now()
executionTime := int(endTime.Sub(record.StartTime).Seconds())
workRecordRepo.UpdateEndTime(ctx, "record-001", endTime, executionTime)
workRecordRepo.UpdateStatus(ctx, "record-001", domain.TaskStatusCompleted)
```

### Worker Registration

```go
// Register a worker with capabilities
worker := &domain.Worker{
    ID:            "worker-123",
    AccountID:     "account-456",
    Status:        domain.WorkerStatusIdle,
    LastHeartbeat: time.Now(),
    RegisteredAt:  time.Now(),
    Capabilities: []domain.WorkerCapability{
        {
            WorkerID:    "worker-123",
            Tag:         "python",
            Description: "Python 3.9+",
        },
        {
            WorkerID:    "worker-123",
            Tag:         "ml",
            Description: "Machine Learning",
        },
    },
}
workerRepo.Create(ctx, worker)

// Find workers with specific capabilities
workers, _ := workerRepo.FindByCapabilityTags(ctx, []string{"python", "ml"})
```

## Custom Types

### JSONB
PostgreSQL JSONB type for storing arbitrary JSON data.

```go
params := domain.JSONB{
    "key1": "value1",
    "key2": 123,
    "nested": map[string]interface{}{
        "inner": "value",
    },
}
```

### StringArray
PostgreSQL text array type for storing string arrays.

```go
workerIDs := domain.StringArray{"worker-1", "worker-2", "worker-3"}
```

## Error Handling

All repository methods return errors that should be checked. Common error patterns:

- Record not found: Returns error with message "not found"
- Database errors: Wrapped with context using `fmt.Errorf`
- Transaction errors: Automatically rolled back by GORM

## Performance Considerations

1. **Preloading**: Use GORM's Preload for relationships to avoid N+1 queries
2. **Indexes**: Custom indexes are created for common query patterns
3. **Pagination**: Always use limit/offset for large result sets
4. **Context**: All methods accept context for timeout and cancellation support

## Testing

When testing repositories:
1. Use a test database or in-memory SQLite
2. Run migrations before tests
3. Clean up data between tests
4. Use transactions for test isolation

## Requirements Mapping

This implementation satisfies the following requirements:

- **1.1**: Worker registration and storage
- **2.1**: Worker capability management
- **4.1**: Task template-based task creation
- **9.2, 9.3**: Task result persistence and aggregation
- **10.2, 10.5**: Work record creation and persistence
