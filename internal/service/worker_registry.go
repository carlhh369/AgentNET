package service

import (
	"context"
	"fmt"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/google/uuid"
)

// WorkerRegistry handles worker registration
type WorkerRegistry interface {
	RegisterWorker(ctx context.Context, request *WorkerRegistrationRequest) (*WorkerRegistrationResponse, error)
	UpdateCapabilities(ctx context.Context, workerID string, capabilities *WorkerCapabilities) error
	ValidateCredentials(ctx context.Context, workerID string, token string) (bool, error)
}

// WorkerRegistrationRequest represents a worker registration request
type WorkerRegistrationRequest struct {
	AccountID    string              `json:"account_id" binding:"required"`
	Capabilities *WorkerCapabilities `json:"capabilities" binding:"required"`
	Metadata     map[string]interface{} `json:"metadata,omitempty"`
}

// WorkerCapabilities represents worker capabilities
type WorkerCapabilities struct {
	Tags             []string               `json:"tags" binding:"required"`
	Description      string                 `json:"description"`
	CustomAttributes map[string]interface{} `json:"custom_attributes,omitempty"`
}

// WorkerRegistrationResponse represents a worker registration response
type WorkerRegistrationResponse struct {
	WorkerID           string    `json:"worker_id"`
	Token              string    `json:"token"`
	ConnectionEndpoint string    `json:"connection_endpoint"`
	RegisteredAt       time.Time `json:"registered_at"`
}

type workerRegistry struct {
	workerRepo         domain.WorkerRepository
	jwtService         JWTService
	connectionEndpoint string
}

// NewWorkerRegistry creates a new worker registry
func NewWorkerRegistry(
	workerRepo domain.WorkerRepository,
	jwtService JWTService,
	connectionEndpoint string,
) WorkerRegistry {
	return &workerRegistry{
		workerRepo:         workerRepo,
		jwtService:         jwtService,
		connectionEndpoint: connectionEndpoint,
	}
}

// RegisterWorker registers a new worker
func (r *workerRegistry) RegisterWorker(ctx context.Context, request *WorkerRegistrationRequest) (*WorkerRegistrationResponse, error) {
	// Generate unique worker ID
	workerID := uuid.New().String()

	// Create worker entity
	now := time.Now()
	worker := &domain.Worker{
		ID:            workerID,
		AccountID:     request.AccountID,
		Status:        domain.WorkerStatusOffline,
		RegisteredAt:  now,
		LastHeartbeat: now,
	}

	// Convert capabilities to domain model
	capabilities := make([]domain.WorkerCapability, 0, len(request.Capabilities.Tags))
	for _, tag := range request.Capabilities.Tags {
		capability := domain.WorkerCapability{
			WorkerID:         workerID,
			Tag:              tag,
			Description:      request.Capabilities.Description,
			CustomAttributes: request.Capabilities.CustomAttributes,
		}
		capabilities = append(capabilities, capability)
	}
	worker.Capabilities = capabilities

	// Save worker to database
	if err := r.workerRepo.Create(ctx, worker); err != nil {
		return nil, fmt.Errorf("failed to create worker: %w", err)
	}

	// Generate JWT token
	token, err := r.jwtService.GenerateWorkerToken(workerID)
	if err != nil {
		return nil, fmt.Errorf("failed to generate token: %w", err)
	}

	// Return registration response
	response := &WorkerRegistrationResponse{
		WorkerID:           workerID,
		Token:              token,
		ConnectionEndpoint: r.connectionEndpoint,
		RegisteredAt:       now,
	}

	return response, nil
}

// UpdateCapabilities updates worker capabilities
func (r *workerRegistry) UpdateCapabilities(ctx context.Context, workerID string, capabilities *WorkerCapabilities) error {
	// Verify worker exists
	_, err := r.workerRepo.FindByID(ctx, workerID)
	if err != nil {
		return fmt.Errorf("worker not found: %w", err)
	}

	// Convert capabilities to domain model
	domainCapabilities := make([]domain.WorkerCapability, 0, len(capabilities.Tags))
	for _, tag := range capabilities.Tags {
		capability := domain.WorkerCapability{
			WorkerID:         workerID,
			Tag:              tag,
			Description:      capabilities.Description,
			CustomAttributes: capabilities.CustomAttributes,
		}
		domainCapabilities = append(domainCapabilities, capability)
	}

	// Update capabilities
	if err := r.workerRepo.UpdateCapabilities(ctx, workerID, domainCapabilities); err != nil {
		return fmt.Errorf("failed to update capabilities: %w", err)
	}

	return nil
}

// ValidateCredentials validates worker credentials
func (r *workerRegistry) ValidateCredentials(ctx context.Context, workerID string, token string) (bool, error) {
	// Validate JWT token
	claims, err := r.jwtService.ValidateWorkerToken(token)
	if err != nil {
		return false, fmt.Errorf("invalid token: %w", err)
	}

	// Verify worker ID matches
	if claims.WorkerID != workerID {
		return false, fmt.Errorf("worker ID mismatch")
	}

	// Verify worker exists in database
	_, err = r.workerRepo.FindByID(ctx, workerID)
	if err != nil {
		return false, fmt.Errorf("worker not found: %w", err)
	}

	return true, nil
}
