# Task Execution Monitor

## Overview

The Task Execution Monitor is responsible for monitoring task execution, handling progress updates from workers, processing task completion and failure events, and implementing error handling strategies.

## Features

### 1. Task Monitoring
- **Start Monitoring**: Creates work records when tasks are assigned to workers
- **Progress Tracking**: Receives and logs progress updates from workers
- **Status Management**: Tracks task execution status throughout the lifecycle

### 2. Completion Handling
- **Result Processing**: Handles task completion results from workers
- **Work Record Updates**: Updates work records with execution time and status
- **Worker State Management**: Sets workers back to IDLE state after completion
- **Multi-Worker Support**: Waits for all assigned workers to complete before marking task as COMPLETED

### 3. Failure Handling
- **Error Processing**: Handles task failures reported by workers
- **Strategy-Based Recovery**: Implements different error handling strategies:
  - **RETRY**: Automatically retries failed tasks up to 3 times
  - **FAIL_FAST**: Immediately marks task as failed without retry
  - **REASSIGN**: Reassigns failed task to a different worker

### 4. Timeout Detection
- **Automatic Timeout Checking**: Periodically checks for tasks that exceed their timeout
- **Timeout Handling**: Marks timed-out tasks and updates worker states
- **Configurable Intervals**: Customizable timeout check frequency

## Architecture

### Components

```
TaskExecutionMonitor
├── StartMonitoring()      - Initialize task monitoring
├── UpdateProgress()        - Handle progress updates
├── HandleCompletion()      - Process task completion
├── HandleFailure()         - Process task failure
├── CheckTimeout()          - Check for task timeout
└── StartTimeoutMonitor()   - Background timeout monitoring
```

### Dependencies

- **TaskRepository**: Persist task status and results
- **WorkRecordRepository**: Track worker execution history
- **WorkerStateManager**: Manage worker availability states
- **TaskTemplateRegistry**: Access error handling strategies
- **TaskScheduler**: Reschedule tasks for retry/reassign (optional)

## Usage

### Initialization

```go
monitor, err := service.NewTaskExecutionMonitor(service.TaskExecutionMonitorConfig{
    TaskRepo:             taskRepo,
    WorkRecordRepo:       workRecordRepo,
    StateManager:         stateManager,
    TemplateRegistry:     templateRegistry,
    TaskScheduler:        scheduler, // Optional
    Logger:               logger,
    TimeoutCheckInterval: 30 * time.Second,
})
```

### Starting Monitoring

When a task is assigned to a worker:

```go
err := monitor.StartMonitoring(ctx, taskID, workerID)
```

This creates a work record with:
- Worker ID
- Task ID
- Start time
- Initial status (RUNNING)

### Progress Updates

Workers send progress updates via WebSocket:

```json
{
  "type": "task_progress",
  "payload": {
    "task_id": "task-123",
    "percentage": 50,
    "message": "Processing data..."
  }
}
```

The monitor logs progress but doesn't persist it to avoid excessive database writes.

### Task Completion

Workers send completion results:

```json
{
  "type": "task_result",
  "payload": {
    "task_id": "task-123",
    "output": {
      "status": "success",
      "result": "Task completed successfully"
    }
  }
}
```

The monitor:
1. Updates work record status to COMPLETED
2. Records execution time
3. Sets worker state to IDLE
4. Checks if all workers completed (for redundant tasks)
5. Saves task result and marks task as COMPLETED

### Task Failure

Workers report failures:

```json
{
  "type": "task_failure",
  "payload": {
    "task_id": "task-123",
    "error_code": "EXECUTION_ERROR",
    "error_message": "Failed to process data",
    "error_details": {
      "error_type": "timeout"
    }
  }
}
```

The monitor:
1. Updates work record status to FAILED
2. Records execution time
3. Sets worker state to IDLE
4. Applies error handling strategy from task template

## Error Handling Strategies

### RETRY Strategy

```go
template := &domain.TaskTemplate{
    ErrorHandling: domain.ErrorHandlingRetry,
    // ... other fields
}
```

**Behavior**:
- Task fails → Increment retry count
- If retry count < 3 → Reset status to PENDING and reschedule
- If retry count >= 3 → Mark as FAILED

**Use Case**: Transient errors, network issues, temporary resource unavailability

### FAIL_FAST Strategy

```go
template := &domain.TaskTemplate{
    ErrorHandling: domain.ErrorHandlingFailFast,
    // ... other fields
}
```

**Behavior**:
- Task fails → Immediately mark as FAILED
- Save error details as result
- No retry attempts

**Use Case**: Invalid input, configuration errors, permanent failures

### REASSIGN Strategy

```go
template := &domain.TaskTemplate{
    ErrorHandling: domain.ErrorHandlingReassign,
    // ... other fields
}
```

**Behavior**:
- Task fails → Reset status to PENDING
- Clear assigned workers
- Reschedule to different worker

**Use Case**: Worker-specific issues, resource constraints on specific workers

## Timeout Monitoring

### Configuration

```go
monitor, err := service.NewTaskExecutionMonitor(service.TaskExecutionMonitorConfig{
    // ... other fields
    TimeoutCheckInterval: 30 * time.Second, // Check every 30 seconds
})
```

### Starting the Monitor

```go
go func() {
    if err := monitor.StartTimeoutMonitor(ctx); err != nil {
        logger.Error("Timeout monitor stopped", zap.Error(err))
    }
}()
```

### Timeout Detection

The monitor:
1. Periodically checks all RUNNING tasks
2. Compares elapsed time with template timeout
3. If timeout exceeded:
   - Updates task status to TIMEOUT
   - Updates all running work records to TIMEOUT
   - Sets workers back to IDLE

## Worker Redundancy

When `WorkerRedundancy > 1`, the same task is assigned to multiple workers.

### Example

```go
template := &domain.TaskTemplate{
    WorkerRedundancy: 3, // Assign to 3 workers
    // ... other fields
}
```

### Execution Flow

1. Task assigned to worker-1, worker-2, worker-3
2. Three work records created (one per worker)
3. Each worker executes independently
4. Monitor tracks completion for each worker
5. Task marked COMPLETED only when all workers complete
6. Results from all workers are aggregated

### Benefits

- **Fault Tolerance**: If one worker fails, others continue
- **Result Verification**: Compare results from multiple workers
- **Load Distribution**: Distribute computation across workers

## Integration Points

### WebSocket Handler

The WebSocket handler receives messages from workers and forwards them to the execution monitor:

```go
// In websocket_handler.go
func (h *WebSocketHandler) handleTaskResult(ctx context.Context, workerID string, payload map[string]interface{}) {
    // Extract task result
    result := &service.TaskResult{...}
    
    // Forward to execution monitor
    h.executionMonitor.HandleCompletion(ctx, taskID, workerID, result)
}
```

### Task Assignment Service

When assigning tasks, the service starts monitoring:

```go
// In task_assignment_service.go
func (s *taskAssignmentService) SendTaskToWorker(ctx context.Context, workerID string, task *domain.Task) error {
    // Send task via WebSocket
    s.connectionManager.SendMessage(workerID, message)
    
    // Start monitoring
    s.executionMonitor.StartMonitoring(ctx, task.ID, workerID)
}
```

## Database Schema

### Work Records

```sql
CREATE TABLE work_records (
    id VARCHAR(255) PRIMARY KEY,
    worker_id VARCHAR(255) NOT NULL,
    task_id VARCHAR(255) NOT NULL,
    start_time TIMESTAMP NOT NULL,
    end_time TIMESTAMP,
    status VARCHAR(50) NOT NULL,
    execution_time INTEGER,
    created_at TIMESTAMP,
    updated_at TIMESTAMP
);
```

### Task Status Flow

```
PENDING → SCHEDULED → RUNNING → COMPLETED
                              ↘ FAILED
                              ↘ TIMEOUT
                              ↘ CANCELLED
```

## Best Practices

### 1. Timeout Configuration

- Set realistic timeouts based on task complexity
- Consider network latency and processing time
- Use longer timeouts for complex computations

### 2. Error Handling Strategy Selection

- **RETRY**: For transient errors (network, temporary unavailability)
- **FAIL_FAST**: For permanent errors (invalid input, configuration)
- **REASSIGN**: For worker-specific issues (resource constraints)

### 3. Worker Redundancy

- Use redundancy for critical tasks
- Balance redundancy with resource usage
- Consider result aggregation complexity

### 4. Progress Updates

- Send progress updates at meaningful intervals
- Avoid excessive updates (network overhead)
- Include descriptive messages for debugging

### 5. Monitoring

- Monitor timeout rates to adjust timeout values
- Track retry counts to identify problematic tasks
- Analyze failure patterns to improve error handling

## Testing

### Unit Tests

Test individual components:
- Progress update handling
- Completion processing
- Failure handling with different strategies
- Timeout detection

### Integration Tests

Test end-to-end flows:
- Task assignment → execution → completion
- Task failure → retry → success
- Task timeout → cleanup
- Multi-worker redundancy

## Future Enhancements

1. **Advanced Timeout Strategies**
   - Per-subtask timeouts
   - Dynamic timeout adjustment based on historical data

2. **Result Aggregation**
   - Consensus algorithms for redundant results
   - Weighted voting based on worker reputation

3. **Adaptive Error Handling**
   - Machine learning-based strategy selection
   - Dynamic retry count adjustment

4. **Performance Optimization**
   - Batch work record updates
   - Caching for frequently accessed tasks
   - Asynchronous result processing

## Related Documentation

- [Task Scheduling and Assignment](./README_TASK_SCHEDULER.md)
- [Worker State Management](../docs/WORKER_STATE_MANAGEMENT.md)
- [Task Template System](./README_TASK_TEMPLATES.md)
