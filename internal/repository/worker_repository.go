package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"gorm.io/gorm"
)

// workerRepository implements the WorkerRepository interface
type workerRepository struct {
	db *gorm.DB
}

// NewWorkerRepository creates a new worker repository
func NewWorkerRepository(db *gorm.DB) domain.WorkerRepository {
	return &workerRepository{db: db}
}

// Create creates a new worker
func (r *workerRepository) Create(ctx context.Context, worker *domain.Worker) error {
	if err := r.db.WithContext(ctx).Create(worker).Error; err != nil {
		return fmt.Errorf("failed to create worker: %w", err)
	}
	return nil
}

// FindByID finds a worker by ID
func (r *workerRepository) FindByID(ctx context.Context, workerID string) (*domain.Worker, error) {
	var worker domain.Worker
	if err := r.db.WithContext(ctx).
		Preload("Capabilities").
		Where("id = ?", workerID).
		First(&worker).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("worker not found: %s", workerID)
		}
		return nil, fmt.Errorf("failed to find worker: %w", err)
	}
	return &worker, nil
}

// FindByAccountID finds a worker by account ID
func (r *workerRepository) FindByAccountID(ctx context.Context, accountID string) (*domain.Worker, error) {
	var worker domain.Worker
	if err := r.db.WithContext(ctx).
		Preload("Capabilities").
		Where("account_id = ?", accountID).
		First(&worker).Error; err != nil {
		if err == gorm.ErrRecordNotFound {
			return nil, fmt.Errorf("worker not found for account: %s", accountID)
		}
		return nil, fmt.Errorf("failed to find worker by account ID: %w", err)
	}
	return &worker, nil
}

// UpdateStatus updates the status of a worker
func (r *workerRepository) UpdateStatus(ctx context.Context, workerID string, status domain.WorkerStatus) error {
	result := r.db.WithContext(ctx).
		Model(&domain.Worker{}).
		Where("id = ?", workerID).
		Update("status", status)

	if result.Error != nil {
		return fmt.Errorf("failed to update worker status: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	return nil
}

// UpdateHeartbeat updates the last heartbeat time for a worker
func (r *workerRepository) UpdateHeartbeat(ctx context.Context, workerID string, heartbeat time.Time) error {
	result := r.db.WithContext(ctx).
		Model(&domain.Worker{}).
		Where("id = ?", workerID).
		Update("last_heartbeat", heartbeat)

	if result.Error != nil {
		return fmt.Errorf("failed to update worker heartbeat: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	return nil
}

// FindByStatus finds workers by status
func (r *workerRepository) FindByStatus(ctx context.Context, status domain.WorkerStatus) ([]*domain.Worker, error) {
	var workers []*domain.Worker
	if err := r.db.WithContext(ctx).
		Preload("Capabilities").
		Where("status = ?", status).
		Find(&workers).Error; err != nil {
		return nil, fmt.Errorf("failed to find workers by status: %w", err)
	}
	return workers, nil
}

// FindByCapabilityTags finds workers by capability tags
func (r *workerRepository) FindByCapabilityTags(ctx context.Context, tags []string) ([]*domain.Worker, error) {
	var workers []*domain.Worker

	// Find worker IDs that have all the required tags
	subQuery := r.db.Model(&domain.WorkerCapability{}).
		Select("worker_id").
		Where("tag IN ?", tags).
		Group("worker_id").
		Having("COUNT(DISTINCT tag) = ?", len(tags))

	if err := r.db.WithContext(ctx).
		Preload("Capabilities").
		Where("id IN (?)", subQuery).
		Find(&workers).Error; err != nil {
		return nil, fmt.Errorf("failed to find workers by capability tags: %w", err)
	}

	return workers, nil
}

// UpdateCapabilities updates the capabilities of a worker
func (r *workerRepository) UpdateCapabilities(ctx context.Context, workerID string, capabilities []domain.WorkerCapability) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete existing capabilities
		if err := tx.Where("worker_id = ?", workerID).Delete(&domain.WorkerCapability{}).Error; err != nil {
			return fmt.Errorf("failed to delete existing capabilities: %w", err)
		}

		// Insert new capabilities
		if len(capabilities) > 0 {
			for i := range capabilities {
				capabilities[i].WorkerID = workerID
			}
			if err := tx.Create(&capabilities).Error; err != nil {
				return fmt.Errorf("failed to create new capabilities: %w", err)
			}
		}

		return nil
	})
}

// Delete soft deletes a worker
func (r *workerRepository) Delete(ctx context.Context, workerID string) error {
	result := r.db.WithContext(ctx).Delete(&domain.Worker{}, "id = ?", workerID)

	if result.Error != nil {
		return fmt.Errorf("failed to delete worker: %w", result.Error)
	}

	if result.RowsAffected == 0 {
		return fmt.Errorf("worker not found: %s", workerID)
	}

	return nil
}
