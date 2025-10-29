package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"go.uber.org/zap"
)

// ResultAggregator aggregates results from multiple workers for a task
type ResultAggregator interface {
	// AddResult adds a worker's result for a task
	AddResult(ctx context.Context, taskID string, workerID string, result map[string]interface{}) error

	// IsComplete checks if all expected results have been collected for a task
	IsComplete(ctx context.Context, taskID string) (bool, error)

	// Aggregate aggregates all collected results for a task
	Aggregate(ctx context.Context, taskID string) (*AggregatedResult, error)

	// Clear removes all stored results for a task (cleanup after aggregation)
	Clear(ctx context.Context, taskID string) error
}

// AggregatedResult represents the aggregated result from multiple workers
type AggregatedResult struct {
	TaskID           string                   `json:"task_id"`
	Results          []WorkerResult           `json:"results"`
	AggregatedOutput map[string]interface{}   `json:"aggregated_output"`
	CompletedAt      time.Time                `json:"completed_at"`
}

// WorkerResult represents a single worker's result
type WorkerResult struct {
	WorkerID      string                 `json:"worker_id"`
	Output        map[string]interface{} `json:"output"`
	ExecutionTime int                    `json:"execution_time"` // in seconds
	CompletedAt   time.Time              `json:"completed_at"`
}

type resultAggregator struct {
	taskRepo       domain.TaskRepository
	workRecordRepo domain.WorkRecordRepository
	logger         *zap.Logger
	
	// In-memory storage for collecting results
	// Key: taskID, Value: map of workerID to result
	resultStore map[string]map[string]*WorkerResult
	mu          sync.RWMutex
}

// ResultAggregatorConfig holds configuration for result aggregator
type ResultAggregatorConfig struct {
	TaskRepo       domain.TaskRepository
	WorkRecordRepo domain.WorkRecordRepository
	Logger         *zap.Logger
}

// NewResultAggregator creates a new result aggregator
func NewResultAggregator(config ResultAggregatorConfig) (ResultAggregator, error) {
	if config.TaskRepo == nil {
		return nil, fmt.Errorf("task repository cannot be nil")
	}
	if config.WorkRecordRepo == nil {
		return nil, fmt.Errorf("work record repository cannot be nil")
	}
	if config.Logger == nil {
		return nil, fmt.Errorf("logger cannot be nil")
	}

	return &resultAggregator{
		taskRepo:       config.TaskRepo,
		workRecordRepo: config.WorkRecordRepo,
		logger:         config.Logger,
		resultStore:    make(map[string]map[string]*WorkerResult),
	}, nil
}

// AddResult adds a worker's result for a task
func (r *resultAggregator) AddResult(ctx context.Context, taskID string, workerID string, result map[string]interface{}) error {
	r.logger.Info("Adding worker result",
		zap.String("task_id", taskID),
		zap.String("worker_id", workerID),
	)

	// Verify task exists
	task, err := r.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		r.logger.Error("Failed to find task",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to find task: %w", err)
	}

	// Verify worker is assigned to this task
	workerAssigned := false
	for _, assignedWorker := range task.AssignedWorkers {
		if assignedWorker == workerID {
			workerAssigned = true
			break
		}
	}

	if !workerAssigned {
		r.logger.Warn("Worker not assigned to task",
			zap.String("task_id", taskID),
			zap.String("worker_id", workerID),
		)
		return fmt.Errorf("worker %s is not assigned to task %s", workerID, taskID)
	}

	// Get work record to calculate execution time
	workRecords, err := r.workRecordRepo.FindByTaskID(ctx, taskID)
	if err != nil {
		r.logger.Error("Failed to get work records",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to get work records: %w", err)
	}

	var executionTime int
	var startTime time.Time
	for _, record := range workRecords {
		if record.WorkerID == workerID {
			executionTime = record.ExecutionTime
			startTime = record.StartTime
			break
		}
	}

	// Store result in memory
	r.mu.Lock()
	defer r.mu.Unlock()

	if r.resultStore[taskID] == nil {
		r.resultStore[taskID] = make(map[string]*WorkerResult)
	}

	r.resultStore[taskID][workerID] = &WorkerResult{
		WorkerID:      workerID,
		Output:        result,
		ExecutionTime: executionTime,
		CompletedAt:   time.Now(),
	}

	r.logger.Info("Worker result added",
		zap.String("task_id", taskID),
		zap.String("worker_id", workerID),
		zap.Int("execution_time", executionTime),
		zap.Int("total_results", len(r.resultStore[taskID])),
	)

	// Log start time if available
	if !startTime.IsZero() {
		r.logger.Debug("Work record details",
			zap.String("task_id", taskID),
			zap.String("worker_id", workerID),
			zap.Time("start_time", startTime),
		)
	}

	return nil
}

// IsComplete checks if all expected results have been collected for a task
func (r *resultAggregator) IsComplete(ctx context.Context, taskID string) (bool, error) {
	// Get task to check assigned workers
	task, err := r.taskRepo.FindByID(ctx, taskID)
	if err != nil {
		r.logger.Error("Failed to find task",
			zap.String("task_id", taskID),
			zap.Error(err),
		)
		return false, fmt.Errorf("failed to find task: %w", err)
	}

	expectedWorkerCount := len(task.AssignedWorkers)
	if expectedWorkerCount == 0 {
		r.logger.Warn("Task has no assigned workers",
			zap.String("task_id", taskID),
		)
		return false, nil
	}

	// Check collected results
	r.mu.RLock()
	defer r.mu.RUnlock()

	collectedResults, exists := r.resultStore[taskID]
	if !exists {
		r.logger.Debug("No results collected yet",
			zap.String("task_id", taskID),
		)
		return false, nil
	}

	collectedCount := len(collectedResults)
	isComplete := collectedCount >= expectedWorkerCount

	r.logger.Debug("Checking task completion",
		zap.String("task_id", taskID),
		zap.Int("expected_workers", expectedWorkerCount),
		zap.Int("collected_results", collectedCount),
		zap.Bool("is_complete", isComplete),
	)

	return isComplete, nil
}

// Aggregate aggregates all collected results for a task
func (r *resultAggregator) Aggregate(ctx context.Context, taskID string) (*AggregatedResult, error) {
	r.logger.Info("Aggregating results",
		zap.String("task_id", taskID),
	)

	// Check if all results are collected
	isComplete, err := r.IsComplete(ctx, taskID)
	if err != nil {
		return nil, fmt.Errorf("failed to check completion: %w", err)
	}

	if !isComplete {
		r.logger.Warn("Cannot aggregate incomplete results",
			zap.String("task_id", taskID),
		)
		return nil, fmt.Errorf("not all results have been collected for task %s", taskID)
	}

	// Get collected results
	r.mu.RLock()
	collectedResults := r.resultStore[taskID]
	r.mu.RUnlock()

	if collectedResults == nil || len(collectedResults) == 0 {
		r.logger.Error("No results found for task",
			zap.String("task_id", taskID),
		)
		return nil, fmt.Errorf("no results found for task %s", taskID)
	}

	// Build results array
	results := make([]WorkerResult, 0, len(collectedResults))
	for _, workerResult := range collectedResults {
		results = append(results, *workerResult)
	}

	// Aggregate outputs
	aggregatedOutput := r.aggregateOutputs(results)

	aggregatedResult := &AggregatedResult{
		TaskID:           taskID,
		Results:          results,
		AggregatedOutput: aggregatedOutput,
		CompletedAt:      time.Now(),
	}

	r.logger.Info("Results aggregated successfully",
		zap.String("task_id", taskID),
		zap.Int("worker_count", len(results)),
	)

	return aggregatedResult, nil
}

// Clear removes all stored results for a task
func (r *resultAggregator) Clear(ctx context.Context, taskID string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.resultStore[taskID]; exists {
		delete(r.resultStore, taskID)
		r.logger.Info("Cleared results for task",
			zap.String("task_id", taskID),
		)
	}

	return nil
}

// aggregateOutputs combines outputs from multiple workers
// This is a simple implementation that collects all outputs in an array
// More sophisticated aggregation logic can be implemented based on requirements
func (r *resultAggregator) aggregateOutputs(results []WorkerResult) map[string]interface{} {
	aggregated := make(map[string]interface{})

	// If only one worker, return its output directly
	if len(results) == 1 {
		aggregated["output"] = results[0].Output
		aggregated["worker_id"] = results[0].WorkerID
		aggregated["execution_time"] = results[0].ExecutionTime
		return aggregated
	}

	// For multiple workers, collect all outputs
	outputs := make([]map[string]interface{}, 0, len(results))
	totalExecutionTime := 0
	workerIDs := make([]string, 0, len(results))

	for _, result := range results {
		outputs = append(outputs, result.Output)
		totalExecutionTime += result.ExecutionTime
		workerIDs = append(workerIDs, result.WorkerID)
	}

	aggregated["outputs"] = outputs
	aggregated["worker_ids"] = workerIDs
	aggregated["worker_count"] = len(results)
	aggregated["total_execution_time"] = totalExecutionTime
	aggregated["average_execution_time"] = totalExecutionTime / len(results)

	return aggregated
}
