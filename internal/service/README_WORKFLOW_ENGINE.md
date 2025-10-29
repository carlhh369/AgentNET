# Workflow Engine

## Overview

The Workflow Engine manages the execution of complex tasks that consist of multiple subtasks with dependencies. It handles workflow creation, subtask scheduling, dependency resolution, and workflow completion tracking.

## Features

- **Workflow Task Creation**: Automatically generates subtasks from workflow definitions
- **Dependency Management**: Stores and resolves subtask dependencies
- **Automatic Scheduling**: Schedules subtasks when their dependencies are met
- **Progress Tracking**: Monitors the status of all subtasks in a workflow
- **Result Aggregation**: Collects and aggregates results from all subtasks

## Architecture

### Components

1. **WorkflowEngine Interface**: Defines the contract for workflow management
2. **workflowEngine Implementation**: Concrete implementation using GORM and task scheduler
3. **WorkflowStatus**: Represents the current state of a workflow

### Dependencies

- **Database (GORM)**: Stores subtask information and relationships
- **TaskRepository**: Manages task persistence
- **TaskTemplateRegistry**: Provides workflow definitions
- **TaskScheduler**: Schedules individual subtasks for execution

## Usage

### 1. Define a Workflow Template

```go
template := &domain.TaskTemplate{
    TemplateID:       "data-processing-workflow",
    Name:             "Data Processing Workflow",
    RequiredTags:     []string{"data-processing"},
    WorkerRedundancy: 1,
    ErrorHandling:    domain.ErrorHandlingRetry,
    Timeout:          3600,
    Workflow: &domain.WorkflowDefinition{
        Subtasks: []domain.SubtaskDefinition{
            {
                SubtaskID:    "validate",
                TemplateID:   "data-validation",
                RequiredTags: []string{"validation"},
            },
            {
                SubtaskID:    "transform",
                TemplateID:   "data-transformation",
                RequiredTags: []string{"transformation"},
            },
            {
                SubtaskID:    "export",
                TemplateID:   "data-export",
                RequiredTags: []string{"export"},
            },
        },
        Dependencies: []domain.TaskDependency{
            {
                SubtaskID: "transform",
                DependsOn: []string{"validate"},
            },
            {
                SubtaskID: "export",
                DependsOn: []string{"transform"},
            },
        },
    },
}
```

### 2. Create Workflow Engine

```go
engine, err := NewWorkflowEngine(WorkflowEngineConfig{
    DB:               db,
    TaskRepo:         taskRepo,
    TemplateRegistry: templateRegistry,
    TaskScheduler:    taskScheduler,
    Logger:           logger,
})
if err != nil {
    log.Fatal(err)
}
```

### 3. Start a Workflow

```go
workflowTask := &domain.Task{
    ID:         uuid.New().String(),
    UserID:     "user-123",
    TemplateID: "data-processing-workflow",
    Status:     domain.TaskStatusPending,
    Parameters: domain.JSONB{
        "input_file": "data.csv",
    },
}

err := engine.StartWorkflow(ctx, workflowTask)
```

### 4. Handle Subtask Completion

```go
result := domain.JSONB{
    "status": "success",
    "output": "/results/processed.csv",
}

err := engine.OnSubtaskComplete(ctx, subtaskID, result)
```

### 5. Query Workflow Status

```go
status, err := engine.GetWorkflowStatus(ctx, workflowID)

fmt.Printf("Overall Status: %s\n", status.OverallStatus)
fmt.Printf("Completed: %d\n", len(status.CompletedSubtasks))
fmt.Printf("Running: %d\n", len(status.RunningSubtasks))
fmt.Printf("Pending: %d\n", len(status.PendingSubtasks))
fmt.Printf("Failed: %d\n", len(status.FailedSubtasks))
```

## Workflow Execution Flow

```
1. User submits workflow task
   ↓
2. StartWorkflow() is called
   ↓
3. Subtasks are created from workflow definition
   ↓
4. Subtasks with no dependencies are scheduled immediately
   ↓
5. When a subtask completes:
   - OnSubtaskComplete() is called
   - Dependent subtasks are checked
   - If all dependencies met, dependent subtasks are scheduled
   ↓
6. When all subtasks complete:
   - Results are aggregated
   - Workflow status is updated to COMPLETED
```

## Dependency Resolution

The workflow engine uses a dependency graph to determine when subtasks can be scheduled:

- **No Dependencies**: Scheduled immediately when workflow starts
- **Single Dependency**: Scheduled when the dependency completes
- **Multiple Dependencies**: Scheduled when ALL dependencies complete

### Example: Parallel Execution

```
        load-data
           / \
          /   \
    feature  label
    preprocess preprocess
          \   /
           \ /
        train-model
            |
        evaluate
            |
          save
```

In this example:
- `feature-preprocess` and `label-preprocess` run in parallel after `load-data`
- `train-model` waits for both preprocessing tasks
- Evaluation and saving happen sequentially

## Error Handling

### Subtask Failure

When a subtask fails:
1. The subtask status is marked as FAILED
2. Dependent subtasks are NOT scheduled
3. The workflow status is updated to FAILED
4. Error handling strategy from the template is applied

### Workflow Completion States

- **COMPLETED**: All subtasks completed successfully
- **FAILED**: One or more subtasks failed
- **RUNNING**: Some subtasks are still executing
- **PENDING**: Workflow created but not yet started

## Result Aggregation

When a workflow completes, results from all subtasks are aggregated:

```json
{
  "subtask_results": [
    {
      "status": "success",
      "records": 1000
    },
    {
      "status": "success",
      "output": "/results/transformed.csv"
    },
    {
      "status": "success",
      "exported": true
    }
  ]
}
```

## Database Schema

### Subtasks Table

```sql
CREATE TABLE subtasks (
    id VARCHAR(255) PRIMARY KEY,
    parent_task_id VARCHAR(255) NOT NULL,
    template_id VARCHAR(255) NOT NULL,
    status VARCHAR(50) NOT NULL,
    dependencies TEXT[],
    parameters JSONB,
    result JSONB,
    created_at TIMESTAMP,
    updated_at TIMESTAMP,
    completed_at TIMESTAMP,
    FOREIGN KEY (parent_task_id) REFERENCES tasks(id) ON DELETE CASCADE
);
```

## Best Practices

1. **Keep Subtasks Atomic**: Each subtask should be a self-contained unit of work
2. **Minimize Dependencies**: Reduce coupling between subtasks when possible
3. **Use Meaningful IDs**: Use descriptive subtask IDs for easier debugging
4. **Handle Failures Gracefully**: Design workflows to handle partial failures
5. **Monitor Progress**: Regularly check workflow status for long-running workflows
6. **Test Dependency Graphs**: Ensure no circular dependencies exist

## Integration with Task Scheduler

The workflow engine integrates seamlessly with the task scheduler:

1. Each subtask is treated as a regular task
2. Subtasks are scheduled using the same scheduling strategies
3. Worker capability matching applies to each subtask
4. Worker redundancy can be configured per subtask template

## Performance Considerations

- **Database Queries**: Subtask queries are optimized with proper indexing
- **Parallel Execution**: Independent subtasks run in parallel automatically
- **Memory Usage**: Large workflows with many subtasks may require more memory
- **Scheduling Overhead**: Each subtask incurs scheduling overhead

## Monitoring and Debugging

### Logging

The workflow engine logs key events:
- Workflow start
- Subtask creation
- Subtask scheduling
- Dependency resolution
- Workflow completion

### Metrics

Track these metrics for workflow health:
- Average workflow completion time
- Subtask failure rate
- Dependency resolution time
- Number of active workflows

## Future Enhancements

- **Conditional Execution**: Support for conditional subtask execution
- **Dynamic Workflows**: Generate subtasks dynamically based on runtime data
- **Workflow Versioning**: Support for multiple versions of workflow templates
- **Rollback Support**: Ability to rollback completed subtasks
- **Workflow Visualization**: Generate visual representations of workflow execution
