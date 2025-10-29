package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/kafka"
	"github.com/google/uuid"
)

// TaskSubmissionService handles task submission and scheduling
type TaskSubmissionService interface {
	// SubmitTask submits a new task for execution
	SubmitTask(ctx context.Context, request *TaskSubmissionRequest) (*TaskSubmissionResponse, error)

	// CancelTask cancels a pending or running task
	CancelTask(ctx context.Context, taskID string, userID string) error
}

// TaskSubmissionRequest represents a task submission request
type TaskSubmissionRequest struct {
	UserID     string                 `json:"user_id" binding:"required"`
	TemplateID string                 `json:"template_id" binding:"required"`
	Parameters map[string]interface{} `json:"parameters"`
	Priority   int                    `json:"priority"`
}

// TaskSubmissionResponse represents the response after task submission
type TaskSubmissionResponse struct {
	TaskID      string            `json:"task_id"`
	Status      domain.TaskStatus `json:"status"`
	SubmittedAt time.Time         `json:"submitted_at"`
}

// TaskMessage represents a task message sent to Kafka
type TaskMessage struct {
	TaskID     string                 `json:"task_id"`
	UserID     string                 `json:"user_id"`
	TemplateID string                 `json:"template_id"`
	Parameters map[string]interface{} `json:"parameters"`
	Priority   int                    `json:"priority"`
	CreatedAt  time.Time              `json:"created_at"`
}

type taskSubmissionService struct {
	taskRepo         domain.TaskRepository
	templateRegistry TaskTemplateRegistry
	kafkaClient      *kafka.KafkaClient
}

// NewTaskSubmissionService creates a new task submission service
func NewTaskSubmissionService(
	taskRepo domain.TaskRepository,
	templateRegistry TaskTemplateRegistry,
	kafkaClient *kafka.KafkaClient,
) TaskSubmissionService {
	return &taskSubmissionService{
		taskRepo:         taskRepo,
		templateRegistry: templateRegistry,
		kafkaClient:      kafkaClient,
	}
}

// SubmitTask submits a new task for execution
func (s *taskSubmissionService) SubmitTask(ctx context.Context, request *TaskSubmissionRequest) (*TaskSubmissionResponse, error) {
	// Validate the request
	if err := s.validateRequest(request); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Get the task template
	template, err := s.templateRegistry.Get(request.TemplateID)
	if err != nil {
		return nil, fmt.Errorf("failed to get template: %w", err)
	}

	// Generate unique task ID
	taskID := uuid.New().String()

	// Create task instance based on template
	task := &domain.Task{
		ID:            taskID,
		UserID:        request.UserID,
		TemplateID:    request.TemplateID,
		Status:        domain.TaskStatusPending,
		Parameters:    domain.JSONB(request.Parameters),
		ErrorHandling: template.ErrorHandling,
		Priority:      request.Priority,
		Timeout:       template.Timeout,
		RetryCount:    0,
		CreatedAt:     time.Now(),
		UpdatedAt:     time.Now(),
	}

	// If template has a workflow, create subtasks
	if template.IsWorkflow() {
		subtasks, err := s.createSubtasks(taskID, template.Workflow)
		if err != nil {
			return nil, fmt.Errorf("failed to create subtasks: %w", err)
		}
		task.Subtasks = subtasks
	}

	// Persist the task to database
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, fmt.Errorf("failed to create task: %w", err)
	}

	// Send task to Kafka for async processing
	if err := s.publishTaskToKafka(ctx, task); err != nil {
		// Log error but don't fail the request since task is already persisted
		// The task can be retried later
		return nil, fmt.Errorf("failed to publish task to kafka: %w", err)
	}

	// Return response immediately
	return &TaskSubmissionResponse{
		TaskID:      taskID,
		Status:      domain.TaskStatusPending,
		SubmittedAt: task.CreatedAt,
	}, nil
}

// CancelTask cancels a pending or running task
func (s *taskSubmissionService) CancelTask(ctx context.Context, taskID string, userID string) error {
	// Find the task
	task, err := s.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		return fmt.Errorf("failed to find task: %w", err)
	}

	// Verify the user owns the task
	if task.UserID != userID {
		return fmt.Errorf("unauthorized: user does not own this task")
	}

	// Check if task can be cancelled
	if task.Status == domain.TaskStatusCompleted || task.Status == domain.TaskStatusFailed {
		return fmt.Errorf("cannot cancel task in status: %s", task.Status)
	}

	// Update task status to cancelled
	if err := s.taskRepo.UpdateStatus(ctx, taskID, domain.TaskStatusCancelled); err != nil {
		return fmt.Errorf("failed to cancel task: %w", err)
	}

	return nil
}

// validateRequest validates the task submission request
func (s *taskSubmissionService) validateRequest(request *TaskSubmissionRequest) error {
	if request.UserID == "" {
		return fmt.Errorf("user_id is required")
	}

	if request.TemplateID == "" {
		return fmt.Errorf("template_id is required")
	}

	// Check if template exists
	if !s.templateRegistry.Exists(request.TemplateID) {
		return domain.ErrTemplateNotFound
	}

	return nil
}

// createSubtasks creates subtasks for a workflow task
func (s *taskSubmissionService) createSubtasks(parentTaskID string, workflow *domain.WorkflowDefinition) ([]domain.Subtask, error) {
	subtasks := make([]domain.Subtask, 0, len(workflow.Subtasks))

	for _, subtaskDef := range workflow.Subtasks {
		subtask := domain.Subtask{
			ID:           uuid.New().String(),
			ParentTaskID: parentTaskID,
			TemplateID:   subtaskDef.TemplateID,
			Status:       domain.TaskStatusPending,
			Dependencies: domain.StringArray(workflow.GetSubtaskDependencies(subtaskDef.SubtaskID)),
			Parameters:   domain.JSONB{},
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		subtasks = append(subtasks, subtask)
	}

	return subtasks, nil
}

// publishTaskToKafka publishes a task message to Kafka
func (s *taskSubmissionService) publishTaskToKafka(ctx context.Context, task *domain.Task) error {
	message := TaskMessage{
		TaskID:     task.ID,
		UserID:     task.UserID,
		TemplateID: task.TemplateID,
		Parameters: task.Parameters,
		Priority:   task.Priority,
		CreatedAt:  task.CreatedAt,
	}

	// Marshal message to JSON
	messageBytes, err := json.Marshal(message)
	if err != nil {
		return fmt.Errorf("failed to marshal task message: %w", err)
	}

	// Publish to Kafka with task ID as key
	if err := s.kafkaClient.Publish(ctx, []byte(task.ID), messageBytes); err != nil {
		return fmt.Errorf("failed to publish to kafka: %w", err)
	}

	return nil
}
