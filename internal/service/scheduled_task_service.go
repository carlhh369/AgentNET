package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/google/uuid"
	"github.com/robfig/cron/v3"
)

// ScheduledTaskService handles scheduled task management and execution
type ScheduledTaskService interface {
	// CreateScheduledTask creates a new scheduled task
	CreateScheduledTask(ctx context.Context, request *ScheduledTaskRequest) (*ScheduledTaskResponse, error)

	// GetScheduledTask retrieves a scheduled task by ID
	GetScheduledTask(ctx context.Context, scheduledTaskID string) (*domain.ScheduledTask, error)

	// ListScheduledTasks lists scheduled tasks for a user
	ListScheduledTasks(ctx context.Context, userID string, limit, offset int) ([]*domain.ScheduledTask, error)

	// UpdateScheduledTask updates a scheduled task
	UpdateScheduledTask(ctx context.Context, scheduledTaskID string, request *UpdateScheduledTaskRequest) error

	// DeleteScheduledTask deletes a scheduled task
	DeleteScheduledTask(ctx context.Context, scheduledTaskID string, userID string) error

	// EnableScheduledTask enables a scheduled task
	EnableScheduledTask(ctx context.Context, scheduledTaskID string, userID string) error

	// DisableScheduledTask disables a scheduled task
	DisableScheduledTask(ctx context.Context, scheduledTaskID string, userID string) error

	// Start starts the cron scheduler
	Start()

	// Stop stops the cron scheduler
	Stop()
}

// ScheduledTaskRequest represents a request to create a scheduled task
type ScheduledTaskRequest struct {
	UserID       string                 `json:"user_id" binding:"required"`
	TemplateID   string                 `json:"template_id" binding:"required"`
	Name         string                 `json:"name" binding:"required"`
	CronSchedule string                 `json:"cron_schedule" binding:"required"`
	Parameters   map[string]interface{} `json:"parameters"`
	Priority     int                    `json:"priority"`
}

// UpdateScheduledTaskRequest represents a request to update a scheduled task
type UpdateScheduledTaskRequest struct {
	Name         string                 `json:"name"`
	CronSchedule string                 `json:"cron_schedule"`
	Parameters   map[string]interface{} `json:"parameters"`
	Priority     int                    `json:"priority"`
}

// ScheduledTaskResponse represents the response after creating a scheduled task
type ScheduledTaskResponse struct {
	ScheduledTaskID string     `json:"scheduled_task_id"`
	NextRunAt       *time.Time `json:"next_run_at"`
	CreatedAt       time.Time  `json:"created_at"`
}

type scheduledTaskService struct {
	scheduledTaskRepo    domain.ScheduledTaskRepository
	taskSubmissionSvc    TaskSubmissionService
	templateRegistry     TaskTemplateRegistry
	cronScheduler        *cron.Cron
	scheduledTaskEntries map[string]cron.EntryID // maps scheduled task ID to cron entry ID
}

// NewScheduledTaskService creates a new scheduled task service
func NewScheduledTaskService(
	scheduledTaskRepo domain.ScheduledTaskRepository,
	taskSubmissionSvc TaskSubmissionService,
	templateRegistry TaskTemplateRegistry,
) ScheduledTaskService {
	return &scheduledTaskService{
		scheduledTaskRepo:    scheduledTaskRepo,
		taskSubmissionSvc:    taskSubmissionSvc,
		templateRegistry:     templateRegistry,
		cronScheduler:        cron.New(),
		scheduledTaskEntries: make(map[string]cron.EntryID),
	}
}

// CreateScheduledTask creates a new scheduled task
func (s *scheduledTaskService) CreateScheduledTask(ctx context.Context, request *ScheduledTaskRequest) (*ScheduledTaskResponse, error) {
	// Validate the request
	if err := s.validateScheduledTaskRequest(request); err != nil {
		return nil, fmt.Errorf("invalid request: %w", err)
	}

	// Validate cron schedule
	schedule, err := cron.ParseStandard(request.CronSchedule)
	if err != nil {
		return nil, fmt.Errorf("invalid cron schedule: %w", err)
	}

	// Calculate next run time
	nextRunAt := schedule.Next(time.Now())

	// Create scheduled task
	scheduledTaskID := uuid.New().String()
	scheduledTask := &domain.ScheduledTask{
		ID:           scheduledTaskID,
		UserID:       request.UserID,
		TemplateID:   request.TemplateID,
		Name:         request.Name,
		CronSchedule: request.CronSchedule,
		Parameters:   domain.JSONB(request.Parameters),
		Priority:     request.Priority,
		Enabled:      true,
		NextRunAt:    &nextRunAt,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
	}

	// Persist to database
	if err := s.scheduledTaskRepo.Create(ctx, scheduledTask); err != nil {
		return nil, fmt.Errorf("failed to create scheduled task: %w", err)
	}

	// Add to cron scheduler
	s.addToCronScheduler(scheduledTask)

	return &ScheduledTaskResponse{
		ScheduledTaskID: scheduledTaskID,
		NextRunAt:       &nextRunAt,
		CreatedAt:       scheduledTask.CreatedAt,
	}, nil
}

// GetScheduledTask retrieves a scheduled task by ID
func (s *scheduledTaskService) GetScheduledTask(ctx context.Context, scheduledTaskID string) (*domain.ScheduledTask, error) {
	return s.scheduledTaskRepo.FindByID(ctx, scheduledTaskID)
}

// ListScheduledTasks lists scheduled tasks for a user
func (s *scheduledTaskService) ListScheduledTasks(ctx context.Context, userID string, limit, offset int) ([]*domain.ScheduledTask, error) {
	return s.scheduledTaskRepo.FindByUserID(ctx, userID, limit, offset)
}

// UpdateScheduledTask updates a scheduled task
func (s *scheduledTaskService) UpdateScheduledTask(ctx context.Context, scheduledTaskID string, request *UpdateScheduledTaskRequest) error {
	// Find existing scheduled task
	scheduledTask, err := s.scheduledTaskRepo.FindByID(ctx, scheduledTaskID)
	if err != nil {
		return fmt.Errorf("failed to find scheduled task: %w", err)
	}

	// Update fields
	if request.Name != "" {
		scheduledTask.Name = request.Name
	}

	if request.CronSchedule != "" {
		// Validate new cron schedule
		schedule, err := cron.ParseStandard(request.CronSchedule)
		if err != nil {
			return fmt.Errorf("invalid cron schedule: %w", err)
		}

		scheduledTask.CronSchedule = request.CronSchedule
		nextRunAt := schedule.Next(time.Now())
		scheduledTask.NextRunAt = &nextRunAt

		// Remove old cron entry and add new one
		s.removeFromCronScheduler(scheduledTaskID)
		s.addToCronScheduler(scheduledTask)
	}

	if request.Parameters != nil {
		scheduledTask.Parameters = domain.JSONB(request.Parameters)
	}

	if request.Priority != 0 {
		scheduledTask.Priority = request.Priority
	}

	scheduledTask.UpdatedAt = time.Now()

	// Update in database
	if err := s.scheduledTaskRepo.Update(ctx, scheduledTask); err != nil {
		return fmt.Errorf("failed to update scheduled task: %w", err)
	}

	return nil
}

// DeleteScheduledTask deletes a scheduled task
func (s *scheduledTaskService) DeleteScheduledTask(ctx context.Context, scheduledTaskID string, userID string) error {
	// Find scheduled task
	scheduledTask, err := s.scheduledTaskRepo.FindByID(ctx, scheduledTaskID)
	if err != nil {
		return fmt.Errorf("failed to find scheduled task: %w", err)
	}

	// Verify ownership
	if scheduledTask.UserID != userID {
		return fmt.Errorf("unauthorized: user does not own this scheduled task")
	}

	// Remove from cron scheduler
	s.removeFromCronScheduler(scheduledTaskID)

	// Delete from database
	if err := s.scheduledTaskRepo.Delete(ctx, scheduledTaskID); err != nil {
		return fmt.Errorf("failed to delete scheduled task: %w", err)
	}

	return nil
}

// EnableScheduledTask enables a scheduled task
func (s *scheduledTaskService) EnableScheduledTask(ctx context.Context, scheduledTaskID string, userID string) error {
	// Find scheduled task
	scheduledTask, err := s.scheduledTaskRepo.FindByID(ctx, scheduledTaskID)
	if err != nil {
		return fmt.Errorf("failed to find scheduled task: %w", err)
	}

	// Verify ownership
	if scheduledTask.UserID != userID {
		return fmt.Errorf("unauthorized: user does not own this scheduled task")
	}

	// Update enabled status
	if err := s.scheduledTaskRepo.UpdateEnabled(ctx, scheduledTaskID, true); err != nil {
		return fmt.Errorf("failed to enable scheduled task: %w", err)
	}

	// Add to cron scheduler
	scheduledTask.Enabled = true
	s.addToCronScheduler(scheduledTask)

	return nil
}

// DisableScheduledTask disables a scheduled task
func (s *scheduledTaskService) DisableScheduledTask(ctx context.Context, scheduledTaskID string, userID string) error {
	// Find scheduled task
	scheduledTask, err := s.scheduledTaskRepo.FindByID(ctx, scheduledTaskID)
	if err != nil {
		return fmt.Errorf("failed to find scheduled task: %w", err)
	}

	// Verify ownership
	if scheduledTask.UserID != userID {
		return fmt.Errorf("unauthorized: user does not own this scheduled task")
	}

	// Update enabled status
	if err := s.scheduledTaskRepo.UpdateEnabled(ctx, scheduledTaskID, false); err != nil {
		return fmt.Errorf("failed to disable scheduled task: %w", err)
	}

	// Remove from cron scheduler
	s.removeFromCronScheduler(scheduledTaskID)

	return nil
}

// Start starts the cron scheduler
func (s *scheduledTaskService) Start() {
	// Load all enabled scheduled tasks from database
	ctx := context.Background()
	scheduledTasks, err := s.scheduledTaskRepo.FindEnabled(ctx)
	if err != nil {
		// Log error but don't fail
		return
	}

	// Add all enabled tasks to cron scheduler
	for _, scheduledTask := range scheduledTasks {
		s.addToCronScheduler(scheduledTask)
	}

	// Start the cron scheduler
	s.cronScheduler.Start()
}

// Stop stops the cron scheduler
func (s *scheduledTaskService) Stop() {
	s.cronScheduler.Stop()
}

// validateScheduledTaskRequest validates the scheduled task request
func (s *scheduledTaskService) validateScheduledTaskRequest(request *ScheduledTaskRequest) error {
	if request.UserID == "" {
		return fmt.Errorf("user_id is required")
	}

	if request.TemplateID == "" {
		return fmt.Errorf("template_id is required")
	}

	if request.Name == "" {
		return fmt.Errorf("name is required")
	}

	if request.CronSchedule == "" {
		return fmt.Errorf("cron_schedule is required")
	}

	// Check if template exists
	if !s.templateRegistry.Exists(request.TemplateID) {
		return domain.ErrTemplateNotFound
	}

	return nil
}

// addToCronScheduler adds a scheduled task to the cron scheduler
func (s *scheduledTaskService) addToCronScheduler(scheduledTask *domain.ScheduledTask) {
	if !scheduledTask.Enabled {
		return
	}

	// Remove existing entry if present
	s.removeFromCronScheduler(scheduledTask.ID)

	// Add new cron job
	entryID, err := s.cronScheduler.AddFunc(scheduledTask.CronSchedule, func() {
		s.executeScheduledTask(scheduledTask)
	})

	if err != nil {
		// Log error but don't fail
		return
	}

	s.scheduledTaskEntries[scheduledTask.ID] = entryID
}

// removeFromCronScheduler removes a scheduled task from the cron scheduler
func (s *scheduledTaskService) removeFromCronScheduler(scheduledTaskID string) {
	if entryID, exists := s.scheduledTaskEntries[scheduledTaskID]; exists {
		s.cronScheduler.Remove(entryID)
		delete(s.scheduledTaskEntries, scheduledTaskID)
	}
}

// executeScheduledTask executes a scheduled task
func (s *scheduledTaskService) executeScheduledTask(scheduledTask *domain.ScheduledTask) {
	ctx := context.Background()

	// Submit task
	request := &TaskSubmissionRequest{
		UserID:     scheduledTask.UserID,
		TemplateID: scheduledTask.TemplateID,
		Parameters: scheduledTask.Parameters,
		Priority:   scheduledTask.Priority,
	}

	_, err := s.taskSubmissionSvc.SubmitTask(ctx, request)
	if err != nil {
		// Log error but don't fail
		return
	}

	// Update last run time and calculate next run time
	schedule, err := cron.ParseStandard(scheduledTask.CronSchedule)
	if err != nil {
		return
	}

	now := time.Now()
	nextRunAt := schedule.Next(now)

	if err := s.scheduledTaskRepo.UpdateLastRun(ctx, scheduledTask.ID, now, nextRunAt); err != nil {
		// Log error but don't fail
		return
	}
}
