package service

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/redis"
	"go.uber.org/zap"
)

const (
	// Redis key prefixes
	workerStateKeyPrefix = "worker:state:"
	workerListKeyPrefix  = "worker:list:"
	
	// Cache expiration time
	workerStateTTL = 24 * time.Hour
)

// WorkerState represents the cached state of a worker
type WorkerState struct {
	WorkerID      string                 `json:"worker_id"`
	Status        domain.WorkerStatus    `json:"status"`
	Capabilities  *WorkerCapabilities    `json:"capabilities"`
	CurrentTaskID string                 `json:"current_task_id,omitempty"`
	LastHeartbeat time.Time              `json:"last_heartbeat"`
	UpdatedAt     time.Time              `json:"updated_at"`
}

// WorkerStateManager manages worker states using Redis cache
type WorkerStateManager interface {
	// GetState retrieves the state of a worker
	GetState(ctx context.Context, workerID string) (*WorkerState, error)
	
	// SetState updates the state of a worker
	SetState(ctx context.Context, workerID string, status domain.WorkerStatus) error
	
	// SetStateWithTask updates the state of a worker with task assignment
	SetStateWithTask(ctx context.Context, workerID string, status domain.WorkerStatus, taskID string) error
	
	// GetAvailableWorkers returns a list of available worker IDs
	GetAvailableWorkers(ctx context.Context, capabilities *WorkerCapabilities) ([]string, error)
	
	// GetWorkersByStatus returns workers filtered by status
	GetWorkersByStatus(ctx context.Context, status domain.WorkerStatus) ([]string, error)
	
	// RefreshWorkerState refreshes worker state from database to cache
	RefreshWorkerState(ctx context.Context, workerID string) error
	
	// RemoveWorkerState removes worker state from cache
	RemoveWorkerState(ctx context.Context, workerID string) error
}

type workerStateManager struct {
	redisClient *redis.RedisClient
	workerRepo  domain.WorkerRepository
	logger      *zap.Logger
}

// NewWorkerStateManager creates a new worker state manager
func NewWorkerStateManager(
	redisClient *redis.RedisClient,
	workerRepo domain.WorkerRepository,
	logger *zap.Logger,
) WorkerStateManager {
	return &workerStateManager{
		redisClient: redisClient,
		workerRepo:  workerRepo,
		logger:      logger,
	}
}

// GetState retrieves the state of a worker from cache or database
func (m *workerStateManager) GetState(ctx context.Context, workerID string) (*WorkerState, error) {
	// Try to get from cache first
	key := workerStateKeyPrefix + workerID
	data, err := m.redisClient.Get(ctx, key)
	
	if err == nil && data != "" {
		// Parse cached state
		var state WorkerState
		if err := json.Unmarshal([]byte(data), &state); err != nil {
			m.logger.Error("Failed to unmarshal worker state from cache",
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
			// Fall through to database lookup
		} else {
			return &state, nil
		}
	}
	
	// Cache miss or error, fetch from database
	worker, err := m.workerRepo.FindByID(ctx, workerID)
	if err != nil {
		return nil, fmt.Errorf("worker not found: %w", err)
	}
	
	// Convert to WorkerState
	state := &WorkerState{
		WorkerID:      worker.ID,
		Status:        worker.Status,
		LastHeartbeat: worker.LastHeartbeat,
		UpdatedAt:     worker.UpdatedAt,
	}
	
	// Convert capabilities
	if len(worker.Capabilities) > 0 {
		tags := make([]string, 0, len(worker.Capabilities))
		var description string
		var customAttrs map[string]interface{}
		
		for _, cap := range worker.Capabilities {
			tags = append(tags, cap.Tag)
			if description == "" {
				description = cap.Description
			}
			if customAttrs == nil && cap.CustomAttributes != nil {
				customAttrs = cap.CustomAttributes
			}
		}
		
		state.Capabilities = &WorkerCapabilities{
			Tags:             tags,
			Description:      description,
			CustomAttributes: customAttrs,
		}
	}
	
	// Cache the state
	if err := m.cacheWorkerState(ctx, state); err != nil {
		m.logger.Warn("Failed to cache worker state",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
	}
	
	return state, nil
}

// SetState updates the state of a worker
func (m *workerStateManager) SetState(ctx context.Context, workerID string, status domain.WorkerStatus) error {
	return m.SetStateWithTask(ctx, workerID, status, "")
}

// SetStateWithTask updates the state of a worker with task assignment
func (m *workerStateManager) SetStateWithTask(ctx context.Context, workerID string, status domain.WorkerStatus, taskID string) error {
	// Update status in database
	if err := m.workerRepo.UpdateStatus(ctx, workerID, status); err != nil {
		return fmt.Errorf("failed to update worker status in database: %w", err)
	}
	
	// Get current state from cache or database
	state, err := m.GetState(ctx, workerID)
	if err != nil {
		return fmt.Errorf("failed to get worker state: %w", err)
	}
	
	// Update state fields
	state.Status = status
	state.CurrentTaskID = taskID
	state.UpdatedAt = time.Now()
	
	// Update cache
	if err := m.cacheWorkerState(ctx, state); err != nil {
		m.logger.Error("Failed to update worker state in cache",
			zap.String("worker_id", workerID),
			zap.String("status", string(status)),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update cache: %w", err)
	}
	
	// Update status-based lists
	if err := m.updateWorkerStatusLists(ctx, workerID, status); err != nil {
		m.logger.Warn("Failed to update worker status lists",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
	}
	
	m.logger.Info("Worker state updated",
		zap.String("worker_id", workerID),
		zap.String("status", string(status)),
		zap.String("task_id", taskID),
	)
	
	return nil
}

// GetAvailableWorkers returns a list of available (idle) worker IDs
func (m *workerStateManager) GetAvailableWorkers(ctx context.Context, capabilities *WorkerCapabilities) ([]string, error) {
	// Get all idle workers
	idleWorkers, err := m.GetWorkersByStatus(ctx, domain.WorkerStatusIdle)
	if err != nil {
		return nil, fmt.Errorf("failed to get idle workers: %w", err)
	}
	
	// If no capability filter, return all idle workers
	if capabilities == nil || len(capabilities.Tags) == 0 {
		return idleWorkers, nil
	}
	
	// Filter by capabilities
	matchedWorkers := make([]string, 0)
	for _, workerID := range idleWorkers {
		state, err := m.GetState(ctx, workerID)
		if err != nil {
			m.logger.Warn("Failed to get worker state",
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
			continue
		}
		
		// Check if worker has required capabilities
		if m.hasRequiredCapabilities(state.Capabilities, capabilities.Tags) {
			matchedWorkers = append(matchedWorkers, workerID)
		}
	}
	
	return matchedWorkers, nil
}

// GetWorkersByStatus returns workers filtered by status
func (m *workerStateManager) GetWorkersByStatus(ctx context.Context, status domain.WorkerStatus) ([]string, error) {
	// Try to get from cache first
	listKey := workerListKeyPrefix + string(status)
	members, err := m.redisClient.SMembers(ctx, listKey).Result()
	
	if err == nil && len(members) > 0 {
		return members, nil
	}
	
	// Cache miss, fetch from database
	workers, err := m.workerRepo.FindByStatus(ctx, status)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch workers by status: %w", err)
	}
	
	workerIDs := make([]string, 0, len(workers))
	for _, worker := range workers {
		workerIDs = append(workerIDs, worker.ID)
	}
	
	// Cache the list
	if len(workerIDs) > 0 {
		if err := m.redisClient.SAdd(ctx, listKey, workerIDs).Err(); err != nil {
			m.logger.Warn("Failed to cache worker status list",
				zap.String("status", string(status)),
				zap.Error(err),
			)
		}
		// Set expiration
		m.redisClient.Expire(ctx, listKey, workerStateTTL)
	}
	
	return workerIDs, nil
}

// RefreshWorkerState refreshes worker state from database to cache
func (m *workerStateManager) RefreshWorkerState(ctx context.Context, workerID string) error {
	// Fetch from database
	worker, err := m.workerRepo.FindByID(ctx, workerID)
	if err != nil {
		return fmt.Errorf("worker not found: %w", err)
	}
	
	// Convert to WorkerState
	state := &WorkerState{
		WorkerID:      worker.ID,
		Status:        worker.Status,
		LastHeartbeat: worker.LastHeartbeat,
		UpdatedAt:     worker.UpdatedAt,
	}
	
	// Convert capabilities
	if len(worker.Capabilities) > 0 {
		tags := make([]string, 0, len(worker.Capabilities))
		var description string
		var customAttrs map[string]interface{}
		
		for _, cap := range worker.Capabilities {
			tags = append(tags, cap.Tag)
			if description == "" {
				description = cap.Description
			}
			if customAttrs == nil && cap.CustomAttributes != nil {
				customAttrs = cap.CustomAttributes
			}
		}
		
		state.Capabilities = &WorkerCapabilities{
			Tags:             tags,
			Description:      description,
			CustomAttributes: customAttrs,
		}
	}
	
	// Update cache
	if err := m.cacheWorkerState(ctx, state); err != nil {
		return fmt.Errorf("failed to cache worker state: %w", err)
	}
	
	// Update status lists
	if err := m.updateWorkerStatusLists(ctx, workerID, worker.Status); err != nil {
		m.logger.Warn("Failed to update worker status lists",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
	}
	
	m.logger.Info("Worker state refreshed",
		zap.String("worker_id", workerID),
	)
	
	return nil
}

// RemoveWorkerState removes worker state from cache
func (m *workerStateManager) RemoveWorkerState(ctx context.Context, workerID string) error {
	// Get current state to know which status list to update
	state, err := m.GetState(ctx, workerID)
	if err != nil {
		m.logger.Warn("Failed to get worker state before removal",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
	}
	
	// Remove from cache
	key := workerStateKeyPrefix + workerID
	if err := m.redisClient.Delete(ctx, key); err != nil {
		return fmt.Errorf("failed to remove worker state from cache: %w", err)
	}
	
	// Remove from status lists
	if state != nil {
		listKey := workerListKeyPrefix + string(state.Status)
		if err := m.redisClient.SRem(ctx, listKey, workerID).Err(); err != nil {
			m.logger.Warn("Failed to remove worker from status list",
				zap.String("worker_id", workerID),
				zap.String("status", string(state.Status)),
				zap.Error(err),
			)
		}
	}
	
	m.logger.Info("Worker state removed from cache",
		zap.String("worker_id", workerID),
	)
	
	return nil
}

// cacheWorkerState caches worker state in Redis
func (m *workerStateManager) cacheWorkerState(ctx context.Context, state *WorkerState) error {
	key := workerStateKeyPrefix + state.WorkerID
	
	data, err := json.Marshal(state)
	if err != nil {
		return fmt.Errorf("failed to marshal worker state: %w", err)
	}
	
	if err := m.redisClient.Set(ctx, key, string(data), workerStateTTL); err != nil {
		return fmt.Errorf("failed to set worker state in cache: %w", err)
	}
	
	return nil
}

// updateWorkerStatusLists updates the Redis sets that track workers by status
func (m *workerStateManager) updateWorkerStatusLists(ctx context.Context, workerID string, newStatus domain.WorkerStatus) error {
	// Remove from all status lists
	statuses := []domain.WorkerStatus{
		domain.WorkerStatusIdle,
		domain.WorkerStatusBusy,
		domain.WorkerStatusOffline,
	}
	
	for _, status := range statuses {
		listKey := workerListKeyPrefix + string(status)
		if status == newStatus {
			// Add to new status list
			if err := m.redisClient.SAdd(ctx, listKey, workerID).Err(); err != nil {
				return fmt.Errorf("failed to add worker to status list: %w", err)
			}
			m.redisClient.Expire(ctx, listKey, workerStateTTL)
		} else {
			// Remove from other status lists
			m.redisClient.SRem(ctx, listKey, workerID)
		}
	}
	
	return nil
}

// hasRequiredCapabilities checks if worker has all required capability tags
func (m *workerStateManager) hasRequiredCapabilities(workerCaps *WorkerCapabilities, requiredTags []string) bool {
	if workerCaps == nil || len(workerCaps.Tags) == 0 {
		return false
	}
	
	// Create a set of worker tags for quick lookup
	workerTagSet := make(map[string]bool)
	for _, tag := range workerCaps.Tags {
		workerTagSet[tag] = true
	}
	
	// Check if all required tags are present
	for _, requiredTag := range requiredTags {
		if !workerTagSet[requiredTag] {
			return false
		}
	}
	
	return true
}
