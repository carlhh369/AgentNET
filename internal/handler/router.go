package handler

import (
	"github.com/gin-gonic/gin"
)

// SetupRoutes configures all HTTP routes
func SetupRoutes(router *gin.Engine, workerHandler *WorkerHandler, wsHandler *WebSocketHandler, stateHandler *WorkerStateHandler, taskHandler *TaskHandler, scheduledTaskHandler *ScheduledTaskHandler, accountHandler *AccountHandler, authHandler *AuthHandler, authMiddleware *AuthMiddleware) {
	// API v1 routes
	api := router.Group("/api")
	{
		// Authentication routes (public)
		auth := api.Group("/auth")
		{
			auth.POST("/register", authHandler.RegisterUser)
			auth.POST("/login", authHandler.LoginUser)
		}
		// Worker routes
		workers := api.Group("/workers")
		{
			// Public worker registration endpoint
			workers.POST("/register", workerHandler.RegisterWorker)
			
			// Protected worker endpoints (require worker authentication)
			workers.PUT("/:workerId/capabilities", authMiddleware.WorkerAuthMiddleware(), workerHandler.UpdateCapabilities)
			
			// Worker state routes (require authentication)
			workers.GET("/available", authMiddleware.OptionalAuth(), stateHandler.GetAvailableWorkers)
			workers.GET("/status/:status", authMiddleware.OptionalAuth(), stateHandler.GetWorkersByStatus)
			workers.GET("/:workerId/state", authMiddleware.OptionalAuth(), stateHandler.GetWorkerState)
			workers.PUT("/:workerId/state", authMiddleware.WorkerAuthMiddleware(), stateHandler.UpdateWorkerState)
			workers.POST("/:workerId/state/refresh", authMiddleware.WorkerAuthMiddleware(), stateHandler.RefreshWorkerState)

			// Worker account routes (require worker authentication)
			workers.GET("/:workerId/account", authMiddleware.WorkerAuthMiddleware(), accountHandler.GetWorkerAccount)
		}

		// Task routes (require user authentication)
		tasks := api.Group("/tasks")
		tasks.Use(authMiddleware.UserAuthMiddleware())
		{
			tasks.POST("", taskHandler.SubmitTask)
			tasks.GET("/:taskId", taskHandler.GetTask)
			tasks.POST("/:taskId/cancel", taskHandler.CancelTask)
		}

		// Scheduled task routes (require user authentication)
		scheduledTasks := api.Group("/scheduled-tasks")
		scheduledTasks.Use(authMiddleware.UserAuthMiddleware())
		{
			scheduledTasks.POST("", scheduledTaskHandler.CreateScheduledTask)
			scheduledTasks.GET("", scheduledTaskHandler.ListScheduledTasks)
			scheduledTasks.GET("/:scheduledTaskId", scheduledTaskHandler.GetScheduledTask)
			scheduledTasks.PUT("/:scheduledTaskId", scheduledTaskHandler.UpdateScheduledTask)
			scheduledTasks.DELETE("/:scheduledTaskId", scheduledTaskHandler.DeleteScheduledTask)
			scheduledTasks.POST("/:scheduledTaskId/enable", scheduledTaskHandler.EnableScheduledTask)
			scheduledTasks.POST("/:scheduledTaskId/disable", scheduledTaskHandler.DisableScheduledTask)
		}

		// User account routes (require user authentication)
		users := api.Group("/users")
		{
			users.GET("/:userId/account", authMiddleware.UserAuthMiddleware(), accountHandler.GetUserAccount)
		}

		// Admin routes (require admin role)
		admin := api.Group("/admin")
		admin.Use(authMiddleware.UserAuthMiddleware(), authMiddleware.RequireRole("admin"))
		{
			// Admin can view all workers
			admin.GET("/workers", stateHandler.GetWorkersByStatus)
			// Admin can view all tasks
			admin.GET("/tasks", taskHandler.GetTask)
		}
	}

	// WebSocket routes (authentication handled in the handler)
	ws := router.Group("/ws")
	{
		ws.GET("/workers", wsHandler.HandleWorkerConnection)
	}

	// Health check endpoint (public)
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{
			"status": "healthy",
		})
	})
}
