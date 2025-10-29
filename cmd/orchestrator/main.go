package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/decentralized-agent-scheduler/orchestrator/internal/config"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/handler"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/database"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/kafka"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/logger"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/infrastructure/redis"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/repository"
	"github.com/decentralized-agent-scheduler/orchestrator/internal/service"
	"github.com/gin-gonic/gin"
)

func main() {
	// Initialize logger
	log := logger.NewLogger()
	log.Info("Starting Orchestrator...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration", "error", err)
	}

	// Initialize database
	db, err := database.NewDatabase(cfg.Database)
	if err != nil {
		log.Fatal("Failed to initialize database", "error", err)
	}
	defer db.Close()

	// Run database migrations
	log.Info("Running database migrations...")
	if err := database.RunMigrations(db.DB); err != nil {
		log.Fatal("Failed to run database migrations", "error", err)
	}
	log.Info("Database migrations completed successfully")

	// Initialize Redis
	redisClient, err := redis.NewRedisClient(cfg.Redis)
	if err != nil {
		log.Fatal("Failed to initialize Redis", "error", err)
	}
	defer redisClient.Close()

	// Initialize Kafka
	kafkaClient, err := kafka.NewKafkaClient(cfg.Kafka)
	if err != nil {
		log.Fatal("Failed to initialize Kafka", "error", err)
	}
	defer kafkaClient.Close()

	log.Info("All infrastructure components initialized successfully")

	// Initialize repositories
	userRepo := repository.NewUserRepository(db.DB)
	workerRepo := repository.NewWorkerRepository(db.DB)
	taskRepo := repository.NewTaskRepository(db.DB)
	scheduledTaskRepo := repository.NewScheduledTaskRepository(db.DB)

	// Initialize services
	jwtService := service.NewJWTService(cfg.JWT.Secret, cfg.JWT.Expiration)
	connectionEndpoint := fmt.Sprintf("ws://%s:%d/ws/workers", cfg.Server.Host, cfg.Server.Port)
	workerRegistry := service.NewWorkerRegistry(workerRepo, jwtService, connectionEndpoint)
	
	// Initialize worker state manager
	workerStateManager := service.NewWorkerStateManager(redisClient, workerRepo, log.Logger)
	
	// Initialize connection manager with heartbeat settings
	heartbeatInterval := 30 * time.Second
	heartbeatTimeout := 90 * time.Second
	connectionManager := service.NewWorkerConnectionManager(workerRepo, log.Logger, heartbeatInterval, heartbeatTimeout)

	// Initialize task template registry
	templateRegistry := service.NewTaskTemplateRegistry()
	
	// Initialize task submission service
	taskSubmissionService := service.NewTaskSubmissionService(taskRepo, templateRegistry, kafkaClient)
	
	// Initialize scheduled task service
	scheduledTaskService := service.NewScheduledTaskService(scheduledTaskRepo, taskSubmissionService, templateRegistry)
	
	// Start scheduled task service
	scheduledTaskService.Start()
	defer scheduledTaskService.Stop()

	// Initialize work record repository
	workRecordRepo := repository.NewWorkRecordRepository(db.DB)
	
	// Initialize task result service
	taskResultService, err := service.NewTaskResultService(service.TaskResultServiceConfig{
		TaskRepo:       taskRepo,
		WorkRecordRepo: workRecordRepo,
		Logger:         log.Logger,
	})
	if err != nil {
		log.Fatal("Failed to initialize task result service", "error", err)
	}
	
	// Initialize task execution monitor
	executionMonitor, err := service.NewTaskExecutionMonitor(service.TaskExecutionMonitorConfig{
		TaskRepo:             taskRepo,
		WorkRecordRepo:       workRecordRepo,
		StateManager:         workerStateManager,
		TemplateRegistry:     templateRegistry,
		TaskScheduler:        nil, // Will be set later if needed for retry/reassign
		Logger:               log.Logger,
		TimeoutCheckInterval: 30 * time.Second,
	})
	if err != nil {
		log.Fatal("Failed to initialize task execution monitor", "error", err)
	}

	// Start heartbeat monitor in background
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	go connectionManager.StartHeartbeatMonitor(ctx)

	// Initialize account query service
	accountQueryService := service.NewAccountQueryService(taskRepo, workRecordRepo, workerRepo)

	// Initialize auth service
	authService := service.NewAuthService(userRepo, jwtService)

	// Initialize handlers
	workerHandler := handler.NewWorkerHandler(workerRegistry, log.Logger)
	wsHandler := handler.NewWebSocketHandler(connectionManager, workerRegistry, executionMonitor, log.Logger)
	stateHandler := handler.NewWorkerStateHandler(workerStateManager, log.Logger)
	taskHandler := handler.NewTaskHandler(taskSubmissionService, taskResultService)
	scheduledTaskHandler := handler.NewScheduledTaskHandler(scheduledTaskService)
	accountHandler := handler.NewAccountHandler(accountQueryService, jwtService)
	authHandler := handler.NewAuthHandler(authService, log.Logger)
	authMiddleware := handler.NewAuthMiddleware(jwtService)

	// Setup HTTP server
	gin.SetMode(gin.ReleaseMode)
	router := gin.New()
	router.Use(gin.Recovery())
	
	// Setup routes
	handler.SetupRoutes(router, workerHandler, wsHandler, stateHandler, taskHandler, scheduledTaskHandler, accountHandler, authHandler, authMiddleware)

	// Create HTTP server
	serverAddr := fmt.Sprintf("%s:%d", cfg.Server.Host, cfg.Server.Port)
	srv := &http.Server{
		Addr:    serverAddr,
		Handler: router,
	}

	// Start HTTP server in a goroutine
	go func() {
		log.Info("Starting HTTP server", "address", serverAddr)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal("Failed to start HTTP server", "error", err)
		}
	}()

	log.Info("Orchestrator started successfully")

	// Wait for interrupt signal
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, os.Interrupt, syscall.SIGTERM)
	<-sigChan

	log.Info("Shutting down Orchestrator...")

	// Cancel heartbeat monitor
	cancel()

	// Graceful shutdown
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Error("Server forced to shutdown", "error", err)
	}

	log.Info("Orchestrator stopped")
}
