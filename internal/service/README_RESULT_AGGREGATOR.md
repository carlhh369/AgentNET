# Result Aggregator

## Overview

The Result Aggregator is responsible for collecting, tracking, and aggregating results from multiple workers executing the same task. It supports both single-worker and multi-worker (redundancy) scenarios, ensuring all expected results are collected before aggregation.

## Features

- **Result Collection**: Collects results from workers as they complete tasks
- **Completion Tracking**: Monitors whether all assigned workers have reported results
- **Result Aggregation**: Combines results from multiple workers into a unified output
- **Single Worker Support**: Handles tasks assigned to a single worker
- **Multi-Worker Support**: Handles tasks with worker redundancy (multiple workers)
- **Memory Management**: Provides cleanup mechanism to free memory after aggregation

## Architecture

### Components

```
┌─────────────────────────────────────────────────────────────┐
│                    Result Aggregator                         │
├─────────────────────────────────────────────────────────────┤
│                                                               │
│  ┌──────────────────────────────────────────────────────┐  │
│  │           In-Memory Result Store                      │  │
│  │  Key: TaskID → Map[WorkerID → WorkerResult]         │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                               │
│  ┌──────────────────────────────────────────────────────┐  │
│  │              Core Operations                          │  │
│  │  • AddResult()      - Collect worker result          │  │
│  │  • IsComplete()     - Check all results collected    │  │
│  │  • Aggregate()      - Combine all results            │  │
│  │  • Clear()          - Cleanup memory                 │  │
│  └──────────────────────────────────────────────────────┘  │
│                                                               │
└─────────────────────────────────────────────────────────────┘
         │                                    │
         ▼                                    ▼
┌──────────────────┐              ┌──────────────────────┐
│  Task Repository │              │ WorkRecord Repository│
└──────────────────┘              └──────────────────────┘
```

## Usage

### Initialization

```go
import (
    "github.com/decentralized-agent-scheduler/orchestrator/internal/service"
    "go.uber.org/zap"
)

// Create result aggregator
aggregator, err := service.NewResultAggregator(service.ResultAggregatorConfig{
    TaskRepo:       taskRepository,
    WorkRecordRepo: workRecordRepository,
    Logger:         logger,
})
if err != nil {
    log.Fatal(err)
}
```

### Adding Results

```go
// Worker completes task and reports result
result := map[string]interface{}{
    "status": "success",
    "data": map[string]interface{}{
        "processed_items": 100,
        "errors": 0,
    },
}

err := aggregator.AddResult(ctx, taskID, workerID, result)
if err != nil {
    log.Printf("Failed to add result: %v", err)
}
```

### Checking Completion

```go
// Check if all workers have reported results
isComplete, err := aggregator.IsComplete(ctx, taskID)
if err != nil {
    log.Printf("Failed to check completion: %v", err)
}

if isComplete {
    // All results collected, ready to aggregate
}
```

### Aggregating Results

```go
// Aggregate all collected results
aggregated, err := aggregator.Aggregate(ctx, taskID)
if err != nil {
    log.Printf("Failed to aggregate: %v", err)
    return
}

// Access aggregated data
fmt.Printf("Task ID: %s\n", aggregated.TaskID)
fmt.Printf("Worker Count: %d\n", len(aggregated.Results))
fmt.Printf("Aggregated Output: %+v\n", aggregated.AggregatedOutput)
```

### Cleanup

```go
// Clear results from memory after processing
err := aggregator.Clear(ctx, taskID)
if err != nil {
    log.Printf("Failed to clear results: %v", err)
}
```

## Data Structures

### WorkerResult

Represents a single worker's result:

```go
type WorkerResult struct {
    WorkerID      string                 // Worker identifier
    Output        map[string]interface{} // Worker's output data
    ExecutionTime int                    // Execution time in seconds
    CompletedAt   time.Time              // Completion timestamp
}
```

### AggregatedResult

Represents the aggregated result from all workers:

```go
type AggregatedResult struct {
    TaskID           string                   // Task identifier
    Results          []WorkerResult           // Individual worker results
    AggregatedOutput map[string]interface{}   // Combined output
    CompletedAt      time.Time                // Aggregation timestamp
}
```

## Aggregation Logic

### Single Worker

For tasks with a single worker, the aggregated output contains:

```json
{
  "output": { /* worker's output */ },
  "worker_id": "worker-1",
  "execution_time": 300
}
```

### Multiple Workers

For tasks with multiple workers (redundancy), the aggregated output contains:

```json
{
  "outputs": [
    { /* worker-1 output */ },
    { /* worker-2 output */ },
    { /* worker-3 output */ }
  ],
  "worker_ids": ["worker-1", "worker-2", "worker-3"],
  "worker_count": 3,
  "total_execution_time": 850,
  "average_execution_time": 283
}
```

## Integration with Task Execution Monitor

The Result Aggregator is typically used in conjunction with the Task Execution Monitor:

```go
// In TaskExecutionMonitor.HandleCompletion()

// 1. Add result to aggregator
err := resultAggregator.AddResult(ctx, taskID, workerID, result.Output)
if err != nil {
    return err
}

// 2. Check if all results collected
isComplete, err := resultAggregator.IsComplete(ctx, taskID)
if err != nil {
    return err
}

// 3. If complete, aggregate and persist
if isComplete {
    aggregated, err := resultAggregator.Aggregate(ctx, taskID)
    if err != nil {
        return err
    }

    // Save to database
    err = taskRepo.SaveResult(ctx, taskID, domain.JSONB(aggregated.AggregatedOutput))
    if err != nil {
        return err
    }

    // Update task status
    err = taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatusCompleted)
    if err != nil {
        return err
    }

    // Cleanup
    err = resultAggregator.Clear(ctx, taskID)
    if err != nil {
        log.Printf("Failed to clear results: %v", err)
    }
}
```

## Workflow

```
┌─────────────┐
│   Worker 1  │──┐
└─────────────┘  │
                 │  Report Results
┌─────────────┐  │
│   Worker 2  │──┼──────────────────┐
└─────────────┘  │                  │
                 │                  ▼
┌─────────────┐  │         ┌────────────────┐
│   Worker 3  │──┘         │     Result     │
└─────────────┘            │   Aggregator   │
                           └────────────────┘
                                    │
                                    │ All Results Collected?
                                    ▼
                           ┌────────────────┐
                           │   Aggregate    │
                           │    Results     │
                           └────────────────┘
                                    │
                                    ▼
                           ┌────────────────┐
                           │    Persist     │
                           │   to Database  │
                           └────────────────┘
                                    │
                                    ▼
                           ┌────────────────┐
                           │  Clear Memory  │
                           └────────────────┘
```

## Error Handling

The Result Aggregator handles several error scenarios:

1. **Worker Not Assigned**: Returns error if a worker tries to submit a result for a task it's not assigned to
2. **Task Not Found**: Returns error if the task doesn't exist
3. **Incomplete Results**: Returns error if trying to aggregate before all results are collected
4. **Repository Errors**: Propagates errors from underlying repositories

## Thread Safety

The Result Aggregator uses mutex locks to ensure thread-safe access to the in-memory result store, allowing concurrent result submissions from multiple workers.

## Memory Management

Results are stored in memory until aggregation is complete. After aggregation and persistence, use the `Clear()` method to free memory:

```go
// After successful aggregation and persistence
err := aggregator.Clear(ctx, taskID)
```

## Requirements Mapping

This implementation satisfies the following requirements:

- **Requirement 9.1**: Receives worker-reported execution results
- **Requirement 9.2**: Persists single worker results
- **Requirement 9.3**: Aggregates and persists multiple worker results

## Testing

Run tests with:

```bash
go test -v ./internal/service -run TestResultAggregator
```

Test coverage includes:
- Result addition for single and multiple workers
- Completion checking
- Result aggregation
- Error handling
- Memory cleanup

## Future Enhancements

Potential improvements:

1. **Persistent Storage**: Move result storage from memory to Redis for distributed deployments
2. **Custom Aggregation**: Support pluggable aggregation strategies
3. **Result Validation**: Add schema validation for worker results
4. **Consensus Logic**: Implement voting/consensus for redundant worker results
5. **Partial Results**: Support partial result collection with timeouts
