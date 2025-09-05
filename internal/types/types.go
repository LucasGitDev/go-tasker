package types

import (
	"time"
)

// TaskStatus representa o status atual de uma tarefa
type TaskStatus string

const (
	TaskStatusPending   TaskStatus = "pending"
	TaskStatusRunning   TaskStatus = "running"
	TaskStatusCompleted TaskStatus = "completed"
	TaskStatusFailed    TaskStatus = "failed"
	TaskStatusTimeout   TaskStatus = "timeout"
)

// Task representa uma tarefa a ser executada
type Task struct {
	ID          string         `json:"id"`
	Status      TaskStatus     `json:"status"`
	CreatedAt   time.Time      `json:"created_at"`
	StartedAt   *time.Time     `json:"started_at,omitempty"`
	CompletedAt *time.Time     `json:"completed_at,omitempty"`
	Duration    *time.Duration `json:"duration,omitempty"`
	Progress    int            `json:"progress"` // 0-100
	Error       string         `json:"error,omitempty"`
	Checkpoints []Checkpoint   `json:"checkpoints,omitempty"`
}

// Checkpoint representa um ponto de progresso da tarefa
type Checkpoint struct {
	Timestamp time.Time `json:"timestamp"`
	Progress  int       `json:"progress"`
	Message   string    `json:"message"`
}

// Worker representa um worker do pool
type Worker struct {
	ID       string     `json:"id"`
	Status   string     `json:"status"` // "idle", "busy"
	TaskID   *string    `json:"task_id,omitempty"`
	Started  time.Time  `json:"started"`
	LastTask *time.Time `json:"last_task,omitempty"`
}

// TaskEvent representa um evento na linha do tempo de uma tarefa
type TaskEvent struct {
	TaskID    string    `json:"task_id"`
	EventType string    `json:"event_type"` // "created", "started", "checkpoint", "completed", "failed"
	Timestamp time.Time `json:"timestamp"`
	Message   string    `json:"message"`
	Progress  int       `json:"progress,omitempty"`
	WorkerID  string    `json:"worker_id,omitempty"`
	Duration  string    `json:"duration,omitempty"`
}

// TaskTimeline representa a linha do tempo completa de uma tarefa
type TaskTimeline struct {
	TaskID   string      `json:"task_id"`
	Events   []TaskEvent `json:"events"`
	Duration string      `json:"duration"`
	Status   TaskStatus  `json:"status"`
}

// Metrics representa as métricas agregadas do sistema
type Metrics struct {
	Timestamp         time.Time `json:"timestamp"`
	QueueSize         int       `json:"queue_size"`
	QueueCapacity     int       `json:"queue_capacity"`
	ActiveWorkers     int       `json:"active_workers"`
	TotalWorkers      int       `json:"total_workers"`
	TasksProcessed    int       `json:"tasks_processed"`
	TasksFailed       int       `json:"tasks_failed"`
	TasksPending      int       `json:"tasks_pending"`
	TasksRunning      int       `json:"tasks_running"`
	TasksCompleted    int       `json:"tasks_completed"`
	Throughput        float64   `json:"throughput"` // tasks per second
	AvgDuration       float64   `json:"avg_duration"`
	SuccessRate       float64   `json:"success_rate"`
	QueueUtilization  float64   `json:"queue_utilization"`  // percentage
	WorkerUtilization float64   `json:"worker_utilization"` // percentage
}

// TaskRequest representa a requisição para criar uma nova tarefa
type TaskRequest struct {
	ID string `json:"id" binding:"required"`
}

// TaskResponse representa a resposta da criação de uma tarefa
type TaskResponse struct {
	Message string `json:"message"`
	TaskID  string `json:"task_id"`
	Status  string `json:"status"`
}

// SystemStatus representa o status geral do sistema
type SystemStatus struct {
	Healthy bool    `json:"healthy"`
	Uptime  string  `json:"uptime"`
	Version string  `json:"version"`
	Metrics Metrics `json:"metrics"`
}

// MetricsCollector define a interface para coleta de métricas
type MetricsCollector interface {
	AddTask(task *Task)
	UpdateTask(task *Task)
	GetTask(taskID string) (*Task, bool)
	GetAllTasks() []*Task
	GetMetrics() *Metrics
	GetHistory() []*Metrics
	GetSystemStatus() *SystemStatus
	Cleanup()
	StartPeriodicUpdate(interval time.Duration)
}
