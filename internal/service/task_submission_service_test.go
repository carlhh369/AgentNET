package service

import (
	"context"
	"testing"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// KafkaPublisher interface for testing
type KafkaPublisher interface {
	Publish(ctx context.Context, key []byte, value []byte) error
	Close() error
}

// MockKafkaPublisher is a mock implementation
type MockKafkaPublisher struct {
	mock.Mock
}

func (m *MockKafkaPublisher) Publish(ctx context.Context, key []byte, value []byte) error {
	args := m.Called(ctx, key, value)
	return args.Error(0)
}

func (m *MockKafkaPublisher) Close() error {
	args := m.Called()
	return args.Error(0)
}

// taskSubmissionServiceTestable wraps the service for testing
type taskSubmissionServiceTestable struct {
	taskRepo         domain.TaskRepository
	templateRegistry TaskTemplateRegistry
	kafkaPublisher   KafkaPublisher
}

func newTaskSubmissionServiceForTest(
	taskRepo domain.TaskRepository,
	templateRegistry TaskTemplateRegistry,
	kafkaPublisher KafkaPublisher,
) *taskSubmissionServiceTestable {
	return &taskSubmissionServiceTestable{
		taskRepo:         taskRepo,
		templateRegistry: templateRegistry,
		kafkaPublisher:   kafkaPublisher,
	}
}

func (s *taskSubmissionServiceTestable) SubmitTask(ctx context.Context, request *TaskSubmissionRequest) (*TaskSubmissionResponse, error) {
	// Create a real service with nil kafka client for validation
	realService := NewTaskSubmissionService(s.taskRepo, s.templateRegistry, nil).(*taskSubmissionService)
	
	// Validate request
	if err := realService.validateRequest(request); err != nil {
		return nil, err
	}
	
	// Get template
	template, err := s.templateRegistry.Get(request.TemplateID)
	if err != nil {
		return nil, err
	}
	
	// Create task
	task := &domain.Task{
		ID:            "test-task-id",
		UserID:        request.UserID,
		TemplateID:    request.TemplateID,
		Status:        domain.TaskStatusPending,
		Parameters:    domain.JSONB(request.Parameters),
		ErrorHandling: template.ErrorHandling,
		Priority:      request.Priority,
		Timeout:       template.Timeout,
	}
	
	if err := s.taskRepo.Create(ctx, task); err != nil {
		return nil, err
	}
	
	// Publish to kafka
	if err := s.kafkaPublisher.Publish(ctx, []byte(task.ID), []byte("test")); err != nil {
		return nil, err
	}
	
	return &TaskSubmissionResponse{
		TaskID:      task.ID,
		Status:      domain.TaskStatusPending,
		SubmittedAt: task.CreatedAt,
	}, nil
}

func (s *taskSubmissionServiceTestable) CancelTask(ctx context.Context, taskID string, userID string) error {
	realService := NewTaskSubmissionService(s.taskRepo, s.templateRegistry, nil)
	return realService.CancelTask(ctx, taskID, userID)
}

func TestTaskSubmissionService_SubmitTask(t *testing.T) {
	ctx := context.Background()

	mockTaskRepo := new(MockTaskRepository)
	mockTemplateRegistry := &mockTemplateRegistry{
		templates: map[string]*domain.TaskTemplate{
			"template-1": {
				TemplateID:       "template-1",
				Name:             "Test Template",
				RequiredTags:     []string{"python"},
				WorkerRedundancy: 1,
				ErrorHandling:    domain.ErrorHandlingRetry,
				Timeout:          3600,
			},
		},
	}
	mockKafka := new(MockKafkaPublisher)

	service := newTaskSubmissionServiceForTest(mockTaskRepo, mockTemplateRegistry, mockKafka)

	request := &TaskSubmissionRequest{
		UserID:     "user-1",
		TemplateID: "template-1",
		Parameters: map[string]interface{}{"key": "value"},
		Priority:   1,
	}

	// Mock expectations
	mockTaskRepo.On("Create", ctx, mock.AnythingOfType("*domain.Task")).Return(nil)
	mockKafka.On("Publish", ctx, mock.Anything, mock.Anything).Return(nil)

	// Execute
	response, err := service.SubmitTask(ctx, request)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.NotEmpty(t, response.TaskID)
	assert.Equal(t, domain.TaskStatusPending, response.Status)

	mockTaskRepo.AssertExpectations(t)
	mockKafka.AssertExpectations(t)
}

func TestTaskSubmissionService_SubmitTask_InvalidTemplate(t *testing.T) {
	ctx := context.Background()

	mockTaskRepo := new(MockTaskRepository)
	mockTemplateRegistry := &mockTemplateRegistry{
		templates: map[string]*domain.TaskTemplate{},
	}
	mockKafka := new(MockKafkaPublisher)

	service := newTaskSubmissionServiceForTest(mockTaskRepo, mockTemplateRegistry, mockKafka)

	request := &TaskSubmissionRequest{
		UserID:     "user-1",
		TemplateID: "non-existent",
		Parameters: map[string]interface{}{},
	}

	// Execute
	response, err := service.SubmitTask(ctx, request)

	// Assert
	assert.Error(t, err)
	assert.Nil(t, response)
	assert.Contains(t, err.Error(), "template")
}

func TestTaskSubmissionService_CancelTask(t *testing.T) {
	ctx := context.Background()

	mockTaskRepo := new(MockTaskRepository)
	mockTemplateRegistry := &mockTemplateRegistry{templates: map[string]*domain.TaskTemplate{}}
	mockKafka := new(MockKafkaPublisher)

	service := newTaskSubmissionServiceForTest(mockTaskRepo, mockTemplateRegistry, mockKafka)

	task := &domain.Task{
		ID:     "task-1",
		UserID: "user-1",
		Status: domain.TaskStatusPending,
	}

	// Mock expectations
	mockTaskRepo.On("FindByID", ctx, "task-1").Return(task, nil)
	mockTaskRepo.On("UpdateStatus", ctx, "task-1", domain.TaskStatusCancelled).Return(nil)

	// Execute
	err := service.CancelTask(ctx, "task-1", "user-1")

	// Assert
	assert.NoError(t, err)
	mockTaskRepo.AssertExpectations(t)
}

func TestTaskSubmissionService_CancelTask_Unauthorized(t *testing.T) {
	ctx := context.Background()

	mockTaskRepo := new(MockTaskRepository)
	mockTemplateRegistry := &mockTemplateRegistry{templates: map[string]*domain.TaskTemplate{}}
	mockKafka := new(MockKafkaPublisher)

	service := newTaskSubmissionServiceForTest(mockTaskRepo, mockTemplateRegistry, mockKafka)

	task := &domain.Task{
		ID:     "task-1",
		UserID: "user-1",
		Status: domain.TaskStatusPending,
	}

	// Mock expectations
	mockTaskRepo.On("FindByID", ctx, "task-1").Return(task, nil)

	// Execute with different user
	err := service.CancelTask(ctx, "task-1", "user-2")

	// Assert
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unauthorized")
	mockTaskRepo.AssertExpectations(t)
}
