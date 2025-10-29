package service

import (
	"fmt"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
)

// ExampleUsage demonstrates how to use the task template system
func ExampleUsage() {
	// Create a new registry
	registry := NewTaskTemplateRegistry()

	// Register default templates
	if err := RegisterDefaultTemplates(registry); err != nil {
		fmt.Printf("Error registering default templates: %v\n", err)
		return
	}

	// Example 1: Register a simple custom template
	simpleTemplate := CreateCustomTemplate(
		"image-processing",
		"Image Processing Task",
		[]string{"image-processing", "opencv"},
		1,
		domain.ErrorHandlingRetry,
		900, // 15 minutes
	)

	if err := registry.Register(simpleTemplate); err != nil {
		fmt.Printf("Error registering template: %v\n", err)
		return
	}

	// Example 2: Register a workflow template
	workflowTemplate := CreateWorkflowTemplate(
		"video-processing-workflow",
		"Video Processing Workflow",
		[]string{"video", "workflow"},
		domain.ErrorHandlingReassign,
		7200, // 2 hours
		[]domain.SubtaskDefinition{
			{
				SubtaskID:    "download-video",
				TemplateID:   "video-download",
				RequiredTags: []string{"download", "video"},
			},
			{
				SubtaskID:    "extract-frames",
				TemplateID:   "frame-extraction",
				RequiredTags: []string{"video-processing", "ffmpeg"},
			},
			{
				SubtaskID:    "process-frames",
				TemplateID:   "frame-processing",
				RequiredTags: []string{"image-processing", "ml"},
			},
			{
				SubtaskID:    "encode-video",
				TemplateID:   "video-encoding",
				RequiredTags: []string{"video-processing", "encoding"},
			},
		},
		[]domain.TaskDependency{
			{
				SubtaskID: "extract-frames",
				DependsOn: []string{"download-video"},
			},
			{
				SubtaskID: "process-frames",
				DependsOn: []string{"extract-frames"},
			},
			{
				SubtaskID: "encode-video",
				DependsOn: []string{"process-frames"},
			},
		},
	)

	if err := registry.Register(workflowTemplate); err != nil {
		fmt.Printf("Error registering workflow template: %v\n", err)
		return
	}

	// Example 3: Retrieve and use a template
	template, err := registry.Get("data-processing")
	if err != nil {
		fmt.Printf("Error getting template: %v\n", err)
		return
	}

	fmt.Printf("Template: %s\n", template.Name)
	fmt.Printf("Required Tags: %v\n", template.RequiredTags)
	fmt.Printf("Worker Redundancy: %d\n", template.WorkerRedundancy)
	fmt.Printf("Error Handling: %s\n", template.ErrorHandling)
	fmt.Printf("Timeout: %d seconds\n", template.Timeout)

	// Example 4: Check if template is a workflow
	if template.IsWorkflow() {
		fmt.Println("This is a workflow template")
		fmt.Printf("Number of subtasks: %d\n", len(template.Workflow.Subtasks))
	} else {
		fmt.Println("This is a simple task template")
	}

	// Example 5: List all templates
	allTemplates := registry.List()
	fmt.Printf("\nTotal registered templates: %d\n", len(allTemplates))
	for _, t := range allTemplates {
		fmt.Printf("- %s (%s)\n", t.Name, t.TemplateID)
	}

	// Example 6: Check workflow dependencies
	workflowTpl, _ := registry.Get("data-analysis-workflow")
	if workflowTpl.IsWorkflow() {
		for _, subtask := range workflowTpl.Workflow.Subtasks {
			deps := workflowTpl.Workflow.GetSubtaskDependencies(subtask.SubtaskID)
			if len(deps) > 0 {
				fmt.Printf("Subtask '%s' depends on: %v\n", subtask.SubtaskID, deps)
			} else {
				fmt.Printf("Subtask '%s' has no dependencies\n", subtask.SubtaskID)
			}
		}
	}
}

// ExampleCreateComplexWorkflow demonstrates creating a complex workflow
func ExampleCreateComplexWorkflow() *domain.TaskTemplate {
	// Create a complex ETL (Extract, Transform, Load) workflow
	return &domain.TaskTemplate{
		TemplateID:       "etl-workflow",
		Name:             "ETL Workflow",
		RequiredTags:     []string{"etl", "data-pipeline"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          10800, // 3 hours
		Workflow: &domain.WorkflowDefinition{
			Subtasks: []domain.SubtaskDefinition{
				{
					SubtaskID:    "extract-source-a",
					TemplateID:   "data-extraction",
					RequiredTags: []string{"extraction", "database"},
				},
				{
					SubtaskID:    "extract-source-b",
					TemplateID:   "data-extraction",
					RequiredTags: []string{"extraction", "api"},
				},
				{
					SubtaskID:    "validate-data",
					TemplateID:   "data-validation",
					RequiredTags: []string{"validation", "data-quality"},
				},
				{
					SubtaskID:    "transform-data",
					TemplateID:   "data-transformation",
					RequiredTags: []string{"transformation", "spark"},
				},
				{
					SubtaskID:    "load-warehouse",
					TemplateID:   "data-loading",
					RequiredTags: []string{"loading", "warehouse"},
				},
				{
					SubtaskID:    "update-metadata",
					TemplateID:   "metadata-update",
					RequiredTags: []string{"metadata", "catalog"},
				},
			},
			Dependencies: []domain.TaskDependency{
				{
					SubtaskID: "validate-data",
					DependsOn: []string{"extract-source-a", "extract-source-b"},
				},
				{
					SubtaskID: "transform-data",
					DependsOn: []string{"validate-data"},
				},
				{
					SubtaskID: "load-warehouse",
					DependsOn: []string{"transform-data"},
				},
				{
					SubtaskID: "update-metadata",
					DependsOn: []string{"load-warehouse"},
				},
			},
		},
	}
}
