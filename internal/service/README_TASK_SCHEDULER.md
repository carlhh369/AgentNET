# Task Scheduler Module

## Overview

The Task Scheduler module is responsible for intelligently assigning tasks to available workers in the decentralized agent network. It implements multiple scheduling strategies, integrates with Kafka for task queuing, and manages the complete task scheduling lifecycle.

## Components

### 1. TaskScheduler

The main scheduler interface that orchestrates task assignment to workers.

**Key Features:**
- Schedule tasks to available workers based on capabilities
- Support multiple scheduling strategies
- Queue tasks when no workers are available
- Update task and worker states
- Start/stop background task processing

**Interface:**
```go
type TaskScheduler interface {
    Schedule(ctx context.Context, task *domain.Task) (*ScheduleResult, error)
    SetStrategy(strategy SchedulingStrategy) error
    GetStrategy() SchedulingStrategy
    Start(ctx context.Context) error
    Stop() error
}
```

### 2. Scheduling Strategies

Three built-in strategies for worker selection:

#### RoundRobinStrategy
- Distributes tasks evenly across workers
- Simple and fair distribution
- Best for: Homogeneous worker pools with similar capabilities

#### LoadBalancingStrategy
- Selects workers with the longest idle time
- Balances load based on worker availability
- Best for: Heterogeneous workloads with varying execution times

#### PriorityBasedStrategy
- Considers task priority and worker capabilities
- Scores workers based on:
  - Number of matching capabilities
  - Idle time (weighted by task priority)
  - Random factor for tie-breaking
- Best for: Mixed priority workloads requiring intelligent assignment

**Interface:**
```go
type SchedulingStrategy interface {
    SelectWorkers(ctx context.Context, task *domain.Task, availableWorkers []*WorkerState, count int) ([]string, error)
    Name() string
}
```

### 3. Task Queue

Kafka-based task queue for asynchronous task processing.

**Features:**
- Enqueue tasks when workers are unavailable
- Dequeue and process tasks in background
- Reliable message delivery with Kafka
- Consumer group support for horizontal scaling

**Interface:**
```go
type TaskQueue interface {
    Enqueue(ctx context.Context, task *domain.Task) error
    Dequeue(ctx context.Context, handler TaskHandler) error
    Close() error
}
```

## Architecture

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │ Submit Task
       ▼
┌─────────────────────────────────────────┐
│         Task Scheduler                  │
│  ┌────────────────────────────────┐    │
│  │  1. Get Task Template          │    │
│  │  2. Get Available Workers      │    │
│  │  3. Match Capabilities         │    │
│  │  4. Select Workers (Strategy)  │    │
│  │  5. Update Task & Worker State │    │
│  └────────────────────────────────┘    │
└───────┬─────────────────────┬───────────┘
        │                     │
        │ Workers Available   │ No Workers
        ▼                     ▼
┌──────────────┐      ┌──────────────┐
│   Workers    │      │  Task Queue  │
│   (Busy)     │      │   (Kafka)    │
└──────────────┘      └──────┬───────┘
                             │
                             │ Retry Later
                             ▼
                      ┌──────────────┐
                      │  Scheduler   │
                      │  (Consumer)  │
                      └──────────────┘
```

## Usage

### Basic Setup

```go
import (
    "github.com/decentralized-agent-scheduler/orchestrator/internal/service"
    "github.com/decentralized-agent-scheduler/orchestrator/internal/config"
)

// Initialize dependencies
stateManager := service.NewWorkerStateManager(redisClient, workerRepo, logger)
capabilityMatcher := service.NewTagBasedMatcher()
templateRegistry := service.NewTaskTemplateRegistry()
taskQueue := service.NewTaskQueue(kafkaClient, logger)

// Choose a scheduling strategy
strategy := service.NewRoundRobinStrategy(logger)
// or: strategy := service.NewLoadBalancingStrategy(stateManager, logger)
// or: strategy := service.NewPriorityBasedStrategy(stateManager, logger)

// Create scheduler
scheduler, err := service.NewTaskScheduler(service.TaskSchedulerConfig{
    Strategy:          strategy,
    StateManager:      stateManager,
    CapabilityMatcher: capabilityMatcher,
    TaskRepo:          taskRepo,
    TaskQueue:         taskQueue,
    TemplateRegistry:  templateRegistry,
    Logger:            logger,
})
```

### Scheduling a Task

```go
task := &domain.Task{
    ID:         "task-123",
    UserID:     "user-456",
    TemplateID: "data-processing",
    Status:     domain.TaskStatusPending,
    Parameters: domain.JSONB{
        "input": "data.csv",
    },
    Priority: 5,
}

result, err := scheduler.Schedule(ctx, task)
if err != nil {
    log.Fatal(err)
}

fmt.Printf("Task: %s, Status: %s, Workers: %v\n",
    result.TaskID, result.Status, result.AssignedWorkers)
```

### Changing Strategy at Runtime

```go
// Switch to load balancing strategy
newStrategy := service.NewLoadBalancingStrategy(stateManager, logger)
err := scheduler.SetStrategy(newStrategy)
```

### Starting Background Processing

```go
// Start consuming tasks from queue
go func() {
    if err := scheduler.Start(ctx); err != nil {
        logger.Error("Scheduler stopped", zap.Error(err))
    }
}()

// Stop when done
defer scheduler.Stop()
```

## Scheduling Flow

1. **Task Submission**: Task is submitted to the scheduler
2. **Template Lookup**: Retrieve task template for requirements
3. **Worker Discovery**: Get idle workers from state manager
4. **Capability Matching**: Filter workers by required capabilities
5. **Worker Selection**: Apply scheduling strategy to select workers
6. **State Updates**: Update task status and worker states
7. **Queueing**: If no workers available, enqueue for later processing

## Configuration

### Task Template

Define task requirements and behavior:

```go
template := &domain.TaskTemplate{
    TemplateID:       "ml-training",
    Name:             "ML Model Training",
    RequiredTags:     []string{"python", "ml", "gpu"},
    WorkerRedundancy: 2,  // Assign to 2 workers
    ErrorHandling:    domain.ErrorHandlingRetry,
    Timeout:          7200, // 2 hours
}
```

### Kafka Configuration

```yaml
kafka:
  brokers:
    - localhost:9092
  topic: task-queue
```

## Error Handling

The scheduler handles various error scenarios:

- **No Workers Available**: Task is queued for later processing
- **No Matching Capabilities**: Task is queued until suitable workers register
- **Worker Disconnection**: Task can be reassigned based on error handling strategy
- **Template Not Found**: Returns error immediately

## Performance Considerations

1. **Worker State Caching**: Redis caches worker states for fast lookups
2. **Kafka Partitioning**: Tasks are partitioned by task ID for parallel processing
3. **Strategy Selection**: Choose strategy based on workload characteristics
4. **Horizontal Scaling**: Multiple scheduler instances can consume from Kafka

## Testing

Run tests:
```bash
go test ./internal/service -v -run "TestTaskScheduler|TestSchedulingStrategy"
```

## Requirements Satisfied

This implementation satisfies the following requirements from the specification:

- **6.1**: Uses capability matcher to identify suitable workers
- **6.2**: Implements multiple scheduling algorithms (round-robin, load-balancing, priority-based)
- **6.5**: Tasks are queued when no workers are available
- **15.1**: Defines standard scheduler interface
- **15.2**: Supports multiple scheduling algorithm implementations
- **15.3**: Provides configuration interface for strategy selection
- **15.4**: Allows runtime strategy switching
- **15.5**: Considers worker state and capability matching in scheduling decisions

## Future Enhancements

- Add more sophisticated scoring algorithms
- Implement worker affinity/anti-affinity rules
- Support for task preemption based on priority
- Advanced queue management (priority queues, dead letter queues)
- Metrics and monitoring integration
