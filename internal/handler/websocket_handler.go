package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/service"
	"github.com/gin-gonic/gin"
	"github.com/gorilla/websocket"
	"go.uber.org/zap"
)

var upgrader = websocket.Upgrader{
	ReadBufferSize:  1024,
	WriteBufferSize: 1024,
	CheckOrigin: func(r *http.Request) bool {
		// TODO: Implement proper origin checking in production
		return true
	},
}

// WebSocketHandler handles WebSocket connections
type WebSocketHandler struct {
	connectionManager service.WorkerConnectionManager
	registry          service.WorkerRegistry
	executionMonitor  service.TaskExecutionMonitor
	logger            *zap.Logger
}

// NewWebSocketHandler creates a new WebSocket handler
func NewWebSocketHandler(
	connectionManager service.WorkerConnectionManager,
	registry service.WorkerRegistry,
	executionMonitor service.TaskExecutionMonitor,
	logger *zap.Logger,
) *WebSocketHandler {
	return &WebSocketHandler{
		connectionManager: connectionManager,
		registry:          registry,
		executionMonitor:  executionMonitor,
		logger:            logger,
	}
}

// HandleWorkerConnection handles WebSocket connections from workers
// GET /ws/workers?worker_id=xxx&token=xxx
func (h *WebSocketHandler) HandleWorkerConnection(c *gin.Context) {
	// Extract worker ID and token from query parameters
	workerID := c.Query("worker_id")
	token := c.Query("token")

	if workerID == "" || token == "" {
		h.logger.Error("Missing worker_id or token in WebSocket connection request")
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "worker_id and token are required",
		})
		return
	}

	// Validate credentials
	valid, err := h.registry.ValidateCredentials(c.Request.Context(), workerID, token)
	if err != nil || !valid {
		h.logger.Error("Invalid worker credentials",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		c.JSON(http.StatusUnauthorized, gin.H{
			"error": "Invalid credentials",
		})
		return
	}

	// Upgrade HTTP connection to WebSocket
	conn, err := upgrader.Upgrade(c.Writer, c.Request, nil)
	if err != nil {
		h.logger.Error("Failed to upgrade connection to WebSocket",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		return
	}

	// Register connection
	ctx := context.Background()
	if err := h.connectionManager.Connect(ctx, workerID, conn); err != nil {
		h.logger.Error("Failed to register worker connection",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		conn.Close()
		return
	}

	// Handle connection in a goroutine
	go h.handleConnection(workerID, conn)
}

// handleConnection manages the WebSocket connection lifecycle
func (h *WebSocketHandler) handleConnection(workerID string, conn *websocket.Conn) {
	defer func() {
		ctx := context.Background()
		if err := h.connectionManager.Disconnect(ctx, workerID); err != nil {
			h.logger.Error("Failed to disconnect worker",
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
		}
	}()

	// Set read deadline for ping/pong
	conn.SetReadDeadline(time.Now().Add(60 * time.Second))
	conn.SetPongHandler(func(string) error {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		return nil
	})

	// Start ping ticker
	pingTicker := time.NewTicker(30 * time.Second)
	defer pingTicker.Stop()

	// Channel for graceful shutdown
	done := make(chan struct{})

	// Read messages from worker
	go func() {
		defer close(done)
		for {
			messageType, message, err := conn.ReadMessage()
			if err != nil {
				if websocket.IsUnexpectedCloseError(err, websocket.CloseGoingAway, websocket.CloseAbnormalClosure) {
					h.logger.Error("WebSocket read error",
						zap.String("worker_id", workerID),
						zap.Error(err),
					)
				}
				return
			}

			if messageType == websocket.TextMessage || messageType == websocket.BinaryMessage {
				h.handleMessage(workerID, message)
			}
		}
	}()

	// Send periodic pings
	for {
		select {
		case <-done:
			return
		case <-pingTicker.C:
			if err := conn.WriteMessage(websocket.PingMessage, nil); err != nil {
				h.logger.Error("Failed to send ping",
					zap.String("worker_id", workerID),
					zap.Error(err),
				)
				return
			}
		}
	}
}

// MessageType represents the type of WebSocket message
type MessageType string

const (
	MessageTypeHeartbeat     MessageType = "heartbeat"
	MessageTypeTaskProgress  MessageType = "task_progress"
	MessageTypeTaskResult    MessageType = "task_result"
	MessageTypeTaskFailure   MessageType = "task_failure"
	MessageTypeStatusUpdate  MessageType = "status_update"
)

// WorkerMessage represents a message from a worker
type WorkerMessage struct {
	Type    MessageType            `json:"type"`
	Payload map[string]interface{} `json:"payload"`
}

// handleMessage processes messages received from workers
func (h *WebSocketHandler) handleMessage(workerID string, message []byte) {
	var msg WorkerMessage
	if err := json.Unmarshal(message, &msg); err != nil {
		h.logger.Error("Failed to unmarshal worker message",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
		return
	}

	ctx := context.Background()

	switch msg.Type {
	case MessageTypeHeartbeat:
		h.handleHeartbeat(ctx, workerID)
	case MessageTypeTaskProgress:
		h.handleTaskProgress(ctx, workerID, msg.Payload)
	case MessageTypeTaskResult:
		h.handleTaskResult(ctx, workerID, msg.Payload)
	case MessageTypeTaskFailure:
		h.handleTaskFailure(ctx, workerID, msg.Payload)
	case MessageTypeStatusUpdate:
		h.handleStatusUpdate(ctx, workerID, msg.Payload)
	default:
		h.logger.Warn("Unknown message type",
			zap.String("worker_id", workerID),
			zap.String("type", string(msg.Type)),
		)
	}
}

// handleHeartbeat processes heartbeat messages
func (h *WebSocketHandler) handleHeartbeat(ctx context.Context, workerID string) {
	if err := h.connectionManager.UpdateHeartbeat(ctx, workerID); err != nil {
		h.logger.Error("Failed to update heartbeat",
			zap.String("worker_id", workerID),
			zap.Error(err),
		)
	}
}

// handleTaskProgress processes task progress updates
func (h *WebSocketHandler) handleTaskProgress(ctx context.Context, workerID string, payload map[string]interface{}) {
	h.logger.Info("Received task progress",
		zap.String("worker_id", workerID),
		zap.Any("payload", payload),
	)

	// Extract task ID
	taskID, ok := payload["task_id"].(string)
	if !ok {
		h.logger.Error("Missing or invalid task_id in progress update",
			zap.String("worker_id", workerID),
		)
		return
	}

	// Extract progress information
	percentage, _ := payload["percentage"].(float64)
	message, _ := payload["message"].(string)

	progress := &service.TaskProgress{
		Percentage: int(percentage),
		Message:    message,
		Timestamp:  time.Now(),
	}

	// Update progress via execution monitor
	if h.executionMonitor != nil {
		if err := h.executionMonitor.UpdateProgress(ctx, taskID, workerID, progress); err != nil {
			h.logger.Error("Failed to update task progress",
				zap.String("task_id", taskID),
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
		}
	}
}

// handleTaskResult processes task completion results
func (h *WebSocketHandler) handleTaskResult(ctx context.Context, workerID string, payload map[string]interface{}) {
	h.logger.Info("Received task result",
		zap.String("worker_id", workerID),
		zap.Any("payload", payload),
	)

	// Extract task ID
	taskID, ok := payload["task_id"].(string)
	if !ok {
		h.logger.Error("Missing or invalid task_id in task result",
			zap.String("worker_id", workerID),
		)
		return
	}

	// Extract output
	output, ok := payload["output"].(map[string]interface{})
	if !ok {
		h.logger.Error("Missing or invalid output in task result",
			zap.String("worker_id", workerID),
		)
		return
	}

	result := &service.TaskResult{
		TaskID:      taskID,
		WorkerID:    workerID,
		Output:      output,
		CompletedAt: time.Now(),
	}

	// Handle completion via execution monitor
	if h.executionMonitor != nil {
		if err := h.executionMonitor.HandleCompletion(ctx, taskID, workerID, result); err != nil {
			h.logger.Error("Failed to handle task completion",
				zap.String("task_id", taskID),
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
		}
	}
}

// handleTaskFailure processes task failure notifications
func (h *WebSocketHandler) handleTaskFailure(ctx context.Context, workerID string, payload map[string]interface{}) {
	h.logger.Info("Received task failure",
		zap.String("worker_id", workerID),
		zap.Any("payload", payload),
	)

	// Extract task ID
	taskID, ok := payload["task_id"].(string)
	if !ok {
		h.logger.Error("Missing or invalid task_id in task failure",
			zap.String("worker_id", workerID),
		)
		return
	}

	// Extract error information
	errorCode, _ := payload["error_code"].(string)
	errorMessage, _ := payload["error_message"].(string)
	errorDetails, _ := payload["error_details"].(map[string]interface{})

	taskError := &service.TaskError{
		Code:    errorCode,
		Message: errorMessage,
		Details: errorDetails,
	}

	// Handle failure via execution monitor
	if h.executionMonitor != nil {
		if err := h.executionMonitor.HandleFailure(ctx, taskID, workerID, taskError); err != nil {
			h.logger.Error("Failed to handle task failure",
				zap.String("task_id", taskID),
				zap.String("worker_id", workerID),
				zap.Error(err),
			)
		}
	}
}

// handleStatusUpdate processes worker status updates
func (h *WebSocketHandler) handleStatusUpdate(ctx context.Context, workerID string, payload map[string]interface{}) {
	h.logger.Info("Received status update",
		zap.String("worker_id", workerID),
		zap.Any("payload", payload),
	)
	// TODO: Implement worker status update handling
}
