package service

import (
	"context"
	"testing"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"go.uber.org/zap"
)

// Mock implementations for testing

type mockStateManager struct {
	workers map[string]*WorkerState
}

func (m *mockStateManager) GetState(ctx context.Context, workerID string) (*WorkerState, error) {
	if state, ok := m.workers[workerID]; ok {
		return state, nil
	}
	return nil, domain.ErrWorkerNotFound
}

func (m *mockStateManager) SetState(ctx context.Context, workerID string, status domain.WorkerStatus) error {
	if state, ok := m.workers[workerID]; ok {
		state.Status = status
		return nil
	}
	return domain.ErrWorkerNotFound
}

func (m *mockStateManager) SetStateWithTask(ctx context.Context, workerID string, status domain.WorkerStatus, taskID string) error {
	if state, ok := m.workers[workerID]; ok {
		state.Status = status
		state.CurrentTaskID = taskID
		return nil
	}
	return domain.ErrWorkerNotFound
}

func (m *mockStateManager) GetAvailableWorkers(ctx context.Context, capabilities *WorkerCapabilities) ([]string, error) {
	var workers []string
	for id, state := range m.workers {
		if state.Status == domain.WorkerStatusIdle {
			workers = append(workers, id)
		}
	}
	return workers, nil
}

func (m *mockStateManager) GetWorkersByStatus(ctx context.Context, status domain.WorkerStatus) ([]string, error) {
	var workers []string
	for id, state := range m.workers {
		if state.Status == status {
			workers = append(workers, id)
		}
	}
	return workers, nil
}

func (m *mockStateManager) RefreshWorkerState(ctx context.Context, workerID string) error {
	return nil
}

func (m *mockStateManager) RemoveWorkerState(ctx context.Context, workerID string) error {
	delete(m.workers, workerID)
	return nil
}

type mockTaskRepo struct {
	tasks map[string]*domain.Task
}

func (m *mockTaskRepo) Create(ctx context.Context, task *domain.Task) error {
	m.tasks[task.ID] = task
	return nil
}

func (m *mockTaskRepo) UpdateStatus(ctx context.Context, taskID string, status domain.TaskStatus) error {
	if task, ok := m.tasks[taskID]; ok {
		task.Status = status
		return nil
	}
	return domain.ErrTaskNotFound
}

func (m *mockTaskRepo) SaveResult(ctx context.Context, taskID string, result domain.JSONB) error {
	if task, ok := m.tasks[taskID]; ok {
		task.Result = result
		return nil
	}
	return domain.ErrTaskNotFound
}

func (m *mockTaskRepo) FindByID(ctx context.Context, taskID string) (*domain.Task, error) {
	if task, ok := m.tasks[taskID]; ok {
		return task, nil
	}
	return nil, domain.ErrTaskNotFound
}

func (m *mockTaskRepo) FindByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.Task, error) {
	return nil, nil
}

func (m *mockTaskRepo) UpdateAssignedWorkers(ctx context.Context, taskID string, workerIDs []string) error {
	if task, ok := m.tasks[taskID]; ok {
		task.AssignedWorkers = workerIDs
		return nil
	}
	return domain.ErrTaskNotFound
}

func (m *mockTaskRepo) IncrementRetryCount(ctx context.Context, taskID string) error {
	if task, ok := m.tasks[taskID]; ok {
		task.RetryCount++
		return nil
	}
	return domain.ErrTaskNotFound
}

func (m *mockTaskRepo) SetCompletedAt(ctx context.Context, taskID string, completedAt time.Time) error {
	return nil
}

type mockTaskQueue struct {
	queue []*domain.Task
}

func (m *mockTaskQueue) Enqueue(ctx context.Context, task *domain.Task) error {
	m.queue = append(m.queue, task)
	return nil
}

func (m *mockTaskQueue) Dequeue(ctx context.Context, handler TaskHandler) error {
	return nil
}

func (m *mockTaskQueue) Close() error {
	return nil
}

type mockTemplateRegistry struct {
	templates map[string]*domain.TaskTemplate
}

func (m *mockTemplateRegistry) Register(template *domain.TaskTemplate) error {
	m.templates[template.TemplateID] = template
	return nil
}

func (m *mockTemplateRegistry) Get(templateID string) (*domain.TaskTemplate, error) {
	if template, ok := m.templates[templateID]; ok {
		return template, nil
	}
	return nil, domain.ErrTemplateNotFound
}

func (m *mockTemplateRegistry) List() []*domain.TaskTemplate {
	var templates []*domain.TaskTemplate
	for _, t := range m.templates {
		templates = append(templates, t)
	}
	return templates
}

func (m *mockTemplateRegistry) Exists(templateID string) bool {
	_, ok := m.templates[templateID]
	return ok
}

func (m *mockTemplateRegistry) Unregister(templateID string) error {
	delete(m.templates, templateID)
	return nil
}

type mockAssignmentService struct {
	assignments map[string][]string
}

func (m *mockAssignmentService) AssignTaskToWorkers(ctx context.Context, task *domain.Task, workerIDs []string) error {
	m.assignments[task.ID] = workerIDs
	return nil
}

func (m *mockAssignmentService) SendTaskToWorker(ctx context.Context, workerID string, task *domain.Task) error {
	return nil
}

func TestTaskScheduler_Schedule(t *testing.T) {
	logger := zap.NewNop()
	ctx := context.Background()

	// Setup mocks
	stateManager := &mockStateManager{
		workers: map[string]*WorkerState{
			"worker-1": {
				WorkerID: "worker-1",
				Status:   domain.WorkerStatusIdle,
				Capabilities: &WorkerCapabilities{
					Tags: []string{"python", "ml"},
				},
			},
			"worker-2": {
				WorkerID: "worker-2",
				Status:   domain.WorkerStatusIdle,
				Capabilities: &WorkerCapabilities{
					Tags: []string{"python"},
				},
			},
		},
	}

	taskRepo := &mockTaskRepo{
		tasks: make(map[string]*domain.Task),
	}

	taskQueue := &mockTaskQueue{
		queue: make([]*domain.Task, 0),
	}

	templateRegistry := &mockTemplateRegistry{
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

	capabilityMatcher := NewTagBasedMatcher()
	strategy := NewRoundRobinStrategy(logger)
	assignmentService := &mockAssignmentService{
		assignments: make(map[string][]string),
	}

	scheduler, err := NewTaskScheduler(TaskSchedulerConfig{
		Strategy:          strategy,
		StateManager:      stateManager,
		CapabilityMatcher: capabilityMatcher,
		TaskRepo:          taskRepo,
		TaskQueue:         taskQueue,
		TemplateRegistry:  templateRegistry,
		AssignmentService: assignmentService,
		Logger:            logger,
	})

	assert.NoError(t, err)
	assert.NotNil(t, scheduler)

	// Test scheduling a task
	task := &domain.Task{
		ID:         "task-1",
		UserID:     "user-1",
		TemplateID: "template-1",
		Status:     domain.TaskStatusPending,
	}

	// Create task in repository first
	err = taskRepo.Create(ctx, task)
	assert.NoError(t, err)

	result, err := scheduler.Schedule(ctx, task)
	
	assert.NoError(t, err)
	assert.NotNil(t, result)
	assert.Equal(t, "task-1", result.TaskID)
	assert.Equal(t, "running", result.Status)
	assert.Equal(t, 1, len(result.AssignedWorkers))
}

func TestTaskScheduler_SetStrategy(t *testing.T) {
	logger := zap.NewNop()

	stateManager := &mockStateManager{workers: make(map[string]*WorkerState)}
	taskRepo := &mockTaskRepo{tasks: make(map[string]*domain.Task)}
	taskQueue := &mockTaskQueue{}
	templateRegistry := &mockTemplateRegistry{templates: make(map[string]*domain.TaskTemplate)}
	capabilityMatcher := NewTagBasedMatcher()
	strategy := NewRoundRobinStrategy(logger)
	assignmentService := &mockAssignmentService{
		assignments: make(map[string][]string),
	}

	scheduler, err := NewTaskScheduler(TaskSchedulerConfig{
		Strategy:          strategy,
		StateManager:      stateManager,
		CapabilityMatcher: capabilityMatcher,
		TaskRepo:          taskRepo,
		TaskQueue:         taskQueue,
		TemplateRegistry:  templateRegistry,
		AssignmentService: assignmentService,
		Logger:            logger,
	})

	assert.NoError(t, err)

	// Test changing strategy
	newStrategy := NewLoadBalancingStrategy(stateManager, logger)
	err = scheduler.SetStrategy(newStrategy)
	
	assert.NoError(t, err)
	assert.Equal(t, "load-balancing", scheduler.GetStrategy().Name())
}

func TestNewTaskScheduler_ValidationErrors(t *testing.T) {
	logger := zap.NewNop()

	assignmentService := &mockAssignmentService{
		assignments: make(map[string][]string),
	}

	tests := []struct {
		name   string
		config TaskSchedulerConfig
	}{
		{
			name: "Nil strategy",
			config: TaskSchedulerConfig{
				Strategy:          nil,
				StateManager:      &mockStateManager{},
				CapabilityMatcher: NewTagBasedMatcher(),
				TaskRepo:          &mockTaskRepo{},
				TaskQueue:         &mockTaskQueue{},
				TemplateRegistry:  &mockTemplateRegistry{},
				AssignmentService: assignmentService,
				Logger:            logger,
			},
		},
		{
			name: "Nil state manager",
			config: TaskSchedulerConfig{
				Strategy:          NewRoundRobinStrategy(logger),
				StateManager:      nil,
				CapabilityMatcher: NewTagBasedMatcher(),
				TaskRepo:          &mockTaskRepo{},
				TaskQueue:         &mockTaskQueue{},
				TemplateRegistry:  &mockTemplateRegistry{},
				AssignmentService: assignmentService,
				Logger:            logger,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			scheduler, err := NewTaskScheduler(tt.config)
			
			assert.Error(t, err)
			assert.Nil(t, scheduler)
		})
	}
}
