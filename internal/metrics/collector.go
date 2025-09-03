package metrics

import (
	"sync"
	"time"

	"go-tasker/internal/queue"
	"go-tasker/internal/types"
	"go-tasker/internal/worker"
)

// Collector coleta e agrega métricas do sistema
type Collector struct {
	mu         sync.RWMutex
	startTime  time.Time
	tasks      map[string]*types.Task
	queue      *queue.TaskQueue
	workerPool *worker.WorkerPool
	stats      *types.Metrics
	history    []*types.Metrics
	maxHistory int
}

// NewCollector cria um novo coletor de métricas
func NewCollector(taskQueue *queue.TaskQueue, workerPool *worker.WorkerPool) *Collector {
	return &Collector{
		startTime:  time.Now(),
		tasks:      make(map[string]*types.Task),
		queue:      taskQueue,
		workerPool: workerPool,
		stats:      &types.Metrics{},
		history:    make([]*types.Metrics, 0),
		maxHistory: 100, // Mantém histórico das últimas 100 medições
	}
}

// AddTask adiciona uma nova tarefa ao coletor
func (c *Collector) AddTask(task *types.Task) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.tasks[task.ID] = task
	c.updateMetrics()
}

// UpdateTask atualiza uma tarefa existente
func (c *Collector) UpdateTask(task *types.Task) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if existingTask, exists := c.tasks[task.ID]; exists {
		// Atualiza a tarefa existente
		*existingTask = *task
	} else {
		// Adiciona nova tarefa se não existir
		c.tasks[task.ID] = task
	}

	c.updateMetrics()
}

// GetTask retorna uma tarefa específica
func (c *Collector) GetTask(id string) (*types.Task, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	task, exists := c.tasks[id]
	return task, exists
}

// GetAllTasks retorna todas as tarefas
func (c *Collector) GetAllTasks() []*types.Task {
	c.mu.RLock()
	defer c.mu.RUnlock()

	tasks := make([]*types.Task, 0, len(c.tasks))
	for _, task := range c.tasks {
		tasks = append(tasks, task)
	}
	return tasks
}

// GetMetrics retorna as métricas atuais
func (c *Collector) GetMetrics() *types.Metrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	// Retorna uma cópia das métricas atuais
	metrics := *c.stats
	return &metrics
}

// GetHistory retorna o histórico de métricas
func (c *Collector) GetHistory() []*types.Metrics {
	c.mu.RLock()
	defer c.mu.RUnlock()

	history := make([]*types.Metrics, len(c.history))
	copy(history, c.history)
	return history
}

// updateMetrics atualiza as métricas baseadas no estado atual
func (c *Collector) updateMetrics() {
	now := time.Now()

	// Conta tarefas por status
	pending := 0
	running := 0
	completed := 0
	failed := 0
	timeout := 0

	var totalDuration time.Duration
	var successCount int

	for _, task := range c.tasks {
		switch task.Status {
		case types.TaskStatusPending:
			pending++
		case types.TaskStatusRunning:
			running++
		case types.TaskStatusCompleted:
			completed++
			successCount++
			if task.Duration != nil {
				totalDuration += *task.Duration
			}
		case types.TaskStatusFailed:
			failed++
		case types.TaskStatusTimeout:
			timeout++
		}
	}

	// Calcula métricas da fila
	queueSize := c.queue.Size()
	queueCapacity := c.queue.Capacity()
	queueUtilization := c.queue.Utilization()

	// Obtém estatísticas do pool de workers
	poolStats := c.workerPool.GetStats()
	workerUtilization := c.workerPool.Utilization()

	// Calcula throughput (tarefas por segundo)
	uptime := now.Sub(c.startTime)
	var throughput float64
	if uptime > 0 {
		throughput = float64(completed+failed+timeout) / uptime.Seconds()
	}

	// Calcula duração média
	var avgDuration float64
	if successCount > 0 {
		avgDuration = totalDuration.Seconds() / float64(successCount)
	}

	// Calcula taxa de sucesso
	var successRate float64
	totalProcessed := completed + failed + timeout
	if totalProcessed > 0 {
		successRate = float64(successCount) / float64(totalProcessed) * 100
	}

	// Atualiza métricas
	c.stats = &types.Metrics{
		Timestamp:         now,
		QueueSize:         queueSize,
		QueueCapacity:     queueCapacity,
		ActiveWorkers:     poolStats.ActiveWorkers,
		TotalWorkers:      poolStats.TotalWorkers,
		TasksProcessed:    totalProcessed,
		TasksFailed:       failed + timeout,
		TasksPending:      pending,
		TasksRunning:      running,
		TasksCompleted:    completed,
		Throughput:        throughput,
		AvgDuration:       avgDuration,
		SuccessRate:       successRate,
		QueueUtilization:  queueUtilization,
		WorkerUtilization: workerUtilization,
	}

	// Adiciona ao histórico
	c.addToHistory(c.stats)
}

// addToHistory adiciona métricas ao histórico
func (c *Collector) addToHistory(metrics *types.Metrics) {
	c.history = append(c.history, metrics)

	// Mantém apenas as últimas medições
	if len(c.history) > c.maxHistory {
		c.history = c.history[1:]
	}
}

// GetSystemStatus retorna o status geral do sistema
func (c *Collector) GetSystemStatus() *types.SystemStatus {
	metrics := c.GetMetrics()
	uptime := time.Since(c.startTime)

	return &types.SystemStatus{
		Healthy: true, // Por enquanto sempre true
		Uptime:  uptime.String(),
		Version: "1.0.0",
		Metrics: *metrics,
	}
}

// Cleanup remove tarefas antigas para evitar vazamento de memória
func (c *Collector) Cleanup() {
	c.mu.Lock()
	defer c.mu.Unlock()

	now := time.Now()
	cutoff := now.Add(-24 * time.Hour) // Remove tarefas com mais de 24h

	for id, task := range c.tasks {
		if task.CreatedAt.Before(cutoff) {
			delete(c.tasks, id)
		}
	}

	c.updateMetrics()
}

// StartPeriodicUpdate inicia atualizações periódicas das métricas
func (c *Collector) StartPeriodicUpdate(interval time.Duration) {
	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			c.updateMetrics()
		}
	}()
}
