package service

import (
	"context"
	"fmt"
	"log"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// ExampleWorkflowEngine demonstrates how to use the workflow engine
func ExampleWorkflowEngine() {
	// This is a demonstration of how to use the workflow engine
	// In a real application, these dependencies would be properly initialized

	var (
		db               *gorm.DB
		taskRepo         domain.TaskRepository
		templateRegistry TaskTemplateRegistry
		taskScheduler    TaskScheduler
		logger           *zap.Logger
	)

	// Create workflow engine
	engine, err := NewWorkflowEngine(WorkflowEngineConfig{
		DB:               db,
		TaskRepo:         taskRepo,
		TemplateRegistry: templateRegistry,
		TaskScheduler:    taskScheduler,
		Logger:           logger,
	})
	if err != nil {
		log.Fatalf("Failed to create workflow engine: %v", err)
	}

	ctx := context.Background()

	// Example 1: Start a workflow
	workflowTask := &domain.Task{
		ID:         uuid.New().String(),
		UserID:     "user-123",
		TemplateID: "data-processing-workflow",
		Status:     domain.TaskStatusPending,
		Parameters: domain.JSONB{
			"input_file": "data.csv",
			"output_dir": "/results",
		},
	}

	if err := engine.StartWorkflow(ctx, workflowTask); err != nil {
		log.Fatalf("Failed to start workflow: %v", err)
	}

	fmt.Printf("Workflow started: %s\n", workflowTask.ID)

	// Example 2: Handle subtask completion
	subtaskID := "subtask-456"
	result := domain.JSONB{
		"status":  "success",
		"records": 1000,
		"output":  "/results/processed.csv",
	}

	if err := engine.OnSubtaskComplete(ctx, subtaskID, result); err != nil {
		log.Fatalf("Failed to handle subtask completion: %v", err)
	}

	fmt.Printf("Subtask completed: %s\n", subtaskID)

	// Example 3: Get workflow status
	status, err := engine.GetWorkflowStatus(ctx, workflowTask.ID)
	if err != nil {
		log.Fatalf("Failed to get workflow status: %v", err)
	}

	fmt.Printf("Workflow Status:\n")
	fmt.Printf("  Overall: %s\n", status.OverallStatus)
	fmt.Printf("  Completed: %d subtasks\n", len(status.CompletedSubtasks))
	fmt.Printf("  Running: %d subtasks\n", len(status.RunningSubtasks))
	fmt.Printf("  Pending: %d subtasks\n", len(status.PendingSubtasks))
	fmt.Printf("  Failed: %d subtasks\n", len(status.FailedSubtasks))
}

// ExampleWorkflowTemplate demonstrates how to define a workflow template
func ExampleWorkflowTemplate() {
	// Define a data processing workflow with multiple steps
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
					SubtaskID:    "aggregate",
					TemplateID:   "data-aggregation",
					RequiredTags: []string{"aggregation"},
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
					SubtaskID: "aggregate",
					DependsOn: []string{"transform"},
				},
				{
					SubtaskID: "export",
					DependsOn: []string{"aggregate"},
				},
			},
		},
	}

	// Validate the template
	if err := template.Validate(); err != nil {
		log.Fatalf("Invalid template: %v", err)
	}

	fmt.Printf("Workflow template defined: %s\n", template.Name)
	fmt.Printf("  Subtasks: %d\n", len(template.Workflow.Subtasks))
	fmt.Printf("  Dependencies: %d\n", len(template.Workflow.Dependencies))
}

// ExampleComplexWorkflow demonstrates a more complex workflow with parallel execution
func ExampleComplexWorkflow() {
	// Define a machine learning workflow with parallel data processing
	template := &domain.TaskTemplate{
		TemplateID:       "ml-training-workflow",
		Name:             "Machine Learning Training Workflow",
		RequiredTags:     []string{"ml", "training"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingReassign,
		Timeout:          7200,
		Workflow: &domain.WorkflowDefinition{
			Subtasks: []domain.SubtaskDefinition{
				{
					SubtaskID:    "load-data",
					TemplateID:   "data-loader",
					RequiredTags: []string{"data-loading"},
				},
				{
					SubtaskID:    "preprocess-features",
					TemplateID:   "feature-preprocessing",
					RequiredTags: []string{"preprocessing"},
				},
				{
					SubtaskID:    "preprocess-labels",
					TemplateID:   "label-preprocessing",
					RequiredTags: []string{"preprocessing"},
				},
				{
					SubtaskID:    "train-model",
					TemplateID:   "model-training",
					RequiredTags: []string{"training", "gpu"},
				},
				{
					SubtaskID:    "evaluate-model",
					TemplateID:   "model-evaluation",
					RequiredTags: []string{"evaluation"},
				},
				{
					SubtaskID:    "save-model",
					TemplateID:   "model-persistence",
					RequiredTags: []string{"storage"},
				},
			},
			Dependencies: []domain.TaskDependency{
				{
					SubtaskID: "preprocess-features",
					DependsOn: []string{"load-data"},
				},
				{
					SubtaskID: "preprocess-labels",
					DependsOn: []string{"load-data"},
				},
				{
					SubtaskID: "train-model",
					DependsOn: []string{"preprocess-features", "preprocess-labels"},
				},
				{
					SubtaskID: "evaluate-model",
					DependsOn: []string{"train-model"},
				},
				{
					SubtaskID: "save-model",
					DependsOn: []string{"evaluate-model"},
				},
			},
		},
	}

	fmt.Printf("Complex workflow template: %s\n", template.Name)
	fmt.Printf("  This workflow demonstrates parallel execution:\n")
	fmt.Printf("  - 'preprocess-features' and 'preprocess-labels' run in parallel after 'load-data'\n")
	fmt.Printf("  - 'train-model' waits for both preprocessing tasks to complete\n")
	fmt.Printf("  - Evaluation and saving happen sequentially after training\n")
}
