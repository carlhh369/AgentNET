package service

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/domain"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

// ConnectionStatus represents the status of a worker connection
type ConnectionStatus string

const (
	ConnectionStatusConnected     ConnectionStatus = "connected"
	ConnectionStatusDisconnected  ConnectionStatus = "disconnected"
	ConnectionStatusReconnecting  ConnectionStatus = "reconnecting"
)

// WorkerConnection represents a worker's WebSocket connection
type WorkerConnection struct {
	WorkerID      string
	Conn          *websocket.Conn
	Status        ConnectionStatus
	ConnectedAt   time.Time
	LastHeartbeat time.Time
	mu            sync.RWMutex
}

// WorkerConnectionManager manages worker WebSocket connections
type WorkerConnectionManager interface {
	Connect(ctx context.Context, workerID string, conn *websocket.Conn) error
	Disconnect(ctx context.Context, workerID string) error
	GetConnectionStatus(workerID string) ConnectionStatus
	GetConnection(workerID string) (*WorkerConnection, bool)
	HealthCheck(ctx context.Context) error
	StartHeartbeatMonitor(ctx context.Context)
	UpdateHeartbeat(ctx context.Context, workerID string) error
	SendMessage(workerID string, message interface{}) error
	BroadcastMessage(message interface{}) error
}

type workerConnectionManager struct {
	connections    map[string]*WorkerConnection
	mu             sync.RWMutex
	workerRepo     domain.WorkerRepository
	logger         *zap.Logger
	heartbeatInterval time.Duration
	heartbeatTimeout  time.Duration
}

// NewWorkerConnectionManager creates a new worker connection manager
func NewWorkerConnectionManager(
	workerRepo domain.WorkerRepository,
	logger *zap.Logger,
	heartbeatInterval time.Duration,
	heartbeatTimeout time.Duration,
) WorkerConnectionManager {
	return &workerConnectionManager{
		connections:       make(map[string]*WorkerConnection),
		workerRepo:        workerRepo,
		logger:            logger,
		heartbeatInterval: heartbeatInterval,
		heartbeatTimeout:  heartbeatTimeout,
	}
}

// Connect establishes a WebSocket connection for a worker
func (m *workerConnectionManager) Connect(ctx context.Context, workerID string, conn *websocket.Conn) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	// Check if worker already has a connection
	if existingConn, exists := m.connections[workerID]; exists {
		m.logger.Warn("Worker already connected, closing old connection",
			zap.String("worker_id", workerID),
		)
		existingConn.Conn.Close()
	}

	// Create new connection
	now := time.Now()
	workerConn := &WorkerConnection{
		WorkerID:      workerID,
		Conn:          conn,
		Status:        ConnectionStatusConnected,
		ConnectedAt:   now,
		LastHeartbeat: now,
	}

	m.connections[workerID] = workerConn

	// Update worker status in database
	if err := m.workerRepo.UpdateStatus(ctx, workerID, domain.WorkerStatusIdle); err != nil {
		m.logger.Error("Failed to update worker status",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update worker status: %w", err)
	}

	// Update last heartbeat
	if err := m.workerRepo.UpdateHeartbeat(ctx, workerID, now); err != nil {
		m.logger.Error("Failed to update worker heartbeat",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
	}

	m.logger.Info("Worker connected",
		zap.String("worker_id", workerID),
		zap.Time("connected_at", now),
	)

	return nil
}

// Disconnect closes a worker's WebSocket connection
func (m *workerConnectionManager) Disconnect(ctx context.Context, workerID string) error {
	m.mu.Lock()
	defer m.mu.Unlock()

	workerConn, exists := m.connections[workerID]
	if !exists {
		return fmt.Errorf("worker connection not found: %s", workerID)
	}

	// Close WebSocket connection
	if workerConn.Conn != nil {
		if err := workerConn.Conn.Close(); err != nil {
			m.logger.Error("Failed to close WebSocket connection",
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
		}
	}

	// Update connection status
	workerConn.mu.Lock()
	workerConn.Status = ConnectionStatusDisconnected
	workerConn.mu.Unlock()

	// Remove from connections map
	delete(m.connections, workerID)

	// Update worker status in database
	if err := m.workerRepo.UpdateStatus(ctx, workerID, domain.WorkerStatusOffline); err != nil {
		m.logger.Error("Failed to update worker status",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update worker status: %w", err)
	}

	m.logger.Info("Worker disconnected",
		zap.String("worker_id", workerID),
	)

	return nil
}

// GetConnectionStatus returns the connection status of a worker
func (m *workerConnectionManager) GetConnectionStatus(workerID string) ConnectionStatus {
	m.mu.RLock()
	defer m.mu.RUnlock()

	workerConn, exists := m.connections[workerID]
	if !exists {
		return ConnectionStatusDisconnected
	}

	workerConn.mu.RLock()
	defer workerConn.mu.RUnlock()
	return workerConn.Status
}

// GetConnection returns a worker's connection
func (m *workerConnectionManager) GetConnection(workerID string) (*WorkerConnection, bool) {
	m.mu.RLock()
	defer m.mu.RUnlock()

	conn, exists := m.connections[workerID]
	return conn, exists
}

// HealthCheck performs a health check on all connections
func (m *workerConnectionManager) HealthCheck(ctx context.Context) error {
	m.mu.RLock()
	connectionCount := len(m.connections)
	m.mu.RUnlock()

	m.logger.Info("Connection health check",
		zap.Int("active_connections", connectionCount),
	)

	return nil
}

// StartHeartbeatMonitor starts monitoring worker heartbeats
func (m *workerConnectionManager) StartHeartbeatMonitor(ctx context.Context) {
	ticker := time.NewTicker(m.heartbeatInterval)
	defer ticker.Stop()

	m.logger.Info("Starting heartbeat monitor",
		zap.Duration("interval", m.heartbeatInterval),
		zap.Duration("timeout", m.heartbeatTimeout),
	)

	for {
		select {
		case <-ctx.Done():
			m.logger.Info("Stopping heartbeat monitor")
			return
		case <-ticker.C:
			m.checkHeartbeats(ctx)
		}
	}
}

// checkHeartbeats checks for stale connections and disconnects them
func (m *workerConnectionManager) checkHeartbeats(ctx context.Context) {
	m.mu.RLock()
	workersToDisconnect := make([]string, 0)
	now := time.Now()

	for workerID, conn := range m.connections {
		conn.mu.RLock()
		timeSinceHeartbeat := now.Sub(conn.LastHeartbeat)
		conn.mu.RUnlock()

		if timeSinceHeartbeat > m.heartbeatTimeout {
			m.logger.Warn("Worker heartbeat timeout",
				zap.String("worker_id", workerID),
				zap.Duration("time_since_heartbeat", timeSinceHeartbeat),
			)
			workersToDisconnect = append(workersToDisconnect, workerID)
		}
	}
	m.mu.RUnlock()

	// Disconnect stale workers
	for _, workerID := range workersToDisconnect {
		if err := m.Disconnect(ctx, workerID); err != nil {
			m.logger.Error("Failed to disconnect stale worker",
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
		}
	}
}

// UpdateHeartbeat updates the last heartbeat time for a worker
func (m *workerConnectionManager) UpdateHeartbeat(ctx context.Context, workerID string) error {
	m.mu.RLock()
	workerConn, exists := m.connections[workerID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("worker connection not found: %s", workerID)
	}

	now := time.Now()
	workerConn.mu.Lock()
	workerConn.LastHeartbeat = now
	workerConn.mu.Unlock()

	// Update heartbeat in database
	if err := m.workerRepo.UpdateHeartbeat(ctx, workerID, now); err != nil {
		m.logger.Error("Failed to update worker heartbeat in database",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to update heartbeat: %w", err)
	}

	return nil
}

// SendMessage sends a message to a specific worker
func (m *workerConnectionManager) SendMessage(workerID string, message interface{}) error {
	m.mu.RLock()
	workerConn, exists := m.connections[workerID]
	m.mu.RUnlock()

	if !exists {
		return fmt.Errorf("worker connection not found: %s", workerID)
	}

	workerConn.mu.Lock()
	defer workerConn.mu.Unlock()

	if err := workerConn.Conn.WriteJSON(message); err != nil {
		m.logger.Error("Failed to send message to worker",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		return fmt.Errorf("failed to send message: %w", err)
	}

	return nil
}

// BroadcastMessage sends a message to all connected workers
func (m *workerConnectionManager) BroadcastMessage(message interface{}) error {
	m.mu.RLock()
	defer m.mu.RUnlock()

	var errors []error
	for workerID, workerConn := range m.connections {
		workerConn.mu.Lock()
		if err := workerConn.Conn.WriteJSON(message); err != nil {
			m.logger.Error("Failed to broadcast message to worker",
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
			errors = append(errors, err)
		}
		workerConn.mu.Unlock()
	}

	if len(errors) > 0 {
		return fmt.Errorf("failed to broadcast to %d workers", len(errors))
	}

	return nil
}
