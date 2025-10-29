package domain

import "errors"

// Task template errors
var (
	ErrInvalidTemplateID        = errors.New("invalid template ID")
	ErrInvalidTemplateName      = errors.New("invalid template name")
	ErrInvalidWorkerRedundancy  = errors.New("worker redundancy must be at least 1")
	ErrInvalidTimeout           = errors.New("timeout must be greater than 0")
	ErrInvalidErrorHandling     = errors.New("invalid error handling strategy")
	ErrEmptyWorkflow            = errors.New("workflow must contain at least one subtask")
	ErrInvalidSubtaskID         = errors.New("invalid subtask ID")
	ErrInvalidDependency        = errors.New("invalid dependency reference")
	ErrTemplateNotFound         = errors.New("template not found")
	ErrTemplateAlreadyExists    = errors.New("template already exists")
)

// Worker errors
var (
	ErrWorkerNotFound       = errors.New("worker not found")
	ErrWorkerTimeout        = errors.New("worker timeout")
	ErrWorkerDisconnected   = errors.New("worker disconnected")
	ErrNoAvailableWorkers   = errors.New("no available workers")
	ErrCapabilityMismatch   = errors.New("capability mismatch")
)

// Task errors
var (
	ErrTaskNotFound          = errors.New("task not found")
	ErrTaskValidationFailed  = errors.New("task validation failed")
	ErrTaskExecutionFailed   = errors.New("task execution failed")
	ErrTaskTimeout           = errors.New("task timeout")
	ErrInvalidTaskStatus     = errors.New("invalid task status")
	ErrMaxRetriesExceeded    = errors.New("max retries exceeded")
	ErrResourceExhausted     = errors.New("resource exhausted")
	ErrInvalidInput          = errors.New("invalid input")
)
