package database

import (
	"fmt"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"gorm.io/gorm"
)

// RunMigrations runs all database migrations
func RunMigrations(db *gorm.DB) error {
	// Auto migrate all models
	models := []interface{}{
		&domain.User{},
		&domain.Worker{},
		&domain.WorkerCapability{},
		&domain.Task{},
		&domain.Subtask{},
		&domain.WorkRecord{},
		&domain.ScheduledTask{},
	}

	if err := db.AutoMigrate(models...); err != nil {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// Create indexes for better query performance
	if err := createIndexes(db); err != nil {
		return fmt.Errorf("failed to create indexes: %w", err)
	}

	return nil
}

// createIndexes creates additional indexes for performance optimization
func createIndexes(db *gorm.DB) error {
	// Index for task queries by status and created_at
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_tasks_status_created_at 
		ON tasks(status, created_at DESC)
	`).Error; err != nil {
		return fmt.Errorf("failed to create task status index: %w", err)
	}

	// Index for task queries by user_id and status
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_tasks_user_status 
		ON tasks(user_id, status)
	`).Error; err != nil {
		return fmt.Errorf("failed to create task user status index: %w", err)
	}

	// Index for work record queries by worker_id and created_at
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_work_records_worker_created 
		ON work_records(worker_id, created_at DESC)
	`).Error; err != nil {
		return fmt.Errorf("failed to create work record worker index: %w", err)
	}

	// Index for work record queries by worker_id and status
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_work_records_worker_status 
		ON work_records(worker_id, status)
	`).Error; err != nil {
		return fmt.Errorf("failed to create work record status index: %w", err)
	}

	// Index for worker capability queries
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_worker_capabilities_tag 
		ON worker_capabilities(tag, worker_id)
	`).Error; err != nil {
		return fmt.Errorf("failed to create worker capability tag index: %w", err)
	}

	// Index for subtask queries by parent_task_id and status
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_subtasks_parent_status 
		ON subtasks(parent_task_id, status)
	`).Error; err != nil {
		return fmt.Errorf("failed to create subtask parent status index: %w", err)
	}

	// Index for scheduled task queries by user_id
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_scheduled_tasks_user 
		ON scheduled_tasks(user_id, created_at DESC)
	`).Error; err != nil {
		return fmt.Errorf("failed to create scheduled task user index: %w", err)
	}

	// Index for scheduled task queries by enabled and next_run_at
	if err := db.Exec(`
		CREATE INDEX IF NOT EXISTS idx_scheduled_tasks_enabled_next_run 
		ON scheduled_tasks(enabled, next_run_at)
	`).Error; err != nil {
		return fmt.Errorf("failed to create scheduled task enabled index: %w", err)
	}

	return nil
}
