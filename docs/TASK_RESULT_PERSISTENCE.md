# Task Result Persistence

## Overview

The Task Result Persistence module handles the complete lifecycle of persisting task execution results, including:
- Saving aggregated results to the database
- Updating task status (COMPLETED or FAILED)
- Creating work records for each worker
- Providing API endpoints to query task results

This module fulfills requirements 9.2, 9.3, 9.4, 9.5, 10.1, and 10.2 from the specification.

## Architecture

### Components

1. **TaskResultService**: Core service that handles result persistence and work record creation
2. **TaskHandler**: HTTP handler that exposes the task query API endpoint
3. **TaskRepository**: Data access layer for task operations
4. **WorkRecordRepository**: Data access layer for work record operations

### Data Flow

```
Worker Completes Task
    ↓
ResultAggregator.AddResult()
    ↓
ResultAggregator.IsComplete() → Check if all workers finished
    ↓
ResultAggregator.Aggregate() → Combine all worker results
    ↓
TaskResultService.PersistTaskResult()
    ├─→ Save aggregated result to Task.result
    ├─→ Update Task.status (COMPLETED/FAILED)
    ├─→ Set Task.completed_at timestamp
    └─→ Create WorkRecord for each worker
    ↓
ResultAggregator.Clear() → Clean up memory
    ↓
Client queries via GET /api/tasks/:taskId
    ↓
TaskResultService.GetTaskResult()
    ↓
Return complete task with results
```

## API Endpoints

### GET /api/tasks/:taskId

Retrieves complete task information including execution results.

**Request:**
```http
GET /api/tasks/task-123 HTTP/1.1
Host: orchestrator.example.com
```

**Response (Success - 200 OK):**
```json
{
  "id": "task-123",
  "user_id": "user-456",
  "template_id": "template-789",
  "status": "completed",
  "parameters": {
    "input": "sample data"
  },
  "assigned_workers": ["worker-1", "worker-2"],
  "result": {
    "task_id": "task-123",
    "aggregated_output": {
      "outputs": [
        {"result": "success", "data": "processed data 1"},
        {"result": "success", "data": "processed data 2"}
      ],
      "worker_ids": ["worker-1", "worker-2"],
      "worker_count": 2,
      "total_execution_time": 95,
      "average_execution_time": 47
    },
    "worker_results": [
      {
        "worker_id": "worker-1",
        "output": {"result": "success", "data": "processed data 1"},
        "execution_time": 45,
        "completed_at": "2024-01-01T12:00:00Z"
      },
      {
        "worker_id": "worker-2",
        "output": {"result": "success", "data": "processed data 2"},
        "execution_time": 50,
        "completed_at": "2024-01-01T12:00:05Z"
      }
    ],
    "completed_at": "2024-01-01T12:00:05Z",
    "worker_count": 2
  },
  "error_handling": "retry",
  "retry_count": 0,
  "priority": 0,
  "timeout": 3600,
  "created_at": "2024-01-01T11:59:00Z",
  "updated_at": "2024-01-01T12:00:05Z",
  "completed_at": "2024-01-01T12:00:05Z"
}
```

**Response (Not Found - 404):**
```json
{
  "error": "Task not found",
  "message": "failed to find task: task not found: task-999"
}
```

**Response (Bad Request - 400):**
```json
{
  "error": "Invalid request",
  "message": "Task ID is required"
}
```

## Service Interface

### TaskResultService

```go
type TaskResultService interface {
    // PersistTaskResult persists the aggregated task result and creates work records
    PersistTaskResult(ctx context.Context, taskID string, aggregatedResult *AggregatedResult, status domain.TaskStatus) error

    // GetTaskResult retrieves a task with its result
    GetTaskResult(ctx context.Context, taskID string) (*domain.Task, error)
}
```

### Usage Example

```go
// Initialize service
taskResultService, err := service.NewTaskResultService(service.TaskResultServiceConfig{
    TaskRepo:       taskRepo,
    WorkRecordRepo: workRecordRepo,
    Logger:         logger,
})
if err != nil {
    log.Fatal("Failed to initialize task result service", err)
}

// Persist task result after aggregation
aggregatedResult := &service.AggregatedResult{
    TaskID: "task-123",
    Results: []service.WorkerResult{
        {
            WorkerID:      "worker-1",
            Output:        map[string]interface{}{"result": "success"},
            ExecutionTime: 45,
            CompletedAt:   time.Now(),
        },
    },
    AggregatedOutput: map[string]interface{}{
        "output": map[string]interface{}{"result": "success"},
        "worker_id": "worker-1",
        "execution_time": 45,
    },
    CompletedAt: time.Now(),
}

err = taskResultService.PersistTaskResult(ctx, "task-123", aggregatedResult, domain.TaskStatusCompleted)
if err != nil {
    log.Error("Failed to persist task result", err)
}

// Retrieve task result
task, err := taskResultService.GetTaskResult(ctx, "task-123")
if err != nil {
    log.Error("Failed to get task result", err)
}
```

## Work Record Creation

When a task result is persisted, the service automatically creates work records for each worker that participated in the task execution.

### Work Record Fields

- **ID**: Unique identifier for the work record
- **WorkerID**: ID of the worker who executed the task
- **TaskID**: ID of the task that was executed
- **StartTime**: When the worker started executing the task (calculated from completion time - execution time)
- **EndTime**: When the worker completed the task
- **Status**: Final status of the task (COMPLETED, FAILED, TIMEOUT)
- **ExecutionTime**: Duration of task execution in seconds

### Work Record Behavior

1. **New Work Record**: If no work record exists for a worker-task pair, a new record is created
2. **Update Existing**: If a work record already exists (created during task assignment), it is updated with end time and final status
3. **Error Handling**: If work record creation fails for one worker, the service continues creating records for other workers

## Integration with Other Modules

### ResultAggregator Integration

The TaskResultService is designed to work seamlessly with the ResultAggregator:

```go
// 1. Workers report results
resultAggregator.AddResult(ctx, taskID, workerID, result)

// 2. Check if all results collected
isComplete, _ := resultAggregator.IsComplete(ctx, taskID)

// 3. Aggregate results
aggregatedResult, _ := resultAggregator.Aggregate(ctx, taskID)

// 4. Persist to database
taskResultService.PersistTaskResult(ctx, taskID, aggregatedResult, domain.TaskStatusCompleted)

// 5. Clean up memory
resultAggregator.Clear(ctx, taskID)
```

### TaskExecutionMonitor Integration

The TaskExecutionMonitor can use TaskResultService to persist results when tasks complete:

```go
// When task completes successfully
aggregatedResult, err := resultAggregator.Aggregate(ctx, taskID)
if err == nil {
    taskResultService.PersistTaskResult(ctx, taskID, aggregatedResult, domain.TaskStatusCompleted)
}

// When task fails
aggregatedResult, err := resultAggregator.Aggregate(ctx, taskID)
if err == nil {
    taskResultService.PersistTaskResult(ctx, taskID, aggregatedResult, domain.TaskStatusFailed)
}
```

## Database Schema

### Task Table Updates

The `result` field in the `tasks` table stores the aggregated result as JSONB:

```sql
{
  "task_id": "task-123",
  "aggregated_output": {
    "outputs": [...],
    "worker_count": 2,
    "total_execution_time": 95
  },
  "worker_results": [
    {
      "worker_id": "worker-1",
      "output": {...},
      "execution_time": 45,
      "completed_at": "2024-01-01T12:00:00Z"
    }
  ],
  "completed_at": "2024-01-01T12:00:05Z",
  "worker_count": 2
}
```

### Work Records Table

Each worker's execution creates a record in the `work_records` table:

```sql
CREATE TABLE work_records (
    id VARCHAR(255) PRIMARY KEY,
    worker_id VARCHAR(255) NOT NULL,
    task_id VARCHAR(255) NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP,
    status VARCHAR(50) NOT NULL,
    execution_time INTEGER,
    created_at TIMESTAMP NOT NULL,
    updated_at TIMESTAMP NOT NULL
);
```

## Error Handling

### Service-Level Errors

1. **Task Not Found**: Returns error if task doesn't exist
2. **Repository Errors**: Wraps and returns database errors
3. **Work Record Failures**: Logs errors but continues processing other workers

### HTTP Handler Errors

1. **400 Bad Request**: Missing or invalid task ID
2. **404 Not Found**: Task doesn't exist
3. **500 Internal Server Error**: Database or service errors

## Logging

The service provides comprehensive logging at different levels:

- **Info**: Successful operations (result persisted, task retrieved)
- **Error**: Failed operations (database errors, task not found)
- **Debug**: Detailed information (work record details, start times)

Example log output:
```
INFO  Persisting task result  task_id=task-123 status=completed
INFO  Work record created  record_id=record-456 worker_id=worker-1 task_id=task-123 execution_time=45
INFO  Task result persisted successfully  task_id=task-123 status=completed worker_count=2
```

## Testing

### Unit Tests

Test the core service logic:
- Result persistence with single worker
- Result persistence with multiple workers
- Work record creation
- Error handling for missing tasks
- Status updates

### Integration Tests

Test the complete flow:
- End-to-end result persistence
- API endpoint responses
- Database state verification
- Work record creation verification

### Example Test

```go
func TestPersistTaskResult(t *testing.T) {
    // Setup
    taskRepo := &mockTaskRepository{}
    workRecordRepo := &mockWorkRecordRepository{}
    logger := zap.NewNop()
    
    service, _ := NewTaskResultService(TaskResultServiceConfig{
        TaskRepo:       taskRepo,
        WorkRecordRepo: workRecordRepo,
        Logger:         logger,
    })
    
    // Test data
    aggregatedResult := &AggregatedResult{
        TaskID: "task-123",
        Results: []WorkerResult{
            {
                WorkerID:      "worker-1",
                Output:        map[string]interface{}{"result": "success"},
                ExecutionTime: 45,
                CompletedAt:   time.Now(),
            },
        },
        AggregatedOutput: map[string]interface{}{},
        CompletedAt:      time.Now(),
    }
    
    // Execute
    err := service.PersistTaskResult(context.Background(), "task-123", aggregatedResult, domain.TaskStatusCompleted)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, 1, taskRepo.saveResultCallCount)
    assert.Equal(t, 1, workRecordRepo.createCallCount)
}
```

## Performance Considerations

1. **Batch Operations**: Work records are created sequentially but failures don't block other records
2. **Transaction Management**: Consider wrapping operations in a transaction for atomicity
3. **Memory Cleanup**: ResultAggregator should clear results after persistence to free memory
4. **Indexing**: Ensure proper indexes on task_id and worker_id in work_records table

## Future Enhancements

1. **Transaction Support**: Wrap all persistence operations in a database transaction
2. **Retry Logic**: Add retry mechanism for failed work record creation
3. **Batch Work Record Creation**: Create all work records in a single batch operation
4. **Result Compression**: Compress large result payloads before storing
5. **Result Archival**: Move old results to archive storage after a retention period
6. **Metrics**: Add Prometheus metrics for result persistence operations
