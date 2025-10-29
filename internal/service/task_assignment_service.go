package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"go.uber.org/zap"
)

// TaskAssignmentService handles assigning tasks to workers via WebSocket
type TaskAssignmentService interface {
	// AssignTaskToWorkers assigns a task to the specified workers
	AssignTaskToWorkers(ctx context.Context, task *domain.Task, workerIDs []string) error
	
	// SendTaskToWorker sends a task to a specific worker via WebSocket
	SendTaskToWorker(ctx context.Context, workerID string, task *domain.Task) error
}

// TaskAssignmentMessage represents the message sent to workers
type TaskAssignmentMessage struct {
	Type       string                 `json:"type"`
	TaskID     string                 `json:"task_id"`
	TemplateID string                 `json:"template_id"`
	Parameters map[string]interface{} `json:"parameters"`
	Timeout    int                    `json:"timeout"`
	AssignedAt time.Time              `json:"assigned_at"`
}

type taskAssignmentService struct {
	connectionManager WorkerConnectionManager
	taskRepo          domain.TaskRepository
	executionMonitor  TaskExecutionMonitor
	logger            *zap.Logger
}

// NewTaskAssignmentService creates a new task assignment service
func NewTaskAssignmentService(
	connectionManager WorkerConnectionManager,
	taskRepo domain.TaskRepository,
	executionMonitor TaskExecutionMonitor,
	logger *zap.Logger,
) TaskAssignmentService {
	return &taskAssignmentService{
		connectionManager: connectionManager,
		taskRepo:          taskRepo,
		executionMonitor:  executionMonitor,
		logger:            logger,
	}
}

// AssignTaskToWorkers assigns a task to multiple workers
func (s *taskAssignmentService) AssignTaskToWorkers(ctx context.Context, task *domain.Task, workerIDs []string) error {
	if task == nil {
		return fmt.Errorf("task cannot be nil")
	}
	
	if len(workerIDs) == 0 {
		return fmt.Errorf("no workers specified for task assignment")
	}
	
	s.logger.Info("Assigning task to workers",
		zap.String("task_id", task.ID),
		zap.Strings("worker_ids", workerIDs),
		zap.Int("worker_count", len(workerIDs)),
	)
	
	// Send task to each worker
	successCount := 0
	failedWorkers := make([]string, 0)
	
	for _, workerID := range workerIDs {
		if err := s.SendTaskToWorker(ctx, workerID, task); err != nil {
			s.logger.Error("Failed to send task to worker",
				zap.String("task_id", task.ID),
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
			failedWorkers = append(failedWorkers, workerID)
		} else {
			successCount++
		}
	}
	
	// If all workers failed, return error
	if successCount == 0 {
		return fmt.Errorf("failed to assign task to any worker")
	}
	
	// If some workers failed, log warning but continue
	if len(failedWorkers) > 0 {
		s.logger.Warn("Task assigned to some workers, but failed for others",
			zap.String("task_id", task.ID),
			zap.Int("success_count", successCount),
			zap.Int("failed_count", len(failedWorkers)),
			zap.Strings("failed_workers", failedWorkers),
		)
	}
	
	// Update task status to RUNNING
	if err := s.taskRepo.UpdateStatus(ctx, task.ID, domain.TaskStatusRunning); err != nil {
		s.logger.Error("Failed to update task status to RUNNING",
			zap.String("task_id", task.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update task status: %w", err)
	}
	
	s.logger.Info("Task successfully assigned to workers",
		zap.String("task_id", task.ID),
		zap.Int("worker_count", successCount),
	)
	
	return nil
}

// SendTaskToWorker sends a task to a specific worker via WebSocket
func (s *taskAssignmentService) SendTaskToWorker(ctx context.Context, workerID string, task *domain.Task) error {
	// Check if worker is connected
	conn, exists := s.connectionManager.GetConnection(workerID)
	if !exists {
		return fmt.Errorf("worker not connected: %s", workerID)
	}
	
	// Check connection status
	if conn.Status != ConnectionStatusConnected {
		return fmt.Errorf("worker connection not active: %s (status: %s)", workerID, conn.Status)
	}
	
	// Build task assignment message
	message := TaskAssignmentMessage{
		Type:       "task_assignment",
		TaskID:     task.ID,
		TemplateID: task.TemplateID,
		Parameters: task.Parameters,
		Timeout:    task.Timeout,
		AssignedAt: time.Now(),
	}
	
	// Send message via WebSocket
	if err := s.connectionManager.SendMessage(workerID, message); err != nil {
		return fmt.Errorf("failed to send task to worker: %w", err)
	}
	
	s.logger.Debug("Task sent to worker",
		zap.String("task_id", task.ID),
		zap.String("worker_id", workerID),
		zap.String("template_id", task.TemplateID),
	)
	
	// Start monitoring the task execution
	if s.executionMonitor != nil {
		if err := s.executionMonitor.StartMonitoring(ctx, task.ID, workerID); err != nil {
			s.logger.Error("Failed to start task monitoring",
				zap.String("task_id", task.ID),
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
			// Don't fail the assignment if monitoring fails
		}
	}
	
	return nil
}
