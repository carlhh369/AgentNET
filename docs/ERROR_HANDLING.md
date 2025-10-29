# Error Handling and Retry Mechanism

## Overview

The error handling system provides robust mechanisms for handling task execution failures with three configurable strategies: RETRY, FAIL_FAST, and REASSIGN. Each strategy is designed for different failure scenarios and requirements.

## Error Types

The system defines the following error types:

```go
type ErrorType string

const (
    ErrorTypeWorkerTimeout       ErrorType = "worker_timeout"
    ErrorTypeWorkerDisconnected  ErrorType = "worker_disconnected"
    ErrorTypeTaskValidationFailed ErrorType = "task_validation_failed"
    ErrorTypeCapabilityMismatch  ErrorType = "capability_mismatch"
    ErrorTypeNoAvailableWorkers  ErrorType = "no_available_workers"
    ErrorTypeExecutionError      ErrorType = "execution_error"
    ErrorTypeInternalError       ErrorType = "internal_error"
    ErrorTypeResourceExhausted   ErrorType = "resource_exhausted"
    ErrorTypeInvalidInput        ErrorType = "invalid_input"
)
```

## Error Handling Strategies

### 1. RETRY Strategy

**Use Case**: Transient failures that may succeed on retry (network issues, temporary resource unavailability)

**Behavior**:
- Automatically retries failed tasks up to a maximum of 3 times (configurable)
- Increments retry count on each failure
- Resets task status to PENDING for rescheduling
- Clears assigned workers to allow fresh worker selection
- Marks task as FAILED after max retries exceeded

**Configuration**:
```go
task.ErrorHandling = domain.ErrorHandlingRetry
```

**Example**:
```go
// Task fails due to temporary network issue
// System automatically retries up to 3 times
// If all retries fail, task is marked as FAILED
```

### 2. FAIL_FAST Strategy

**Use Case**: Permanent failures that won't benefit from retry (invalid input, logic errors)

**Behavior**:
- Immediately marks task as FAILED on first error
- Saves error details in task result
- No retry attempts
- Sets completion timestamp

**Configuration**:
```go
task.ErrorHandling = domain.ErrorHandlingFailFast
```

**Example**:
```go
// Task fails due to invalid input parameters
// System immediately marks as FAILED
// No retry attempts are made
```

### 3. REASSIGN Strategy

**Use Case**: Worker-specific failures where another worker might succeed

**Behavior**:
- Reassigns task to a different worker
- Clears previous worker assignments
- Resets task status to PENDING
- Limits reassignments to 3 attempts (configurable)
- Marks task as FAILED after max reassignments

**Configuration**:
```go
task.ErrorHandling = domain.ErrorHandlingReassign
```

**Example**:
```go
// Task fails on Worker A due to missing dependency
// System reassigns to Worker B
// If Worker B also fails, tries Worker C
// After 3 reassignments, marks as FAILED
```

## Error Handling Flow

```mermaid
stateDiagram-v2
    [*] --> TaskRunning
    TaskRunning --> ErrorDetected: Error Occurs
    ErrorDetected --> CheckStrategy: Evaluate Strategy
    
    CheckStrategy --> Retry: RETRY Strategy
    CheckStrategy --> FailFast: FAIL_FAST Strategy
    CheckStrategy --> Reassign: REASSIGN Strategy
    
    Retry --> RetryCount: Check Retry Count
    RetryCount --> TaskPending: Count < Max
    RetryCount --> TaskFailed: Count >= Max
    
    Reassign --> ReassignCount: Check Reassignment Count
    ReassignCount --> TaskPending: Count < Max
    ReassignCount --> TaskFailed: Count >= Max
    
    FailFast --> TaskFailed
    TaskPending --> TaskRunning: Rescheduled
    TaskFailed --> [*]
    TaskRunning --> TaskCompleted: Success
    TaskCompleted --> [*]
```

## Audit Logging

All errors are logged with comprehensive information for audit purposes:

```go
logger.Error("Task execution error",
    zap.String("task_id", task.ID),
    zap.String("user_id", task.UserID),
    zap.String("template_id", task.TemplateID),
    zap.String("worker_id", workerID),
    zap.String("error_code", err.Code),
    zap.String("error_message", err.Message),
    zap.Any("error_details", err.Details),
    zap.String("error_handling_strategy", string(task.ErrorHandling)),
    zap.Int("retry_count", task.RetryCount),
    zap.Time("timestamp", time.Now()),
)
```

## Work Record Updates

When a task fails, the system automatically:
1. Updates the work record status to FAILED
2. Records the end time and execution duration
3. Updates worker state to IDLE
4. Preserves execution history for analytics

## Usage Examples

### Defining Error Handling in Task Template

```go
template := &domain.TaskTemplate{
    TemplateID:      "data-processing",
    Name:            "Data Processing Task",
    RequiredTags:    []string{"python", "pandas"},
    WorkerRedundancy: 1,
    ErrorHandling:   domain.ErrorHandlingRetry, // Use retry strategy
    Timeout:         3600,
}
```

### Handling Task Failure

```go
// In worker or task execution monitor
taskError := &TaskError{
    Code:    string(ErrorTypeExecutionError),
    Message: "Failed to process data",
    Details: map[string]interface{}{
        "error": err.Error(),
        "step":  "data_validation",
    },
}

// Error handler automatically applies configured strategy
err := errorHandler.HandleError(ctx, task, workerID, taskError)
```

### Custom Error Handling Configuration

```go
// Create error handler with custom max retries
errorHandler, err := NewErrorHandler(ErrorHandlerConfig{
    TaskRepo:       taskRepo,
    WorkRecordRepo: workRecordRepo,
    StateManager:   stateManager,
    TaskScheduler:  taskScheduler,
    Logger:         logger,
    MaxRetries:     5, // Custom max retries (default is 3)
})
```

## Best Practices

1. **Choose the Right Strategy**:
   - Use RETRY for transient failures (network, temporary unavailability)
   - Use FAIL_FAST for permanent failures (invalid input, logic errors)
   - Use REASSIGN for worker-specific issues (missing dependencies, resource constraints)

2. **Provide Detailed Error Information**:
   - Include error code, message, and relevant details
   - Help with debugging and analytics

3. **Monitor Error Rates**:
   - Track error types and frequencies
   - Identify patterns and systemic issues
   - Adjust strategies based on observed behavior

4. **Set Appropriate Timeouts**:
   - Configure task timeouts based on expected execution time
   - Prevent indefinite hanging

5. **Review Audit Logs**:
   - Regularly review error logs
   - Identify recurring issues
   - Improve system reliability

## Configuration

Error handling can be configured at multiple levels:

1. **Task Template Level**: Default strategy for all tasks using the template
2. **Task Level**: Override template strategy for specific task instances
3. **System Level**: Configure max retries and reassignments globally

## Integration with Task Execution Monitor

The error handler is integrated with the task execution monitor:

```go
monitor, err := NewTaskExecutionMonitor(TaskExecutionMonitorConfig{
    TaskRepo:       taskRepo,
    WorkRecordRepo: workRecordRepo,
    StateManager:   stateManager,
    TemplateRegistry: templateRegistry,
    TaskScheduler:  taskScheduler,
    ErrorHandler:   errorHandler, // Optional, auto-created if nil
    Logger:         logger,
})
```

## Error Recovery

The system supports automatic recovery through:
- Automatic rescheduling for RETRY and REASSIGN strategies
- Worker state management to prevent stuck workers
- Task status tracking for monitoring and intervention
- Comprehensive logging for post-mortem analysis
