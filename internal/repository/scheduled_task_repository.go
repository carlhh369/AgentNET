package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"gorm.io/gorm"
)

// scheduledTaskRepository implements the ScheduledTaskRepository interface
type scheduledTaskRepository struct {
	db *gorm.DB
}

// NewScheduledTaskRepository creates a new scheduled task repository
func NewScheduledTaskRepository(db *gorm.DB) domain.ScheduledTaskRepository {
	return &scheduledTaskRepository{db: db}
}

// Create creates a new scheduled task
func (r *scheduledTaskRepository) Create(ctx context.Context, scheduledTask *domain.ScheduledTask) error {
	if err := r.db.WithContext(ctx).Create(scheduledTask).Error; err != nil {
		return fmt.Errorf("failed to create scheduled task: %w", err)
	}
	return nil
}

// FindByID finds a scheduled task by ID
func (r *scheduledTaskRepository) FindByID(ctx context.Context, scheduledTaskID string) (*domain.ScheduledTask, error) {
	var scheduledTask domain.ScheduledTask
	if err := r.db.WithContext(ctx).
		Where("id = ?", scheduledTaskID).
		First(&scheduledTask).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("scheduled task not found: %s", scheduledTaskID)
		}
		return nil, fmt.Errorf("failed to find scheduled task: %w", err)
	}
	return &scheduledTask, nil
}

// FindByUserID finds scheduled tasks by user ID
func (r *scheduledTaskRepository) FindByUserID(ctx context.Context, userID string, limit, offset int) ([]*domain.ScheduledTask, error) {
	var scheduledTasks []*domain.ScheduledTask
	query := r.db.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&scheduledTasks).Error; err != nil {
		return nil, fmt.Errorf("failed to find scheduled tasks by user ID: %w", err)
	}

	return scheduledTasks, nil
}

// FindEnabled finds all enabled scheduled tasks
func (r *scheduledTaskRepository) FindEnabled(ctx context.Context) ([]*domain.ScheduledTask, error) {
	var scheduledTasks []*domain.ScheduledTask
	if err := r.db.WithContext(ctx).
		Where("enabled = ?", true).
		Find(&scheduledTasks).Error; err != nil {
		return nil, fmt.Errorf("failed to find enabled scheduled tasks: %w", err)
	}
	return scheduledTasks, nil
}

// FindDue finds scheduled tasks that are due to run
func (r *scheduledTaskRepository) FindDue(ctx context.Context, currentTime time.Time) ([]*domain.ScheduledTask, error) {
	var scheduledTasks []*domain.ScheduledTask
	if err := r.db.WithContext(ctx).
		Where("enabled = ? AND (next_run_at IS NULL OR next_run_at <= ?)", true, currentTime).
		Find(&scheduledTasks).Error; err != nil {
		return nil, fmt.Errorf("failed to find due scheduled tasks: %w", err)
	}
	return scheduledTasks, nil
}

// Update updates a scheduled task
func (r *scheduledTaskRepository) Update(ctx context.Context, scheduledTask *domain.ScheduledTask) error {
	result := r.db.WithContext(ctx).Save(scheduledTask)
	if result.Error != nil {
		return fmt.Errorf("failed to update scheduled task: %w", result.Error)
	}
	if result.RowsAffected == 0 {
		return fmt.Errorf("scheduled task not found: %s", scheduledTask.ID)
	}
	return nil
}

// UpdateLastRun updates the last run time and next run time
func (r *scheduledTaskRepository) UpdateLastRun(ctx context.Context, scheduledTaskID string, lastRunAt, nextRunAt time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&domain.ScheduledTask{}).
		Where("id = ?", scheduledTaskID).
		Updates(map[string]interface{}{
			"last_run_at": lastRunAt,
			"next_run_at": nextRunAt,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update last run: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("scheduled task not found: %s", scheduledTaskID)
	}

	return nil
}

// UpdateEnabled updates the enabled status
func (r *scheduledTaskRepository) UpdateEnabled(ctx context.Context, scheduledTaskID string, enabled bool) error {
	result := r.db.WithContext(ctx).
		Model(&domain.ScheduledTask{}).
		Where("id = ?", scheduledTaskID).
		Update("enabled", enabled)

	if result.Error != nil {
		return fmt.Errorf("failed to update enabled status: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("scheduled task not found: %s", scheduledTaskID)
	}

	return nil
}

// Delete deletes a scheduled task
func (r *scheduledTaskRepository) Delete(ctx context.Context, scheduledTaskID string) error {
	result := r.db.WithContext(ctx).
		Delete(&domain.ScheduledTask{}, "id = ?", scheduledTaskID)

	if result.Error != nil {
		return fmt.Errorf("failed to delete scheduled task: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("scheduled task not found: %s", scheduledTaskID)
	}

	return nil
}
