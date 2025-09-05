package api

import (
	"fmt"
	"net/http"
	"sort"
	"strconv"
	"time"

	"go-tasker/internal/metrics"
	"go-tasker/internal/queue"
	"go-tasker/internal/types"
	"go-tasker/internal/worker"

	"github.com/gin-gonic/gin"
)

// Handlers contém todos os handlers da API
type Handlers struct {
	collector  *metrics.Collector
	queue      *queue.TaskQueue
	workerPool *worker.WorkerPool
}

// NewHandlers cria novos handlers
func NewHandlers(collector *metrics.Collector, queue *queue.TaskQueue, workerPool *worker.WorkerPool) *Handlers {
	return &Handlers{
		collector:  collector,
		queue:      queue,
		workerPool: workerPool,
	}
}

// CreateTask cria uma nova tarefa
func (h *Handlers) CreateTask(c *gin.Context) {
	var req types.TaskRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{
			"error": "Invalid request body: " + err.Error(),
		})
		return
	}

	// Valida a requisição
	if validationErrors := ValidateTaskRequest(req.ID); len(validationErrors) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Validation failed",
			"details": validationErrors,
		})
		return
	}

	// Verifica se a fila está cheia
	if h.queue.IsFull() {
		c.JSON(http.StatusTooManyRequests, gin.H{
			"error":          "Queue is full, please try again later",
			"queue_size":     h.queue.Size(),
			"queue_capacity": h.queue.Capacity(),
		})
		return
	}

	// Cria nova tarefa
	task := &types.Task{
		ID:        req.ID,
		Status:    types.TaskStatusPending,
		CreatedAt: time.Now(),
		Progress:  0,
	}

	// Adiciona à fila
	if err := h.queue.Enqueue(task); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": "Failed to enqueue task: " + err.Error(),
		})
		return
	}

	// Adiciona ao coletor de métricas
	h.collector.AddTask(task)

	// Retorna resposta de sucesso
	c.JSON(http.StatusOK, types.TaskResponse{
		Message: "Task created successfully",
		TaskID:  task.ID,
		Status:  string(task.Status),
	})
}

// GetTask retorna o status de uma tarefa específica
func (h *Handlers) GetTask(c *gin.Context) {
	taskID := c.Param("id")

	// Valida o ID da tarefa
	if validationErrors := ValidateTaskID(taskID); len(validationErrors) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid task ID",
			"details": validationErrors,
		})
		return
	}

	task, exists := h.collector.GetTask(taskID)
	if !exists {
		c.JSON(http.StatusNotFound, gin.H{
			"error": "Task not found",
		})
		return
	}

	c.JSON(http.StatusOK, task)
}

// GetAnalytics retorna as métricas completas do sistema
func (h *Handlers) GetAnalytics(c *gin.Context) {
	metrics := h.collector.GetMetrics()

	// Obtém todas as tarefas para mostrar no dashboard
	allTasks := h.collector.GetAllTasks()

	// Filtra tarefas ativas (pending, running)
	var activeTasks []*types.Task
	for _, task := range allTasks {
		if task.Status == types.TaskStatusPending || task.Status == types.TaskStatusRunning {
			activeTasks = append(activeTasks, task)
		}
	}

	// Adiciona informações adicionais
	response := gin.H{
		"metrics":           metrics,
		"queue_stats":       h.queue.Stats(),
		"worker_pool_stats": h.workerPool.GetStats(),
		"workers":           h.workerPool.GetWorkers(),
		"timestamp":         time.Now(),
		"active_tasks":      activeTasks,
		"total_tasks":       len(allTasks),
	}

	c.JSON(http.StatusOK, response)
}

// GetTimeline retorna a linha do tempo de eventos das tarefas
func (h *Handlers) GetTimeline(c *gin.Context) {
	allTasks := h.collector.GetAllTasks()

	// Cria linha do tempo com eventos
	var timeline []gin.H
	for _, task := range allTasks {
		// Evento de criação
		timeline = append(timeline, gin.H{
			"task_id":    task.ID,
			"event_type": "created",
			"timestamp":  task.CreatedAt,
			"message":    fmt.Sprintf("Tarefa %s criada", task.ID),
			"status":     task.Status,
			"progress":   task.Progress,
		})

		// Se a tarefa foi iniciada
		if task.Status == types.TaskStatusRunning || task.Status == types.TaskStatusCompleted || task.Status == types.TaskStatusFailed {
			if task.StartedAt != nil {
				timeline = append(timeline, gin.H{
					"task_id":    task.ID,
					"event_type": "started",
					"timestamp":  task.StartedAt,
					"message":    fmt.Sprintf("Tarefa %s iniciada", task.ID),
					"status":     task.Status,
					"progress":   task.Progress,
				})
			}
		}

		// Se a tarefa foi concluída
		if task.Status == types.TaskStatusCompleted {
			if task.CompletedAt != nil {
				timeline = append(timeline, gin.H{
					"task_id":    task.ID,
					"event_type": "completed",
					"timestamp":  task.CompletedAt,
					"message":    fmt.Sprintf("Tarefa %s concluída com sucesso", task.ID),
					"status":     task.Status,
					"progress":   100,
				})
			}
		}

		// Se a tarefa falhou
		if task.Status == types.TaskStatusFailed {
			if task.CompletedAt != nil {
				timeline = append(timeline, gin.H{
					"task_id":    task.ID,
					"event_type": "failed",
					"timestamp":  task.CompletedAt,
					"message":    fmt.Sprintf("Tarefa %s falhou: %s", task.ID, task.Error),
					"status":     task.Status,
					"progress":   task.Progress,
				})
			}
		}
	}

	// Ordena por timestamp (mais recente primeiro)
	sort.Slice(timeline, func(i, j int) bool {
		var timeI, timeJ time.Time
		
		// Trata tanto time.Time quanto *time.Time
		if t, ok := timeline[i]["timestamp"].(time.Time); ok {
			timeI = t
		} else if t, ok := timeline[i]["timestamp"].(*time.Time); ok && t != nil {
			timeI = *t
		}
		
		if t, ok := timeline[j]["timestamp"].(time.Time); ok {
			timeJ = t
		} else if t, ok := timeline[j]["timestamp"].(*time.Time); ok && t != nil {
			timeJ = *t
		}
		
		return timeI.After(timeJ)
	})

	c.JSON(http.StatusOK, gin.H{
		"timeline":     timeline,
		"total_events": len(timeline),
		"timestamp":    time.Now(),
	})
}

// GetSystemStatus retorna o status geral do sistema
func (h *Handlers) GetSystemStatus(c *gin.Context) {
	status := h.collector.GetSystemStatus()
	c.JSON(http.StatusOK, status)
}

// GetTasks retorna todas as tarefas (com paginação opcional)
func (h *Handlers) GetTasks(c *gin.Context) {
	// Parâmetros de paginação
	pageStr := c.DefaultQuery("page", "1")
	limitStr := c.DefaultQuery("limit", "50")

	page, err := strconv.Atoi(pageStr)
	if err != nil || page < 1 {
		page = 1
	}

	limit, err := strconv.Atoi(limitStr)
	if err != nil || limit < 1 || limit > 100 {
		limit = 50
	}

	// Valida parâmetros de paginação
	if validationErrors := ValidatePaginationParams(page, limit); len(validationErrors) > 0 {
		c.JSON(http.StatusBadRequest, gin.H{
			"error":   "Invalid pagination parameters",
			"details": validationErrors,
		})
		return
	}

	allTasks := h.collector.GetAllTasks()

	// Calcula paginação
	total := len(allTasks)
	start := (page - 1) * limit
	end := start + limit

	if start >= total {
		c.JSON(http.StatusOK, gin.H{
			"tasks": []types.Task{},
			"pagination": gin.H{
				"page":  page,
				"limit": limit,
				"total": total,
				"pages": 0,
			},
		})
		return
	}

	if end > total {
		end = total
	}

	// Aplica paginação
	tasks := allTasks[start:end]

	c.JSON(http.StatusOK, gin.H{
		"tasks": tasks,
		"pagination": gin.H{
			"page":  page,
			"limit": limit,
			"total": total,
			"pages": (total + limit - 1) / limit,
		},
	})
}

// GetQueueStatus retorna o status atual da fila
func (h *Handlers) GetQueueStatus(c *gin.Context) {
	queueStats := h.queue.Stats()

	c.JSON(http.StatusOK, gin.H{
		"queue": gin.H{
			"size":        h.queue.Size(),
			"capacity":    h.queue.Capacity(),
			"utilization": h.queue.Utilization(),
			"is_full":     h.queue.IsFull(),
			"is_empty":    h.queue.IsEmpty(),
		},
		"stats": queueStats,
	})
}

// GetWorkerPoolStatus retorna o status do pool de workers
func (h *Handlers) GetWorkerPoolStatus(c *gin.Context) {
	poolStats := h.workerPool.GetStats()
	workers := h.workerPool.GetWorkers()

	c.JSON(http.StatusOK, gin.H{
		"pool": gin.H{
			"total_workers":  poolStats.TotalWorkers,
			"active_workers": poolStats.ActiveWorkers,
			"idle_workers":   poolStats.IdleWorkers,
			"utilization":    h.workerPool.Utilization(),
		},
		"stats":   poolStats,
		"workers": workers,
	})
}

// HealthCheck retorna o status de saúde do sistema
func (h *Handlers) HealthCheck(c *gin.Context) {
	// Verifica se a fila está funcionando
	queueHealthy := h.queue != nil

	// Verifica se o pool de workers está funcionando
	workerPoolHealthy := h.workerPool != nil

	// Verifica se o coletor está funcionando
	collectorHealthy := h.collector != nil

	overallHealth := queueHealthy && workerPoolHealthy && collectorHealthy

	status := http.StatusOK
	if !overallHealth {
		status = http.StatusServiceUnavailable
	}

	c.JSON(status, gin.H{
		"healthy":   overallHealth,
		"timestamp": time.Now(),
		"components": gin.H{
			"queue":       queueHealthy,
			"worker_pool": workerPoolHealthy,
			"collector":   collectorHealthy,
		},
		"uptime": time.Since(h.collector.GetMetrics().Timestamp).String(),
	})
}
