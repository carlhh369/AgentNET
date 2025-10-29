package service

import (
	"testing"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTaskTemplateRegistry_Register(t *testing.T) {
	registry := NewTaskTemplateRegistry()

	template := &domain.TaskTemplate{
		TemplateID:       "test-template",
		Name:             "Test Template",
		RequiredTags:     []string{"test"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300,
	}

	err := registry.Register(template)
	assert.NoError(t, err)

	// Try to register the same template again
	err = registry.Register(template)
	assert.ErrorIs(t, err, domain.ErrTemplateAlreadyExists)
}

func TestTaskTemplateRegistry_Get(t *testing.T) {
	registry := NewTaskTemplateRegistry()

	template := &domain.TaskTemplate{
		TemplateID:       "test-template",
		Name:             "Test Template",
		RequiredTags:     []string{"test"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300,
	}

	err := registry.Register(template)
	require.NoError(t, err)

	// Get existing template
	retrieved, err := registry.Get("test-template")
	assert.NoError(t, err)
	assert.Equal(t, template.TemplateID, retrieved.TemplateID)
	assert.Equal(t, template.Name, retrieved.Name)

	// Get non-existing template
	_, err = registry.Get("non-existing")
	assert.ErrorIs(t, err, domain.ErrTemplateNotFound)
}

func TestTaskTemplateRegistry_List(t *testing.T) {
	registry := NewTaskTemplateRegistry()

	template1 := &domain.TaskTemplate{
		TemplateID:       "template-1",
		Name:             "Template 1",
		RequiredTags:     []string{"test"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300,
	}

	template2 := &domain.TaskTemplate{
		TemplateID:       "template-2",
		Name:             "Template 2",
		RequiredTags:     []string{"test"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300,
	}

	err := registry.Register(template1)
	require.NoError(t, err)

	err = registry.Register(template2)
	require.NoError(t, err)

	templates := registry.List()
	assert.Len(t, templates, 2)
}

func TestTaskTemplateRegistry_Exists(t *testing.T) {
	registry := NewTaskTemplateRegistry()

	template := &domain.TaskTemplate{
		TemplateID:       "test-template",
		Name:             "Test Template",
		RequiredTags:     []string{"test"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300,
	}

	err := registry.Register(template)
	require.NoError(t, err)

	assert.True(t, registry.Exists("test-template"))
	assert.False(t, registry.Exists("non-existing"))
}

func TestTaskTemplateRegistry_Unregister(t *testing.T) {
	registry := NewTaskTemplateRegistry()

	template := &domain.TaskTemplate{
		TemplateID:       "test-template",
		Name:             "Test Template",
		RequiredTags:     []string{"test"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300,
	}

	err := registry.Register(template)
	require.NoError(t, err)

	// Unregister existing template
	err = registry.Unregister("test-template")
	assert.NoError(t, err)
	assert.False(t, registry.Exists("test-template"))

	// Unregister non-existing template
	err = registry.Unregister("non-existing")
	assert.ErrorIs(t, err, domain.ErrTemplateNotFound)
}

func TestTaskTemplate_Validate(t *testing.T) {
	tests := []struct {
		name        string
		template    *domain.TaskTemplate
		expectError error
	}{
		{
			name: "valid simple template",
			template: &domain.TaskTemplate{
				TemplateID:       "valid-template",
				Name:             "Valid Template",
				RequiredTags:     []string{"test"},
				WorkerRedundancy: 1,
				ErrorHandling:    domain.ErrorHandlingRetry,
				Timeout:          300,
			},
			expectError: nil,
		},
		{
			name: "missing template ID",
			template: &domain.TaskTemplate{
				Name:             "Invalid Template",
				RequiredTags:     []string{"test"},
				WorkerRedundancy: 1,
				ErrorHandling:    domain.ErrorHandlingRetry,
				Timeout:          300,
			},
			expectError: domain.ErrInvalidTemplateID,
		},
		{
			name: "missing name",
			template: &domain.TaskTemplate{
				TemplateID:       "invalid-template",
				RequiredTags:     []string{"test"},
				WorkerRedundancy: 1,
				ErrorHandling:    domain.ErrorHandlingRetry,
				Timeout:          300,
			},
			expectError: domain.ErrInvalidTemplateName,
		},
		{
			name: "invalid worker redundancy",
			template: &domain.TaskTemplate{
				TemplateID:       "invalid-template",
				Name:             "Invalid Template",
				RequiredTags:     []string{"test"},
				WorkerRedundancy: 0,
				ErrorHandling:    domain.ErrorHandlingRetry,
				Timeout:          300,
			},
			expectError: domain.ErrInvalidWorkerRedundancy,
		},
		{
			name: "invalid timeout",
			template: &domain.TaskTemplate{
				TemplateID:       "invalid-template",
				Name:             "Invalid Template",
				RequiredTags:     []string{"test"},
				WorkerRedundancy: 1,
				ErrorHandling:    domain.ErrorHandlingRetry,
				Timeout:          0,
			},
			expectError: domain.ErrInvalidTimeout,
		},
		{
			name: "invalid error handling",
			template: &domain.TaskTemplate{
				TemplateID:       "invalid-template",
				Name:             "Invalid Template",
				RequiredTags:     []string{"test"},
				WorkerRedundancy: 1,
				ErrorHandling:    "invalid",
				Timeout:          300,
			},
			expectError: domain.ErrInvalidErrorHandling,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.template.Validate()
			if tt.expectError != nil {
				assert.ErrorIs(t, err, tt.expectError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestWorkflowDefinition_Validate(t *testing.T) {
	tests := []struct {
		name        string
		workflow    *domain.WorkflowDefinition
		expectError error
	}{
		{
			name: "valid workflow",
			workflow: &domain.WorkflowDefinition{
				Subtasks: []domain.SubtaskDefinition{
					{
						SubtaskID:    "task1",
						TemplateID:   "template1",
						RequiredTags: []string{"test"},
					},
					{
						SubtaskID:    "task2",
						TemplateID:   "template2",
						RequiredTags: []string{"test"},
					},
				},
				Dependencies: []domain.TaskDependency{
					{
						SubtaskID: "task2",
						DependsOn: []string{"task1"},
					},
				},
			},
			expectError: nil,
		},
		{
			name: "empty workflow",
			workflow: &domain.WorkflowDefinition{
				Subtasks:     []domain.SubtaskDefinition{},
				Dependencies: []domain.TaskDependency{},
			},
			expectError: domain.ErrEmptyWorkflow,
		},
		{
			name: "invalid subtask ID",
			workflow: &domain.WorkflowDefinition{
				Subtasks: []domain.SubtaskDefinition{
					{
						SubtaskID:    "",
						TemplateID:   "template1",
						RequiredTags: []string{"test"},
					},
				},
			},
			expectError: domain.ErrInvalidSubtaskID,
		},
		{
			name: "invalid dependency reference",
			workflow: &domain.WorkflowDefinition{
				Subtasks: []domain.SubtaskDefinition{
					{
						SubtaskID:    "task1",
						TemplateID:   "template1",
						RequiredTags: []string{"test"},
					},
				},
				Dependencies: []domain.TaskDependency{
					{
						SubtaskID: "task1",
						DependsOn: []string{"non-existing"},
					},
				},
			},
			expectError: domain.ErrInvalidDependency,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.workflow.Validate()
			if tt.expectError != nil {
				assert.ErrorIs(t, err, tt.expectError)
			} else {
				assert.NoError(t, err)
			}
		})
	}
}

func TestTaskTemplate_IsWorkflow(t *testing.T) {
	simpleTemplate := &domain.TaskTemplate{
		TemplateID:       "simple",
		Name:             "Simple Template",
		RequiredTags:     []string{"test"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300,
	}

	workflowTemplate := &domain.TaskTemplate{
		TemplateID:       "workflow",
		Name:             "Workflow Template",
		RequiredTags:     []string{"test"},
		WorkerRedundancy: 1,
		ErrorHandling:    domain.ErrorHandlingRetry,
		Timeout:          300,
		Workflow: &domain.WorkflowDefinition{
			Subtasks: []domain.SubtaskDefinition{
				{
					SubtaskID:    "task1",
					TemplateID:   "template1",
					RequiredTags: []string{"test"},
				},
			},
		},
	}

	assert.False(t, simpleTemplate.IsWorkflow())
	assert.True(t, workflowTemplate.IsWorkflow())
}

func TestWorkflowDefinition_GetSubtaskDependencies(t *testing.T) {
	workflow := &domain.WorkflowDefinition{
		Subtasks: []domain.SubtaskDefinition{
			{SubtaskID: "task1", TemplateID: "template1"},
			{SubtaskID: "task2", TemplateID: "template2"},
			{SubtaskID: "task3", TemplateID: "template3"},
		},
		Dependencies: []domain.TaskDependency{
			{
				SubtaskID: "task2",
				DependsOn: []string{"task1"},
			},
			{
				SubtaskID: "task3",
				DependsOn: []string{"task1", "task2"},
			},
		},
	}

	// Task with no dependencies
	deps := workflow.GetSubtaskDependencies("task1")
	assert.Empty(t, deps)

	// Task with one dependency
	deps = workflow.GetSubtaskDependencies("task2")
	assert.Equal(t, []string{"task1"}, deps)

	// Task with multiple dependencies
	deps = workflow.GetSubtaskDependencies("task3")
	assert.Equal(t, []string{"task1", "task2"}, deps)
}

func TestRegisterDefaultTemplates(t *testing.T) {
	registry := NewTaskTemplateRegistry()

	err := RegisterDefaultTemplates(registry)
	assert.NoError(t, err)

	// Verify default templates are registered
	templates := registry.List()
	assert.GreaterOrEqual(t, len(templates), 4)

	// Verify specific templates exist
	assert.True(t, registry.Exists("simple-task"))
	assert.True(t, registry.Exists("data-processing"))
	assert.True(t, registry.Exists("ml-inference"))
	assert.True(t, registry.Exists("data-analysis-workflow"))
}
