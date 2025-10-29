# Task Template System

## Overview

The Task Template System provides a flexible and extensible way to define task configurations and execution rules in the Orchestrator. Templates can define simple tasks or complex workflows with multiple subtasks and dependencies.

## Core Components

### 1. TaskTemplate

The main structure that defines a task's configuration:

```go
type TaskTemplate struct {
    TemplateID       string                // Unique identifier
    Name             string                // Human-readable name
    RequiredTags     []string              // Required worker capabilities
    WorkerRedundancy int                   // Number of workers to assign
    Workflow         *WorkflowDefinition   // Optional workflow definition
    ErrorHandling    ErrorHandlingStrategy // Error handling strategy
    Timeout          int                   // Timeout in seconds
}
```

### 2. WorkflowDefinition

Defines a workflow with multiple subtasks:

```go
type WorkflowDefinition struct {
    Subtasks     []SubtaskDefinition // List of subtasks
    Dependencies []TaskDependency    // Dependencies between subtasks
}
```

### 3. SubtaskDefinition

Defines a subtask within a workflow:

```go
type SubtaskDefinition struct {
    SubtaskID    string   // Unique subtask identifier
    TemplateID   string   // Template to use for this subtask
    RequiredTags []string // Required worker capabilities
}
```

### 4. TaskDependency

Defines dependencies between subtasks:

```go
type TaskDependency struct {
    SubtaskID string   // The subtask that has dependencies
    DependsOn []string // List of subtask IDs it depends on
}
```

### 5. ErrorHandlingStrategy

Defines how errors should be handled:

- `ErrorHandlingRetry`: Retry the task up to 3 times
- `ErrorHandlingFailFast`: Fail immediately without retry
- `ErrorHandlingReassign`: Reassign to a different worker

## TaskTemplateRegistry

The registry manages all task templates in memory:

```go
type TaskTemplateRegistry interface {
    Register(template *TaskTemplate) error
    Get(templateID string) (*TaskTemplate, error)
    List() []*TaskTemplate
    Exists(templateID string) bool
    Unregister(templateID string) error
}
```

## Usage Examples

### Creating a Simple Task Template

```go
template := &domain.TaskTemplate{
    TemplateID:       "image-resize",
    Name:             "Image Resize Task",
    RequiredTags:     []string{"image-processing"},
    WorkerRedundancy: 1,
    ErrorHandling:    domain.ErrorHandlingRetry,
    Timeout:          300, // 5 minutes
}
```

### Creating a Workflow Template

```go
template := &domain.TaskTemplate{
    TemplateID:       "data-pipeline",
    Name:             "Data Pipeline Workflow",
    RequiredTags:     []string{"data-pipeline"},
    WorkerRedundancy: 1,
    ErrorHandling:    domain.ErrorHandlingRetry,
    Timeout:          3600, // 1 hour
    Workflow: &domain.WorkflowDefinition{
        Subtasks: []domain.SubtaskDefinition{
            {
                SubtaskID:    "fetch",
                TemplateID:   "data-fetch",
                RequiredTags: []string{"api", "fetch"},
            },
            {
                SubtaskID:    "process",
                TemplateID:   "data-process",
                RequiredTags: []string{"processing"},
            },
            {
                SubtaskID:    "store",
                TemplateID:   "data-store",
                RequiredTags: []string{"database"},
            },
        },
        Dependencies: []domain.TaskDependency{
            {
                SubtaskID: "process",
                DependsOn: []string{"fetch"},
            },
            {
                SubtaskID: "store",
                DependsOn: []string{"process"},
            },
        },
    },
}
```

### Registering Templates

```go
// Create registry
registry := service.NewTaskTemplateRegistry()

// Register default templates
if err := service.RegisterDefaultTemplates(registry); err != nil {
    log.Fatal(err)
}

// Register custom template
customTemplate := service.CreateCustomTemplate(
    "my-task",
    "My Custom Task",
    []string{"custom"},
    1,
    domain.ErrorHandlingRetry,
    600,
)

if err := registry.Register(customTemplate); err != nil {
    log.Fatal(err)
}
```

### Using Templates

```go
// Get a template
template, err := registry.Get("data-processing")
if err != nil {
    log.Fatal(err)
}

// Check if it's a workflow
if template.IsWorkflow() {
    fmt.Println("This is a workflow with", len(template.Workflow.Subtasks), "subtasks")
}

// Get subtask dependencies
if template.IsWorkflow() {
    deps := template.Workflow.GetSubtaskDependencies("process")
    fmt.Println("Dependencies:", deps)
}
```

## Default Templates

The system comes with several pre-defined templates:

1. **simple-task**: Basic task with retry error handling
2. **data-processing**: Data processing with 2-worker redundancy
3. **ml-inference**: Machine learning inference with fail-fast
4. **data-analysis-workflow**: Complete workflow with 4 subtasks

## Validation

Templates are automatically validated when registered:

- Template ID and name must not be empty
- Worker redundancy must be at least 1
- Timeout must be greater than 0
- Error handling strategy must be valid
- Workflow subtasks must have valid IDs
- Dependencies must reference existing subtasks

## Integration with Task Creation

When creating a task, the template is used to:

1. Set required worker capabilities (tags)
2. Determine worker redundancy
3. Configure error handling strategy
4. Set task timeout
5. Create subtasks if it's a workflow
6. Establish subtask dependencies

## Best Practices

1. **Use descriptive template IDs**: Use kebab-case like "data-processing-v2"
2. **Set appropriate timeouts**: Consider the actual execution time needed
3. **Choose the right error handling**: 
   - Use `Retry` for transient failures
   - Use `FailFast` for validation errors
   - Use `Reassign` for worker-specific issues
4. **Define clear dependencies**: Ensure workflow dependencies form a DAG (no cycles)
5. **Use worker redundancy wisely**: Only use >1 for critical tasks that need verification
6. **Tag appropriately**: Use specific tags to match the right workers

## Future Enhancements

- Template versioning
- Template persistence (database storage)
- Template inheritance
- Dynamic template loading from configuration files
- Template validation rules engine
- Template metrics and usage tracking
