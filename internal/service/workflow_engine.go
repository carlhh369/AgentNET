package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/google/uuid"
	"go.uber.org/zap"
	"gorm.io/gorm"
)

// WorkflowEngine manages workflow task execution and dependencies
type WorkflowEngine interface {
	// StartWorkflow creates subtasks for a workflow task and schedules initial subtasks
	StartWorkflow(ctx context.Context, workflowTask *domain.Task) error

	// OnSubtaskComplete handles subtask completion events and triggers dependent subtasks
	OnSubtaskComplete(ctx context.Context, subtaskID string, result domain.JSONB) error

	// GetWorkflowStatus retrieves the current status of a workflow
	GetWorkflowStatus(ctx context.Context, workflowID string) (*WorkflowStatus, error)
}

// WorkflowStatus represents the status of a workflow
type WorkflowStatus struct {
	WorkflowID        string              `json:"workflow_id"`
	CompletedSubtasks []string            `json:"completed_subtasks"`
	PendingSubtasks   []string            `json:"pending_subtasks"`
	RunningSubtasks   []string            `json:"running_subtasks"`
	FailedSubtasks    []string            `json:"failed_subtasks"`
	OverallStatus     domain.TaskStatus   `json:"overall_status"`
}

// workflowEngine implements WorkflowEngine
type workflowEngine struct {
	db               *gorm.DB
	taskRepo         domain.TaskRepository
	templateRegistry TaskTemplateRegistry
	taskScheduler    TaskScheduler
	logger           *zap.Logger
}

// WorkflowEngineConfig holds configuration for workflow engine
type WorkflowEngineConfig struct {
	DB               *gorm.DB
	TaskRepo         domain.TaskRepository
	TemplateRegistry TaskTemplateRegistry
	TaskScheduler    TaskScheduler
	Logger           *zap.Logger
}

// NewWorkflowEngine creates a new workflow engine
func NewWorkflowEngine(config WorkflowEngineConfig) (WorkflowEngine, error) {
	if config.DB == nil {
		return nil, fmt.Errorf("database cannot be nil")
	}
	if config.TaskRepo == nil {
		return nil, fmt.Errorf("task repository cannot be nil")
	}
	if config.TemplateRegistry == nil {
		return nil, fmt.Errorf("template registry cannot be nil")
	}
	if config.TaskScheduler == nil {
		return nil, fmt.Errorf("task scheduler cannot be nil")
	}
	if config.Logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}

	return &workflowEngine{
		db:               config.DB,
		taskRepo:         config.TaskRepo,
		templateRegistry: config.TemplateRegistry,
		taskScheduler:    config.TaskScheduler,
		logger:           config.Logger,
	}, nil
}

// StartWorkflow creates subtasks for a workflow task and schedules initial subtasks
func (w *workflowEngine) StartWorkflow(ctx context.Context, workflowTask *domain.Task) error {
	if workflowTask == nil {
		return fmt.Errorf("workflow task cannot be nil")
	}

	w.logger.Info("Starting workflow",
		zap.String("workflow_id", workflowTask.ID),
		zap.String("template_id", workflowTask.TemplateID),
	)

	// Get task template
	template, err := w.templateRegistry.Get(workflowTask.TemplateID)
	if err != nil {
		w.logger.Error("Failed to get task template",
			zap.String("workflow_id", workflowTask.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to get task template: %w", err)
	}

	// Verify this is a workflow template
	if !template.IsWorkflow() {
		return fmt.Errorf("template %s is not a workflow template", template.TemplateID)
	}

	workflow := template.Workflow

	// Create subtasks
	subtasks := make([]domain.Subtask, 0, len(workflow.Subtasks))
	for _, subtaskDef := range workflow.Subtasks {
		subtask := domain.Subtask{
			ID:           uuid.New().String(),
			ParentTaskID: workflowTask.ID,
			TemplateID:   subtaskDef.TemplateID,
			Status:       domain.TaskStatusPending,
			Dependencies: domain.StringArray(workflow.GetSubtaskDependencies(subtaskDef.SubtaskID)),
			Parameters:   workflowTask.Parameters, // Inherit parameters from parent task
			CreatedAt:    time.Now(),
			UpdatedAt:    time.Now(),
		}
		subtasks = append(subtasks, subtask)

		w.logger.Debug("Created subtask",
			zap.String("workflow_id", workflowTask.ID),
			zap.String("subtask_id", subtask.ID),
			zap.String("subtask_def_id", subtaskDef.SubtaskID),
			zap.Strings("dependencies", subtask.Dependencies),
		)
	}

	// Save subtasks to database
	if err := w.db.WithContext(ctx).Create(&subtasks).Error; err != nil {
		w.logger.Error("Failed to create subtasks",
			zap.String("workflow_id", workflowTask.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to create subtasks: %w", err)
	}

	w.logger.Info("Created subtasks for workflow",
		zap.String("workflow_id", workflowTask.ID),
		zap.Int("subtask_count", len(subtasks)),
	)

	// Update workflow task status to running
	if err := w.taskRepo.UpdateStatus(ctx, workflowTask.ID, domain.TaskStatusRunning); err != nil {
		w.logger.Error("Failed to update workflow status",
			zap.String("workflow_id", workflowTask.ID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update workflow status: %w", err)
	}

	// Schedule subtasks that have no dependencies
	for _, subtask := range subtasks {
		if len(subtask.Dependencies) == 0 {
			if err := w.scheduleSubtask(ctx, &subtask); err != nil {
				w.logger.Error("Failed to schedule initial subtask",
					zap.String("workflow_id", workflowTask.ID),
					zap.String("subtask_id", subtask.ID),
					zap.Error(err),
				)
				// Continue with other subtasks even if one fails
			}
		}
	}

	w.logger.Info("Workflow started successfully",
		zap.String("workflow_id", workflowTask.ID),
	)

	return nil
}

// OnSubtaskComplete handles subtask completion events and triggers dependent subtasks
func (w *workflowEngine) OnSubtaskComplete(ctx context.Context, subtaskID string, result domain.JSONB) error {
	w.logger.Info("Handling subtask completion",
		zap.String("subtask_id", subtaskID),
	)

	// Get subtask
	var subtask domain.Subtask
	if err := w.db.WithContext(ctx).Where("id = ?", subtaskID).First(&subtask).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return fmt.Errorf("subtask not found: %s", subtaskID)
		}
		return fmt.Errorf("failed to find subtask: %w", err)
	}

	// Update subtask status and result
	now := time.Now()
	subtask.Status = domain.TaskStatusCompleted
	subtask.Result = result
	subtask.CompletedAt = &now
	subtask.UpdatedAt = now

	if err := w.db.WithContext(ctx).Save(&subtask).Error; err != nil {
		w.logger.Error("Failed to update subtask",
			zap.String("subtask_id", subtaskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update subtask: %w", err)
	}

	w.logger.Info("Subtask marked as completed",
		zap.String("subtask_id", subtaskID),
		zap.String("parent_task_id", subtask.ParentTaskID),
	)

	// Get parent workflow task
	workflowTask, err := w.taskRepo.FindByID(ctx, subtask.ParentTaskID)
	if err != nil {
		w.logger.Error("Failed to find parent workflow task",
			zap.String("subtask_id", subtaskID),
			zap.String("parent_task_id", subtask.ParentTaskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to find parent workflow task: %w", err)
	}

	// Get workflow template
	template, err := w.templateRegistry.Get(workflowTask.TemplateID)
	if err != nil {
		return fmt.Errorf("failed to get task template: %w", err)
	}

	// Get all subtasks for this workflow
	var allSubtasks []domain.Subtask
	if err := w.db.WithContext(ctx).
		Where("parent_task_id = ?", subtask.ParentTaskID).
		Find(&allSubtasks).Error; err != nil {
		return fmt.Errorf("failed to find workflow subtasks: %w", err)
	}

	// Build a map of subtask definition ID to actual subtask ID
	subtaskDefToID := make(map[string]string)
	subtaskIDToDef := make(map[string]string)
	for i, st := range allSubtasks {
		if i < len(template.Workflow.Subtasks) {
			subtaskDefToID[template.Workflow.Subtasks[i].SubtaskID] = st.ID
			subtaskIDToDef[st.ID] = template.Workflow.Subtasks[i].SubtaskID
		}
	}

	// Find the subtask definition ID for the completed subtask
	completedSubtaskDefID := subtaskIDToDef[subtaskID]

	// Find subtasks that depend on the completed subtask
	dependentSubtasks := make([]domain.Subtask, 0)
	for _, st := range allSubtasks {
		if st.Status == domain.TaskStatusPending {
			// Check if this subtask depends on the completed subtask
			for _, dep := range st.Dependencies {
				if dep == completedSubtaskDefID {
					dependentSubtasks = append(dependentSubtasks, st)
					break
				}
			}
		}
	}

	w.logger.Debug("Found dependent subtasks",
		zap.String("completed_subtask_id", subtaskID),
		zap.Int("dependent_count", len(dependentSubtasks)),
	)

	// Check each dependent subtask to see if all its dependencies are met
	for _, depSubtask := range dependentSubtasks {
		if w.areDependenciesMet(ctx, &depSubtask, allSubtasks, subtaskDefToID) {
			w.logger.Info("All dependencies met for subtask, scheduling",
				zap.String("subtask_id", depSubtask.ID),
				zap.String("workflow_id", subtask.ParentTaskID),
			)

			if err := w.scheduleSubtask(ctx, &depSubtask); err != nil {
				w.logger.Error("Failed to schedule dependent subtask",
					zap.String("subtask_id", depSubtask.ID),
					zap.Error(err),
				)
				// Continue with other subtasks
			}
		}
	}

	// Check if workflow is complete
	if err := w.checkWorkflowCompletion(ctx, subtask.ParentTaskID, allSubtasks); err != nil {
		w.logger.Error("Failed to check workflow completion",
			zap.String("workflow_id", subtask.ParentTaskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to check workflow completion: %w", err)
	}

	return nil
}

// GetWorkflowStatus retrieves the current status of a workflow
func (w *workflowEngine) GetWorkflowStatus(ctx context.Context, workflowID string) (*WorkflowStatus, error) {
	w.logger.Debug("Getting workflow status",
		zap.String("workflow_id", workflowID),
	)

	// Get workflow task
	workflowTask, err := w.taskRepo.FindByID(ctx, workflowID)
	if err != nil {
		return nil, fmt.Errorf("failed to find workflow task: %w", err)
	}

	// Get all subtasks
	var subtasks []domain.Subtask
	if err := w.db.WithContext(ctx).
		Where("parent_task_id = ?", workflowID).
		Find(&subtasks).Error; err != nil {
		return nil, fmt.Errorf("failed to find subtasks: %w", err)
	}

	status := &WorkflowStatus{
		WorkflowID:        workflowID,
		CompletedSubtasks: make([]string, 0),
		PendingSubtasks:   make([]string, 0),
		RunningSubtasks:   make([]string, 0),
		FailedSubtasks:    make([]string, 0),
		OverallStatus:     workflowTask.Status,
	}

	// Categorize subtasks by status
	for _, subtask := range subtasks {
		switch subtask.Status {
		case domain.TaskStatusCompleted:
			status.CompletedSubtasks = append(status.CompletedSubtasks, subtask.ID)
		case domain.TaskStatusPending:
			status.PendingSubtasks = append(status.PendingSubtasks, subtask.ID)
		case domain.TaskStatusRunning, domain.TaskStatusScheduled:
			status.RunningSubtasks = append(status.RunningSubtasks, subtask.ID)
		case domain.TaskStatusFailed, domain.TaskStatusTimeout, domain.TaskStatusCancelled:
			status.FailedSubtasks = append(status.FailedSubtasks, subtask.ID)
		}
	}

	w.logger.Debug("Workflow status retrieved",
		zap.String("workflow_id", workflowID),
		zap.String("overall_status", string(status.OverallStatus)),
		zap.Int("completed", len(status.CompletedSubtasks)),
		zap.Int("pending", len(status.PendingSubtasks)),
		zap.Int("running", len(status.RunningSubtasks)),
		zap.Int("failed", len(status.FailedSubtasks)),
	)

	return status, nil
}

// scheduleSubtask schedules a subtask for execution
func (w *workflowEngine) scheduleSubtask(ctx context.Context, subtask *domain.Subtask) error {
	w.logger.Info("Scheduling subtask",
		zap.String("subtask_id", subtask.ID),
		zap.String("template_id", subtask.TemplateID),
	)

	// Create a task from the subtask
	task := &domain.Task{
		ID:         subtask.ID,
		UserID:     "", // Will be inherited from parent
		TemplateID: subtask.TemplateID,
		Status:     domain.TaskStatusPending,
		Parameters: subtask.Parameters,
		CreatedAt:  subtask.CreatedAt,
		UpdatedAt:  time.Now(),
	}

	// Get parent task to inherit user ID
	var parentTask domain.Task
	if err := w.db.WithContext(ctx).Where("id = ?", subtask.ParentTaskID).First(&parentTask).Error; err != nil {
		return fmt.Errorf("failed to find parent task: %w", err)
	}
	task.UserID = parentTask.UserID

	// Schedule the subtask
	_, err := w.taskScheduler.Schedule(ctx, task)
	if err != nil {
		return fmt.Errorf("failed to schedule subtask: %w", err)
	}

	// Update subtask status
	subtask.Status = domain.TaskStatusScheduled
	subtask.UpdatedAt = time.Now()
	if err := w.db.WithContext(ctx).Save(subtask).Error; err != nil {
		return fmt.Errorf("failed to update subtask status: %w", err)
	}

	w.logger.Info("Subtask scheduled successfully",
		zap.String("subtask_id", subtask.ID),
	)

	return nil
}

// areDependenciesMet checks if all dependencies for a subtask are met
func (w *workflowEngine) areDependenciesMet(
	ctx context.Context,
	subtask *domain.Subtask,
	allSubtasks []domain.Subtask,
	subtaskDefToID map[string]string,
) bool {
	if len(subtask.Dependencies) == 0 {
		return true
	}

	// Build a map of subtask IDs to their status
	subtaskStatus := make(map[string]domain.TaskStatus)
	for _, st := range allSubtasks {
		subtaskStatus[st.ID] = st.Status
	}

	// Check if all dependencies are completed
	for _, depDefID := range subtask.Dependencies {
		depID, exists := subtaskDefToID[depDefID]
		if !exists {
			w.logger.Warn("Dependency subtask definition not found",
				zap.String("subtask_id", subtask.ID),
				zap.String("dependency_def_id", depDefID),
			)
			return false
		}

		status, exists := subtaskStatus[depID]
		if !exists || status != domain.TaskStatusCompleted {
			w.logger.Debug("Dependency not yet completed",
				zap.String("subtask_id", subtask.ID),
				zap.String("dependency_id", depID),
				zap.String("dependency_status", string(status)),
			)
			return false
		}
	}

	return true
}

// checkWorkflowCompletion checks if all subtasks are complete and updates workflow status
func (w *workflowEngine) checkWorkflowCompletion(
	ctx context.Context,
	workflowID string,
	subtasks []domain.Subtask,
) error {
	allCompleted := true
	anyFailed := false

	for _, subtask := range subtasks {
		switch subtask.Status {
		case domain.TaskStatusCompleted:
			// Continue checking
		case domain.TaskStatusFailed, domain.TaskStatusTimeout, domain.TaskStatusCancelled:
			anyFailed = true
			allCompleted = false
		default:
			allCompleted = false
		}
	}

	if allCompleted {
		w.logger.Info("All subtasks completed, marking workflow as completed",
			zap.String("workflow_id", workflowID),
		)

		// Aggregate results from all subtasks
		aggregatedResult := make(domain.JSONB)
		subtaskResults := make([]domain.JSONB, 0, len(subtasks))
		for _, subtask := range subtasks {
			if subtask.Result != nil {
				subtaskResults = append(subtaskResults, subtask.Result)
			}
		}
		aggregatedResult["subtask_results"] = subtaskResults

		// Update workflow task status and result
		if err := w.taskRepo.UpdateStatus(ctx, workflowID, domain.TaskStatusCompleted); err != nil {
			return fmt.Errorf("failed to update workflow status: %w", err)
		}

		if err := w.taskRepo.SaveResult(ctx, workflowID, aggregatedResult); err != nil {
			return fmt.Errorf("failed to save workflow result: %w", err)
		}

		now := time.Now()
		if err := w.taskRepo.SetCompletedAt(ctx, workflowID, now); err != nil {
			return fmt.Errorf("failed to set workflow completed_at: %w", err)
		}

		w.logger.Info("Workflow completed successfully",
			zap.String("workflow_id", workflowID),
		)
	} else if anyFailed {
		w.logger.Warn("Some subtasks failed, marking workflow as failed",
			zap.String("workflow_id", workflowID),
		)

		if err := w.taskRepo.UpdateStatus(ctx, workflowID, domain.TaskStatusFailed); err != nil {
			return fmt.Errorf("failed to update workflow status: %w", err)
		}
	}

	return nil
}
