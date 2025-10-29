package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"gorm.io/gorm"
)

// workRecordRepository implements the WorkRecordRepository interface
type workRecordRepository struct {
	db *gorm.DB
}

// NewWorkRecordRepository creates a new work record repository
func NewWorkRecordRepository(db *gorm.DB) domain.WorkRecordRepository {
	return &workRecordRepository{db: db}
}

// Create creates a new work record
func (r *workRecordRepository) Create(ctx context.Context, record *domain.WorkRecord) error {
	if err := r.db.WithContext(ctx).Create(record).Error; err != nil {
		return fmt.Errorf("failed to create work record: %w", err)
	}
	return nil
}

// FindByWorkerID finds work records by worker ID with pagination
func (r *workRecordRepository) FindByWorkerID(ctx context.Context, workerID string, limit, offset int) ([]*domain.WorkRecord, error) {
	var records []*domain.WorkRecord
	query := r.db.WithContext(ctx).
		Where("worker_id = ?", workerID).
		Order("created_at DESC")

	if limit > 0 {
		query = query.Limit(limit)
	}

	if offset > 0 {
		query = query.Offset(offset)
	}

	if err := query.Find(&records).Error; err != nil {
		return nil, fmt.Errorf("failed to find work records by worker ID: %w", err)
	}

	return records, nil
}

// FindByTaskID finds work records by task ID
func (r *workRecordRepository) FindByTaskID(ctx context.Context, taskID string) ([]*domain.WorkRecord, error) {
	var records []*domain.WorkRecord
	if err := r.db.WithContext(ctx).
		Where("task_id = ?", taskID).
		Find(&records).Error; err != nil {
		return nil, fmt.Errorf("failed to find work records by task ID: %w", err)
	}
	return records, nil
}

// UpdateEndTime updates the end time and execution time for a work record
func (r *workRecordRepository) UpdateEndTime(ctx context.Context, recordID string, endTime time.Time, executionTime int) error {
	result := r.db.WithContext(ctx).
		Model(&domain.WorkRecord{}).
		Where("id = ?", recordID).
		Updates(map[string]interface{}{
			"end_time":       endTime,
			"execution_time": executionTime,
		})

	if result.Error != nil {
		return fmt.Errorf("failed to update end time: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("work record not found: %s", recordID)
	}

	return nil
}

// UpdateStatus updates the status of a work record
func (r *workRecordRepository) UpdateStatus(ctx context.Context, recordID string, status domain.TaskStatus) error {
	result := r.db.WithContext(ctx).
		Model(&domain.WorkRecord{}).
		Where("id = ?", recordID).
		Update("status", status)

	if result.Error != nil {
		return fmt.Errorf("failed to update work record status: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("work record not found: %s", recordID)
	}

	return nil
}

// GetWorkerStats gets statistics for a worker within a time range
func (r *workRecordRepository) GetWorkerStats(ctx context.Context, workerID string, startTime, endTime time.Time) (*domain.WorkerStats, error) {
	var stats domain.WorkerStats

	// Get total tasks
	var totalTasks int64
	if err := r.db.WithContext(ctx).
		Model(&domain.WorkRecord{}).
		Where("worker_id = ? AND created_at BETWEEN ? AND ?", workerID, startTime, endTime).
		Count(&totalTasks).Error; err != nil {
		return nil, fmt.Errorf("failed to count total tasks: %w", err)
	}
	stats.TotalTasks = int(totalTasks)

	// Get successful tasks
	var successfulTasks int64
	if err := r.db.WithContext(ctx).
		Model(&domain.WorkRecord{}).
		Where("worker_id = ? AND status = ? AND created_at BETWEEN ? AND ?",
			workerID, domain.TaskStatusCompleted, startTime, endTime).
		Count(&successfulTasks).Error; err != nil {
		return nil, fmt.Errorf("failed to count successful tasks: %w", err)
	}
	stats.SuccessfulTasks = int(successfulTasks)

	// Get failed tasks
	var failedTasks int64
	if err := r.db.WithContext(ctx).
		Model(&domain.WorkRecord{}).
		Where("worker_id = ? AND status IN ? AND created_at BETWEEN ? AND ?",
			workerID, []domain.TaskStatus{domain.TaskStatusFailed, domain.TaskStatusTimeout}, startTime, endTime).
		Count(&failedTasks).Error; err != nil {
		return nil, fmt.Errorf("failed to count failed tasks: %w", err)
	}
	stats.FailedTasks = int(failedTasks)

	// Get total execution time
	var totalExecutionTime *int
	if err := r.db.WithContext(ctx).
		Model(&domain.WorkRecord{}).
		Where("worker_id = ? AND created_at BETWEEN ? AND ?", workerID, startTime, endTime).
		Select("SUM(execution_time)").
		Scan(&totalExecutionTime).Error; err != nil {
		return nil, fmt.Errorf("failed to sum execution time: %w", err)
	}

	if totalExecutionTime != nil {
		stats.TotalExecutionTime = *totalExecutionTime
	}

	// Calculate average execution time
	if stats.TotalTasks > 0 {
		stats.AverageExecutionTime = float64(stats.TotalExecutionTime) / float64(stats.TotalTasks)
	}

	return &stats, nil
}
