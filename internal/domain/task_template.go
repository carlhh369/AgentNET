package domain

// TaskTemplate defines the configuration and execution rules for a task
type TaskTemplate struct {
	TemplateID       string                `json:"template_id"`
	Name             string                `json:"name"`
	RequiredTags     []string              `json:"required_tags"`
	WorkerRedundancy int                   `json:"worker_redundancy"`
	Workflow         *WorkflowDefinition   `json:"workflow,omitempty"`
	ErrorHandling    ErrorHandlingStrategy `json:"error_handling"`
	Timeout          int                   `json:"timeout"` // in seconds
}

// WorkflowDefinition defines a workflow with multiple subtasks
type WorkflowDefinition struct {
	Subtasks     []SubtaskDefinition `json:"subtasks"`
	Dependencies []TaskDependency    `json:"dependencies"`
}

// SubtaskDefinition defines a subtask within a workflow
type SubtaskDefinition struct {
	SubtaskID    string   `json:"subtask_id"`
	TemplateID   string   `json:"template_id"`
	RequiredTags []string `json:"required_tags"`
}

// TaskDependency defines dependencies between subtasks
type TaskDependency struct {
	SubtaskID string   `json:"subtask_id"`
	DependsOn []string `json:"depends_on"`
}

// Validate validates the task template
func (t *TaskTemplate) Validate() error {
	if t.TemplateID == "" {
		return ErrInvalidTemplateID
	}
	if t.Name == "" {
		return ErrInvalidTemplateName
	}
	if t.WorkerRedundancy < 1 {
		return ErrInvalidWorkerRedundancy
	}
	if t.Timeout <= 0 {
		return ErrInvalidTimeout
	}
	
	// Validate error handling strategy
	switch t.ErrorHandling {
	case ErrorHandlingRetry, ErrorHandlingFailFast, ErrorHandlingReassign:
		// Valid
	default:
		return ErrInvalidErrorHandling
	}
	
	// Validate workflow if present
	if t.Workflow != nil {
		if err := t.Workflow.Validate(); err != nil {
			return err
		}
	}
	
	return nil
}

// Validate validates the workflow definition
func (w *WorkflowDefinition) Validate() error {
	if len(w.Subtasks) == 0 {
		return ErrEmptyWorkflow
	}
	
	// Create a map of subtask IDs for validation
	subtaskIDs := make(map[string]bool)
	for _, subtask := range w.Subtasks {
		if subtask.SubtaskID == "" {
			return ErrInvalidSubtaskID
		}
		if subtask.TemplateID == "" {
			return ErrInvalidTemplateID
		}
		subtaskIDs[subtask.SubtaskID] = true
	}
	
	// Validate dependencies
	for _, dep := range w.Dependencies {
		if !subtaskIDs[dep.SubtaskID] {
			return ErrInvalidDependency
		}
		for _, dependsOn := range dep.DependsOn {
			if !subtaskIDs[dependsOn] {
				return ErrInvalidDependency
			}
		}
	}
	
	return nil
}

// IsWorkflow returns true if the template defines a workflow
func (t *TaskTemplate) IsWorkflow() bool {
	return t.Workflow != nil && len(t.Workflow.Subtasks) > 0
}

// GetSubtaskDependencies returns the dependencies for a given subtask
func (w *WorkflowDefinition) GetSubtaskDependencies(subtaskID string) []string {
	for _, dep := range w.Dependencies {
		if dep.SubtaskID == subtaskID {
			return dep.DependsOn
		}
	}
	return []string{}
}

// HasDependencies returns true if the subtask has dependencies
func (w *WorkflowDefinition) HasDependencies(subtaskID string) bool {
	deps := w.GetSubtaskDependencies(subtaskID)
	return len(deps) > 0
}
