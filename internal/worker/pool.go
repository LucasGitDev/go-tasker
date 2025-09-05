package worker

import (
	"fmt"
	"log"
	"sync"
	"time"

	"go-tasker/internal/types"
)

// WorkerPool gerencia um pool de workers
type WorkerPool struct {
	workers     []*Worker
	queue       chan *types.Task
	collector   types.MetricsCollector
	config      *PoolConfig
	mu          sync.RWMutex
	started     bool
	stopChan    chan bool
	activeTasks int // Contador de tarefas ativas
	taskLimit   int // Limite de tarefas simultâneas
}

// PoolConfig configurações do pool de workers
type PoolConfig struct {
	PoolSize      int           `json:"pool_size"`
	TaskTimeout   time.Duration `json:"task_timeout"`
	IdleTimeout   time.Duration `json:"idle_timeout"`
	MaxRetries    int           `json:"max_retries"`
	RetryBackoff  time.Duration `json:"retry_backoff"`
	MaxConcurrent int           `json:"max_concurrent"` // Máximo de tarefas simultâneas
}

// PoolStats estatísticas do pool de workers
type PoolStats struct {
	TotalWorkers    int           `json:"total_workers"`
	ActiveWorkers   int           `json:"active_workers"`
	IdleWorkers     int           `json:"idle_workers"`
	TasksProcessed  int           `json:"tasks_processed"`
	TasksFailed     int           `json:"tasks_failed"`
	AvgTaskDuration time.Duration `json:"avg_task_duration"`
	ActiveTasks     int           `json:"active_tasks"`
	TaskLimit       int           `json:"task_limit"`
}

// NewWorkerPool cria um novo pool de workers
func NewWorkerPool(config *PoolConfig, collector types.MetricsCollector) *WorkerPool {
	// Define limite padrão se não especificado
	if config.MaxConcurrent <= 0 {
		config.MaxConcurrent = config.PoolSize * 2 // 2x o número de workers
	}

	pool := &WorkerPool{
		workers:   make([]*Worker, 0, config.PoolSize),
		queue:     make(chan *types.Task, config.MaxConcurrent*2), // Buffer para a fila
		collector: collector,
		config:    config,
		stopChan:  make(chan bool),
		taskLimit: config.MaxConcurrent,
	}

	// Cria os workers
	for i := 0; i < config.PoolSize; i++ {
		workerID := fmt.Sprintf("worker-%d", i)
		worker := NewWorker(workerID, pool.queue, collector)
		pool.workers = append(pool.workers, worker)
	}

	return pool
}

// Start inicia todos os workers do pool
func (p *WorkerPool) Start() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.started {
		log.Println("⚠️ Pool de workers já está rodando")
		return
	}

	log.Printf("🚀 Iniciando pool de %d workers (limite: %d tarefas simultâneas)...",
		len(p.workers), p.taskLimit)

	// Inicia todos os workers
	for _, worker := range p.workers {
		go worker.Start()
	}

	p.started = true
	log.Println("✅ Pool de workers iniciado com sucesso")
}

// SubmitTask submete uma tarefa para o pool
func (p *WorkerPool) SubmitTask(task *types.Task) error {
	if !p.started {
		return fmt.Errorf("pool de workers não foi iniciado")
	}

	p.mu.Lock()
	if p.activeTasks >= p.taskLimit {
		p.mu.Unlock()
		return fmt.Errorf("pool de workers está cheio (limite: %d tarefas)", p.taskLimit)
	}
	p.activeTasks++
	p.mu.Unlock()

	select {
	case p.queue <- task:
		log.Printf("📝 Tarefa %s submetida ao pool de workers (ativas: %d/%d)",
			task.ID, p.activeTasks, p.taskLimit)
		return nil
	default:
		p.mu.Lock()
		p.activeTasks--
		p.mu.Unlock()
		return fmt.Errorf("pool de workers está cheio")
	}
}

// TaskCompleted notifica que uma tarefa foi concluída
func (p *WorkerPool) TaskCompleted() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if p.activeTasks > 0 {
		p.activeTasks--
	}
}

// GetStats retorna estatísticas do pool
func (p *WorkerPool) GetStats() *PoolStats {
	p.mu.RLock()
	defer p.mu.RUnlock()

	var activeWorkers, idleWorkers int
	var totalTasksProcessed, totalTasksFailed int
	var totalDuration time.Duration

	for _, worker := range p.workers {
		stats := worker.GetStats()

		if stats.Status == "running" {
			activeWorkers++
		} else {
			idleWorkers++
		}

		totalTasksProcessed += stats.TasksProcessed
		totalTasksFailed += stats.TasksFailed
		totalDuration += stats.TotalDuration
	}

	var avgTaskDuration time.Duration
	if totalTasksProcessed > 0 {
		avgTaskDuration = totalDuration / time.Duration(totalTasksProcessed)
	}

	return &PoolStats{
		TotalWorkers:    len(p.workers),
		ActiveWorkers:   activeWorkers,
		IdleWorkers:     idleWorkers,
		TasksProcessed:  totalTasksProcessed,
		TasksFailed:     totalTasksFailed,
		AvgTaskDuration: avgTaskDuration,
		ActiveTasks:     p.activeTasks,
		TaskLimit:       p.taskLimit,
	}
}

// GetWorkers retorna todos os workers
func (p *WorkerPool) GetWorkers() []*Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	workers := make([]*Worker, len(p.workers))
	copy(workers, p.workers)
	return workers
}

// Stop para todos os workers
func (p *WorkerPool) Stop() {
	p.mu.Lock()
	defer p.mu.Unlock()

	if !p.started {
		return
	}

	log.Println("🛑 Parando pool de workers...")

	// Para todos os workers
	for _, worker := range p.workers {
		worker.Stop()
	}

	// Fecha o canal de parada
	close(p.stopChan)

	// Fecha a fila
	close(p.queue)

	p.started = false
	log.Println("✅ Pool de workers parado com sucesso")
}

// UpdateStats atualiza estatísticas do pool
func (p *WorkerPool) UpdateStats() {
	for _, worker := range p.workers {
		worker.updateStats()
	}
}

// Utilization retorna a utilização do pool (0-100%)
func (p *WorkerPool) Utilization() float64 {
	stats := p.GetStats()
	if stats.TaskLimit == 0 {
		return 0
	}
	return float64(stats.ActiveTasks) / float64(stats.TaskLimit) * 100
}
