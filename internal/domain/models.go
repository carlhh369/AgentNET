package domain

import (
	"database/sql/driver"
	"encoding/json"
	"time"

	"gorm.io/gorm"
)

// UserRole represents the role of a user
type UserRole string

const (
	UserRoleAdmin UserRole = "admin"
	UserRoleUser  UserRole = "user"
)

// User represents a user in the system
type User struct {
	ID        string    `gorm:"primaryKey;type:varchar(255)" json:"id"`
	AccountID string    `gorm:"type:varchar(255);not null;index" json:"account_id"`
	Role      UserRole  `gorm:"type:varchar(50);not null;default:'user'" json:"role"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// TableName specifies the table name for User
func (User) TableName() string {
	return "users"
}

// WorkerStatus represents the status of a worker
type WorkerStatus string

const (
	WorkerStatusIdle    WorkerStatus = "idle"
	WorkerStatusBusy    WorkerStatus = "busy"
	WorkerStatusOffline WorkerStatus = "offline"
)

// Worker represents a worker in the system
type Worker struct {
	ID            string             `gorm:"primaryKey;type:varchar(255)" json:"id"`
	AccountID     string             `gorm:"type:varchar(255);not null;index" json:"account_id"`
	Status        WorkerStatus       `gorm:"type:varchar(50);not null;default:'offline'" json:"status"`
	LastHeartbeat time.Time          `json:"last_heartbeat"`
	RegisteredAt  time.Time          `json:"registered_at"`
	CreatedAt     time.Time          `json:"created_at"`
	UpdatedAt     time.Time          `json:"updated_at"`
	DeletedAt     gorm.DeletedAt     `gorm:"index" json:"-"`
	Capabilities  []WorkerCapability `gorm:"foreignKey:WorkerID;constraint:OnDelete:CASCADE" json:"capabilities,omitempty"`
}

// TableName specifies the table name for Worker
func (Worker) TableName() string {
	return "workers"
}

// WorkerCapability represents a worker's capability
type WorkerCapability struct {
	ID               uint      `gorm:"primaryKey;autoIncrement" json:"id"`
	WorkerID         string    `gorm:"type:varchar(255);not null;index" json:"worker_id"`
	Tag              string    `gorm:"type:varchar(255);not null;index" json:"tag"`
	Description      string    `gorm:"type:text" json:"description"`
	CustomAttributes JSONB     `gorm:"type:jsonb" json:"custom_attributes"`
	CreatedAt        time.Time `json:"created_at"`
	UpdatedAt        time.Time `json:"updated_at"`
}

// TableName specifies the table name for WorkerCapability
func (WorkerCapability) TableName() string {
	return "worker_capabilities"
}

// TaskStatus represents the status of a task
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusScheduled TaskStatus = "scheduled"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusTimeout   TaskStatus = "timeout"
	TaskStatusCancelled TaskStatus = "cancelled"
)

// ErrorHandlingStrategy represents the error handling strategy
type ErrorHandlingStrategy string

const (
	ErrorHandlingRetry    ErrorHandlingStrategy = "retry"
	ErrorHandlingFailFast ErrorHandlingStrategy = "fail_fast"
	ErrorHandlingReassign ErrorHandlingStrategy = "reassign"
)

// Task represents a task in the system
type Task struct {
	ID              string                `gorm:"primaryKey;type:varchar(255)" json:"id"`
	UserID          string                `gorm:"type:varchar(255);not null;index" json:"user_id"`
	TemplateID      string                `gorm:"type:varchar(255);not null;index" json:"template_id"`
	Status          TaskStatus            `gorm:"type:varchar(50);not null;default:'pending'" json:"status"`
	Parameters      JSONB                 `gorm:"type:jsonb" json:"parameters"`
	AssignedWorkers StringArray           `gorm:"type:text[]" json:"assigned_workers"`
	Result          JSONB                 `gorm:"type:jsonb" json:"result"`
	ErrorHandling   ErrorHandlingStrategy `gorm:"type:varchar(50)" json:"error_handling"`
	RetryCount      int                   `gorm:"default:0" json:"retry_count"`
	Priority        int                   `gorm:"default:0;index" json:"priority"`
	Timeout         int                   `gorm:"default:3600" json:"timeout"` // in seconds
	CreatedAt       time.Time             `json:"created_at"`
	UpdatedAt       time.Time             `json:"updated_at"`
	CompletedAt     *time.Time            `json:"completed_at,omitempty"`
	Subtasks        []Subtask             `gorm:"foreignKey:ParentTaskID;constraint:OnDelete:CASCADE" json:"subtasks,omitempty"`
}

// TableName specifies the table name for Task
func (Task) TableName() string {
	return "tasks"
}

// Subtask represents a subtask in a workflow
type Subtask struct {
	ID           string      `gorm:"primaryKey;type:varchar(255)" json:"id"`
	ParentTaskID string      `gorm:"type:varchar(255);not null;index" json:"parent_task_id"`
	TemplateID   string      `gorm:"type:varchar(255);not null" json:"template_id"`
	Status       TaskStatus  `gorm:"type:varchar(50);not null;default:'pending'" json:"status"`
	Dependencies StringArray `gorm:"type:text[]" json:"dependencies"`
	Parameters   JSONB       `gorm:"type:jsonb" json:"parameters"`
	Result       JSONB       `gorm:"type:jsonb" json:"result"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
	CompletedAt  *time.Time  `json:"completed_at,omitempty"`
}

// TableName specifies the table name for Subtask
func (Subtask) TableName() string {
	return "subtasks"
}

// WorkRecord represents a work record for a worker
type WorkRecord struct {
	ID            string     `gorm:"primaryKey;type:varchar(255)" json:"id"`
	WorkerID      string     `gorm:"type:varchar(255);not null;index" json:"worker_id"`
	TaskID        string     `gorm:"type:varchar(255);not null;index" json:"task_id"`
	StartTime     time.Time  `json:"start_time"`
	EndTime       *time.Time `json:"end_time,omitempty"`
	Status        TaskStatus `gorm:"type:varchar(50);not null" json:"status"`
	ExecutionTime int        `json:"execution_time"` // in seconds
	CreatedAt     time.Time  `json:"created_at"`
	UpdatedAt     time.Time  `json:"updated_at"`
}

// TableName specifies the table name for WorkRecord
func (WorkRecord) TableName() string {
	return "work_records"
}

// ScheduledTask represents a scheduled task with cron configuration
type ScheduledTask struct {
	ID           string                 `gorm:"primaryKey;type:varchar(255)" json:"id"`
	UserID       string                 `gorm:"type:varchar(255);not null;index" json:"user_id"`
	TemplateID   string                 `gorm:"type:varchar(255);not null;index" json:"template_id"`
	Name         string                 `gorm:"type:varchar(255);not null" json:"name"`
	CronSchedule string                 `gorm:"type:varchar(255);not null" json:"cron_schedule"`
	Parameters   JSONB                  `gorm:"type:jsonb" json:"parameters"`
	Priority     int                    `gorm:"default:0" json:"priority"`
	Enabled      bool                   `gorm:"default:true" json:"enabled"`
	LastRunAt    *time.Time             `json:"last_run_at,omitempty"`
	NextRunAt    *time.Time             `json:"next_run_at,omitempty"`
	CreatedAt    time.Time              `json:"created_at"`
	UpdatedAt    time.Time              `json:"updated_at"`
}

// TableName specifies the table name for ScheduledTask
func (ScheduledTask) TableName() string {
	return "scheduled_tasks"
}

// JSONB is a custom type for PostgreSQL JSONB
type JSONB map[string]interface{}

// Value implements the driver.Valuer interface
func (j JSONB) Value() (driver.Value, error) {
	if j == nil {
		return nil, nil
	}
	return json.Marshal(j)
}

// Scan implements the sql.Scanner interface
func (j *JSONB) Scan(value interface{}) error {
	if value == nil {
		*j = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, j)
}

// StringArray is a custom type for PostgreSQL text array
type StringArray []string

// Value implements the driver.Valuer interface
func (s StringArray) Value() (driver.Value, error) {
	if s == nil {
		return nil, nil
	}
	return json.Marshal(s)
}

// Scan implements the sql.Scanner interface
func (s *StringArray) Scan(value interface{}) error {
	if value == nil {
		*s = nil
		return nil
	}
	bytes, ok := value.([]byte)
	if !ok {
		return nil
	}
	return json.Unmarshal(bytes, s)
}
