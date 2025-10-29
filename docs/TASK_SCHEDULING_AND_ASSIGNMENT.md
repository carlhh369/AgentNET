# Task Scheduling and Assignment System

## Overview

The task scheduling and assignment system is responsible for intelligently distributing tasks to workers in the decentralized agent network. It implements a complete flow from task submission to worker assignment via WebSocket.

## Architecture

```
┌─────────────┐
│   Client    │
└──────┬──────┘
       │ Submit Task
       ▼
┌─────────────────────┐
│ Task Submission     │
│ Service             │
└──────┬──────────────┘
       │ Enqueue to Kafka
       ▼
┌─────────────────────┐
│   Kafka Queue       │
│  (task-queue)       │
└──────┬──────────────┘
       │ Consume
       ▼
┌─────────────────────┐
│  Task Scheduler     │
│  - Capability Match │
│  - Worker Selection │
│  - State Update     │
└──────┬──────────────┘
       │ Assign
       ▼
┌─────────────────────┐
│ Task Assignment     │
│ Service             │
└──────┬──────────────┘
       │ WebSocket
       ▼
┌─────────────────────┐
│    Workers          │
└─────────────────────┘
```

## Components

### 1. Task Scheduler

**Location**: `internal/service/task_scheduler.go`

**Responsibilities**:
- Consume tasks from Kafka queue
- Match worker capabilities with task requirements
- Select optimal workers using scheduling strategies
- Update task and worker states
- Coordinate task assignment

**Key Methods**:
- `Schedule(ctx, task)` - Schedules a single task
- `Start(ctx)` - Starts the Kafka consumer loop
- `Stop()` - Stops the scheduler gracefully

### 2. Task Assignment Service

**Location**: `internal/service/task_assignment_service.go`

**Responsibilities**:
- Send tasks to workers via WebSocket
- Handle assignment failures
- Update task status to RUNNING

**Key Methods**:
- `AssignTaskToWorkers(ctx, task, workerIDs)` - Assigns task to multiple workers
- `SendTaskToWorker(ctx, workerID, task)` - Sends task to a single worker

### 3. Capability Matcher

**Location**: `internal/service/capability_matcher.go`

**Responsibilities**:
- Match worker capabilities with task requirements
- Support multiple matching strategies (tag-based, LLM-based)
- Calculate match scores

**Implementations**:
- `TagBasedMatcher` - Matches based on capability tags
- `LLMBasedMatcher` - Uses LLM for semantic matching

### 4. Scheduling Strategies

**Location**: `internal/service/scheduling_strategy.go`

**Responsibilities**:
- Select optimal workers from matched candidates
- Implement different selection algorithms

**Implementations**:
- `RoundRobinStrategy` - Distributes tasks evenly
- `LoadBalancingStrategy` - Considers worker load
- `PriorityBasedStrategy` - Prioritizes based on task priority

### 5. Worker State Manager

**Location**: `internal/service/worker_state_manager.go`

**Responsibilities**:
- Track worker states (idle, busy, offline)
- Cache worker information in Redis
- Provide fast worker lookups

### 6. Worker Connection Manager

**Location**: `internal/service/worker_connection_manager.go`

**Responsibilities**:
- Manage WebSocket connections
- Send messages to workers
- Monitor connection health

### 7. Task Queue

**Location**: `internal/service/task_queue.go`

**Responsibilities**:
- Enqueue tasks to Kafka
- Dequeue tasks for processing
- Handle serialization/deserialization

## Task Scheduling Flow

### Step-by-Step Process

1. **Task Submission**
   ```
   Client → Task Submission Service → Kafka Queue
   ```
   - Client submits task via HTTP API
   - Task is validated and saved to database
   - Task is enqueued to Kafka for async processing
   - Task ID is returned immediately to client

2. **Task Consumption**
   ```
   Kafka Queue → Task Scheduler (Consumer)
   ```
   - Scheduler consumes task from Kafka
   - Task is deserialized from JSON
   - TaskHandler is invoked

3. **Capability Matching**
   ```
   Task Scheduler → Capability Matcher → Worker State Manager
   ```
   - Get task template to determine requirements
   - Fetch idle workers from state manager
   - Match each worker's capabilities against requirements
   - Filter workers that don't match

4. **Worker Selection**
   ```
   Task Scheduler → Scheduling Strategy
   ```
   - Pass matched workers to scheduling strategy
   - Strategy selects N workers (based on WorkerRedundancy)
   - Selection considers load, priority, etc.

5. **State Updates**
   ```
   Task Scheduler → Task Repository + Worker State Manager
   ```
   - Update task with assigned workers
   - Update task status to SCHEDULED
   - Update worker states to BUSY

6. **Task Assignment**
   ```
   Task Scheduler → Task Assignment Service → Worker Connection Manager
   ```
   - Assignment service sends task to each worker
   - Message sent via WebSocket connection
   - Task status updated to RUNNING

7. **Worker Execution**
   ```
   Worker receives task and begins execution
   ```
   - Worker receives TaskAssignmentMessage
   - Worker executes task based on template
   - Worker reports progress and results

## Worker Redundancy

When a task template specifies `WorkerRedundancy > 1`, the system assigns the task to multiple workers simultaneously.

### Benefits

1. **Fault Tolerance**: If one worker fails, others can complete the task
2. **Result Validation**: Multiple results can be compared for accuracy
3. **Load Distribution**: Work is spread across the network

### Implementation

```go
template := &TaskTemplate{
    TemplateID:       "critical-task",
    WorkerRedundancy: 3, // Assign to 3 workers
    // ...
}
```

The scheduler will:
1. Find all workers matching requirements
2. Select 3 workers using the scheduling strategy
3. Send the task to all 3 workers
4. Collect results from all 3 workers
5. Aggregate results (handled by ResultAggregator)

## Scheduling Strategies

### Round Robin

Distributes tasks evenly across workers in a circular fashion.

**Use Case**: Fair distribution when all workers are equal

```go
strategy := NewRoundRobinStrategy()
scheduler.SetStrategy(strategy)
```

### Load Balancing

Selects workers with the lowest current load.

**Use Case**: Optimize resource utilization

```go
strategy := NewLoadBalancingStrategy()
scheduler.SetStrategy(strategy)
```

### Priority Based

Assigns high-priority tasks to best-performing workers.

**Use Case**: Ensure critical tasks get best resources

```go
strategy := NewPriorityBasedStrategy()
scheduler.SetStrategy(strategy)
```

## Capability Matching

### Tag-Based Matching

Matches workers based on capability tags.

**Example**:
```go
// Task requires these tags
taskRequirements := &TaskRequirements{
    RequiredTags: []string{"python", "data-processing"},
}

// Worker has these capabilities
workerCapabilities := &WorkerCapabilities{
    Tags: []string{"python", "data-processing", "machine-learning"},
}

// Result: Matched (worker has all required tags)
```

### LLM-Based Matching

Uses large language models for semantic matching.

**Example**:
```go
// Task requires natural language description
taskRequirements := &TaskRequirements{
    RequiredTags: []string{"analyze customer sentiment from reviews"},
}

// Worker capabilities described in natural language
workerCapabilities := &WorkerCapabilities{
    Description: "I can perform NLP tasks including sentiment analysis",
}

// LLM determines if worker can handle the task
```

## Message Format

### Task Assignment Message

Sent to workers via WebSocket:

```json
{
  "type": "task_assignment",
  "task_id": "task-001",
  "template_id": "data-processing",
  "parameters": {
    "input_file": "data.csv",
    "output_file": "result.json"
  },
  "timeout": 3600,
  "assigned_at": "2025-10-28T10:30:00Z"
}
```

## Error Handling

### No Available Workers

If no workers are available:
- Task remains in Kafka queue
- Scheduler will retry when workers become available
- Task status remains PENDING

### Capability Mismatch

If no workers match requirements:
- Task is queued for later retry
- Admin is notified (via logs)
- Task can be reassigned with different requirements

### Assignment Failure

If WebSocket send fails:
- Task status remains SCHEDULED
- Can be retried by monitoring system
- Worker state is updated to reflect failure

### Partial Assignment Failure

If some workers receive task but others fail:
- Task proceeds with successful workers
- Failed workers are logged
- Task may have reduced redundancy

## Configuration

### Kafka Configuration

```yaml
kafka:
  brokers:
    - localhost:9092
  topic: task-queue
  consumer_group: task-scheduler
```

### Scheduler Configuration

```go
scheduler, err := NewTaskScheduler(TaskSchedulerConfig{
    Strategy:          NewLoadBalancingStrategy(),
    StateManager:      stateManager,
    CapabilityMatcher: capabilityMatcher,
    TaskRepo:          taskRepo,
    TaskQueue:         taskQueue,
    TemplateRegistry:  templateRegistry,
    AssignmentService: assignmentService,
    Logger:            logger,
})
```

## Monitoring

### Key Metrics

1. **Task Throughput**
   - Tasks scheduled per second
   - Tasks assigned per second

2. **Queue Depth**
   - Number of tasks waiting in Kafka
   - Average wait time

3. **Worker Utilization**
   - Percentage of workers busy
   - Average tasks per worker

4. **Assignment Success Rate**
   - Successful assignments / total attempts
   - Failed assignment reasons

5. **Matching Performance**
   - Time to match workers
   - Match success rate

### Logging

The system logs key events:
- Task scheduling attempts
- Worker selection decisions
- Assignment successes/failures
- State transitions

## Scaling

### Horizontal Scaling

Multiple scheduler instances can run simultaneously:
- Each instance consumes from the same Kafka topic
- Kafka consumer group ensures each task is processed once
- Load is automatically distributed

### Vertical Scaling

Single scheduler can handle high throughput:
- Async processing via Kafka
- Redis caching for fast lookups
- Efficient worker selection algorithms

## Best Practices

1. **Task Templates**: Define clear capability requirements
2. **Worker Redundancy**: Use redundancy for critical tasks
3. **Monitoring**: Track queue depth and assignment rates
4. **Error Handling**: Implement retry logic for transient failures
5. **Capacity Planning**: Monitor worker availability trends

## Related Documentation

- [Task Template System](TASK_TEMPLATE_SYSTEM.md)
- [Worker State Management](WORKER_STATE_MANAGEMENT.md)
- [Worker Registration API](WORKER_REGISTRATION_API.md)
- [Task Submission Service](TASK_SUBMISSION_SERVICE.md)
