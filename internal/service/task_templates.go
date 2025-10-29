package service

import (
	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
)

// RegisterDefaultTemplates registers the default task templates
func RegisterDefaultTemplates(registry TaskTemplateRegistry) error {
	templates := []*domain.TaskTemplate{
		createSimpleTaskTemplate(),
		createDataProcessingTemplate(),
		createMLInferenceTemplate(),
		createWorkflowTemplate(),
	}

	for _, template := range templates {
		if err := registry.Register(template); err != nil {
			return err
		}
	}

	return nil
}

// createSimpleTaskTemplate creates a simple task template
func createSimpleTaskTemplate() *domain.TaskTemplate {
	return &domain.TaskTemplate{
		TemplateID:       "simple-task",
		Name:             "Simple Task",
		RequiredTags:     []string{"general"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300, // 5 minutes
	}
}

// createDataProcessingTemplate creates a data processing task template
func createDataProcessingTemplate() *domain.TaskTemplate {
	return &domain.TaskTemplate{
		TemplateID:       "data-processing",
		Name:             "Data Processing Task",
		RequiredTags:     []string{"data-processing", "python"},
		WorkerRedundancy: 2, // Use 2 workers for redundancy
		ErrorHandling:    domain.ErrorHandlingReassign,
		Timeout:          1800, // 30 minutes
	}
}

// createMLInferenceTemplate creates a machine learning inference template
func createMLInferenceTemplate() *domain.TaskTemplate {
	return &domain.TaskTemplate{
		TemplateID:       "ml-inference",
		Name:             "ML Inference Task",
		RequiredTags:     []string{"ml", "inference", "gpu"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingFailFast,
		Timeout:          600, // 10 minutes
	}
}

// createWorkflowTemplate creates a workflow task template with multiple subtasks
func createWorkflowTemplate() *domain.TaskTemplate {
	return &domain.TaskTemplate{
		TemplateID:       "data-analysis-workflow",
		Name:             "Data Analysis Workflow",
		RequiredTags:     []string{"workflow"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          3600, // 1 hour
		Workflow: &domain.WorkflowDefinition{
			Subtasks: []domain.SubtaskDefinition{
				{
					SubtaskID:    "fetch-data",
					TemplateID:   "data-fetching",
					RequiredTags: []string{"data-fetching", "api"},
				},
				{
					SubtaskID:    "clean-data",
					TemplateID:   "data-cleaning",
					RequiredTags: []string{"data-processing", "cleaning"},
				},
				{
					SubtaskID:    "analyze-data",
					TemplateID:   "data-analysis",
					RequiredTags: []string{"data-analysis", "statistics"},
				},
				{
					SubtaskID:    "generate-report",
					TemplateID:   "report-generation",
					RequiredTags: []string{"reporting", "visualization"},
				},
			},
			Dependencies: []domain.TaskDependency{
				{
					SubtaskID: "clean-data",
					DependsOn: []string{"fetch-data"},
				},
				{
					SubtaskID: "analyze-data",
					DependsOn: []string{"clean-data"},
				},
				{
					SubtaskID: "generate-report",
					DependsOn: []string{"analyze-data"},
				},
			},
		},
	}
}

// CreateCustomTemplate is a helper function to create custom templates
func CreateCustomTemplate(
	templateID string,
	name string,
	requiredTags []string,
	workerRedundancy int,
	errorHandling domain.ErrorHandlingStrategy,
	timeout int,
) *domain.TaskTemplate {
	return &domain.TaskTemplate{
		TemplateID:       templateID,
		Name:             name,
		RequiredTags:     requiredTags,
		WorkerRedundancy: workerRedundancy,
		ErrorHandling:    errorHandling,
		Timeout:          timeout,
	}
}

// CreateWorkflowTemplate is a helper function to create workflow templates
func CreateWorkflowTemplate(
	templateID string,
	name string,
	requiredTags []string,
	errorHandling domain.ErrorHandlingStrategy,
	timeout int,
	subtasks []domain.SubtaskDefinition,
	dependencies []domain.TaskDependency,
) *domain.TaskTemplate {
	return &domain.TaskTemplate{
		TemplateID:       templateID,
		Name:             name,
		RequiredTags:     requiredTags,
		WorkerRedundancy: 1,
		ErrorHandling:    errorHandling,
		Timeout:          timeout,
		Workflow: &domain.WorkflowDefinition{
			Subtasks:     subtasks,
			Dependencies: dependencies,
		},
	}
}
