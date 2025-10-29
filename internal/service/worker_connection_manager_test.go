package service

import (
	"context"
	"testing"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/gorilla/websocket"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"go.uber.org/zap"
)

func TestWorkerConnectionManager_Connect(t *testing.T) {
	// Setup
	mockRepo := new(MockWorkerRepository)
	logger := zap.NewNop()
	manager := NewWorkerConnectionManager(mockRepo, logger, 30*time.Second, 90*time.Second)

	ctx := context.Background()
	workerID := "worker-123"

	// Mock expectations
	mockRepo.On("UpdateStatus", ctx, workerID, domain.WorkerStatusIdle).Return(nil)
	mockRepo.On("UpdateHeartbeat", ctx, workerID, mock.AnythingOfType("time.Time")).Return(nil)

	// Create a mock WebSocket connection (nil is acceptable for this test)
	var mockConn *websocket.Conn

	// Execute
	err := manager.Connect(ctx, workerID, mockConn)

	// Assert
	assert.NoError(t, err)
	status := manager.GetConnectionStatus(workerID)
	assert.Equal(t, ConnectionStatusConnected, status)

	mockRepo.AssertExpectations(t)
}

func TestWorkerConnectionManager_Disconnect(t *testing.T) {
	// Setup
	mockRepo := new(MockWorkerRepository)
	logger := zap.NewNop()
	manager := NewWorkerConnectionManager(mockRepo, logger, 30*time.Second, 90*time.Second)

	ctx := context.Background()
	workerID := "worker-123"

	// First connect the worker
	mockRepo.On("UpdateStatus", ctx, workerID, domain.WorkerStatusIdle).Return(nil)
	mockRepo.On("UpdateHeartbeat", ctx, workerID, mock.AnythingOfType("time.Time")).Return(nil)

	var mockConn *websocket.Conn
	err := manager.Connect(ctx, workerID, mockConn)
	assert.NoError(t, err)

	// Mock expectations for disconnect
	mockRepo.On("UpdateStatus", ctx, workerID, domain.WorkerStatusOffline).Return(nil)

	// Execute disconnect
	err = manager.Disconnect(ctx, workerID)

	// Assert
	assert.NoError(t, err)
	status := manager.GetConnectionStatus(workerID)
	assert.Equal(t, ConnectionStatusDisconnected, status)

	mockRepo.AssertExpectations(t)
}

func TestWorkerConnectionManager_GetConnectionStatus(t *testing.T) {
	// Setup
	mockRepo := new(MockWorkerRepository)
	logger := zap.NewNop()
	manager := NewWorkerConnectionManager(mockRepo, logger, 30*time.Second, 90*time.Second)

	// Test non-existent worker
	status := manager.GetConnectionStatus("non-existent")
	assert.Equal(t, ConnectionStatusDisconnected, status)
}

func TestWorkerConnectionManager_UpdateHeartbeat(t *testing.T) {
	// Setup
	mockRepo := new(MockWorkerRepository)
	logger := zap.NewNop()
	manager := NewWorkerConnectionManager(mockRepo, logger, 30*time.Second, 90*time.Second)

	ctx := context.Background()
	workerID := "worker-123"

	// First connect the worker
	mockRepo.On("UpdateStatus", ctx, workerID, domain.WorkerStatusIdle).Return(nil)
	mockRepo.On("UpdateHeartbeat", ctx, workerID, mock.AnythingOfType("time.Time")).Return(nil).Times(2)

	var mockConn *websocket.Conn
	err := manager.Connect(ctx, workerID, mockConn)
	assert.NoError(t, err)

	// Execute heartbeat update
	err = manager.UpdateHeartbeat(ctx, workerID)

	// Assert
	assert.NoError(t, err)
	mockRepo.AssertExpectations(t)
}

func TestWorkerConnectionManager_HealthCheck(t *testing.T) {
	// Setup
	mockRepo := new(MockWorkerRepository)
	logger := zap.NewNop()
	manager := NewWorkerConnectionManager(mockRepo, logger, 30*time.Second, 90*time.Second)

	ctx := context.Background()

	// Execute
	err := manager.HealthCheck(ctx)

	// Assert
	assert.NoError(t, err)
}
