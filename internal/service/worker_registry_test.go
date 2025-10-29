package service

import (
	"context"
	"testing"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

// MockWorkerRepository is a mock implementation of WorkerRepository
type MockWorkerRepository struct {
	mock.Mock
}

func (m *MockWorkerRepository) Create(ctx context.Context, worker *domain.Worker) error {
	args := m.Called(ctx, worker)
	return args.Error(0)
}

func (m *MockWorkerRepository) FindByID(ctx context.Context, workerID string) (*domain.Worker, error) {
	args := m.Called(ctx, workerID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Worker), args.Error(1)
}

func (m *MockWorkerRepository) FindByAccountID(ctx context.Context, accountID string) (*domain.Worker, error) {
	args := m.Called(ctx, accountID)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*domain.Worker), args.Error(1)
}

func (m *MockWorkerRepository) UpdateStatus(ctx context.Context, workerID string, status domain.WorkerStatus) error {
	args := m.Called(ctx, workerID, status)
	return args.Error(0)
}

func (m *MockWorkerRepository) UpdateHeartbeat(ctx context.Context, workerID string, heartbeat time.Time) error {
	args := m.Called(ctx, workerID, heartbeat)
	return args.Error(0)
}

func (m *MockWorkerRepository) FindByStatus(ctx context.Context, status domain.WorkerStatus) ([]*domain.Worker, error) {
	args := m.Called(ctx, status)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Worker), args.Error(1)
}

func (m *MockWorkerRepository) FindByCapabilityTags(ctx context.Context, tags []string) ([]*domain.Worker, error) {
	args := m.Called(ctx, tags)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).([]*domain.Worker), args.Error(1)
}

func (m *MockWorkerRepository) UpdateCapabilities(ctx context.Context, workerID string, capabilities []domain.WorkerCapability) error {
	args := m.Called(ctx, workerID, capabilities)
	return args.Error(0)
}

func (m *MockWorkerRepository) Delete(ctx context.Context, workerID string) error {
	args := m.Called(ctx, workerID)
	return args.Error(0)
}

// MockJWTService is a mock implementation of JWTService
type MockJWTService struct {
	mock.Mock
}

func (m *MockJWTService) GenerateWorkerToken(workerID string) (string, error) {
	args := m.Called(workerID)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) GenerateUserToken(userID string, role string) (string, error) {
	args := m.Called(userID, role)
	return args.String(0), args.Error(1)
}

func (m *MockJWTService) ValidateWorkerToken(tokenString string) (*WorkerClaims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*WorkerClaims), args.Error(1)
}

func (m *MockJWTService) ValidateUserToken(tokenString string) (*UserClaims, error) {
	args := m.Called(tokenString)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*UserClaims), args.Error(1)
}

func TestWorkerRegistry_RegisterWorker(t *testing.T) {
	// Setup
	mockRepo := new(MockWorkerRepository)
	mockJWT := new(MockJWTService)
	registry := NewWorkerRegistry(mockRepo, mockJWT, "ws://localhost:8080/ws/workers")

	ctx := context.Background()
	request := &WorkerRegistrationRequest{
		AccountID: "account-123",
		Capabilities: &WorkerCapabilities{
			Tags:        []string{"python", "data-processing"},
			Description: "Python data processing worker",
		},
	}

	// Mock expectations
	mockRepo.On("Create", ctx, mock.AnythingOfType("*domain.Worker")).Return(nil)
	mockJWT.On("GenerateWorkerToken", mock.AnythingOfType("string")).Return("test-token", nil)

	// Execute
	response, err := registry.RegisterWorker(ctx, request)

	// Assert
	assert.NoError(t, err)
	assert.NotNil(t, response)
	assert.NotEmpty(t, response.WorkerID)
	assert.Equal(t, "test-token", response.Token)
	assert.Equal(t, "ws://localhost:8080/ws/workers", response.ConnectionEndpoint)
	assert.NotZero(t, response.RegisteredAt)

	mockRepo.AssertExpectations(t)
	mockJWT.AssertExpectations(t)
}

func TestWorkerRegistry_ValidateCredentials(t *testing.T) {
	// Setup
	mockRepo := new(MockWorkerRepository)
	mockJWT := new(MockJWTService)
	registry := NewWorkerRegistry(mockRepo, mockJWT, "ws://localhost:8080/ws/workers")

	ctx := context.Background()
	workerID := "worker-123"
	token := "valid-token"

	worker := &domain.Worker{
		ID:        workerID,
		AccountID: "account-123",
		Status:    domain.WorkerStatusOffline,
	}

	claims := &WorkerClaims{
		WorkerID: workerID,
	}

	// Mock expectations
	mockJWT.On("ValidateWorkerToken", token).Return(claims, nil)
	mockRepo.On("FindByID", ctx, workerID).Return(worker, nil)

	// Execute
	valid, err := registry.ValidateCredentials(ctx, workerID, token)

	// Assert
	assert.NoError(t, err)
	assert.True(t, valid)

	mockRepo.AssertExpectations(t)
	mockJWT.AssertExpectations(t)
}
