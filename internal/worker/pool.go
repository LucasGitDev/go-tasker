package worker

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-tasker/internal/queue"
)

// WorkerPool representa um pool de workers para processar tarefas
type WorkerPool struct {
	workers []*Worker
	queue   *queue.TaskQueue
	ctx     context.Context
	cancel  context.CancelFunc
	wg      sync.WaitGroup
	mu      sync.RWMutex
	stats   *PoolStats
	config  *PoolConfig
}

// PoolConfig representa a configuração do pool
type PoolConfig struct {
	Size        int           `json:"size"`
	TaskTimeout time.Duration `json:"task_timeout"`
	IdleTimeout time.Duration `json:"idle_timeout"`
	MaxRetries  int           `json:"max_retries"`
}

// PoolStats representa estatísticas do pool
type PoolStats struct {
	TotalWorkers    int           `json:"total_workers"`
	ActiveWorkers   int           `json:"active_workers"`
	IdleWorkers     int           `json:"idle_workers"`
	TasksProcessed  int           `json:"tasks_processed"`
	TasksFailed     int           `json:"tasks_failed"`
	AvgTaskDuration time.Duration `json:"avg_task_duration"`
	LastTaskTime    *time.Time    `json:"last_task_time,omitempty"`
}

// NewWorkerPool cria um novo pool de workers
func NewWorkerPool(config *PoolConfig, taskQueue *queue.TaskQueue) *WorkerPool {
	if config.Size <= 0 {
		config.Size = 5
	}
	if config.TaskTimeout <= 0 {
		config.TaskTimeout = 30 * time.Second
	}
	if config.IdleTimeout <= 0 {
		config.IdleTimeout = 60 * time.Second
	}
	if config.MaxRetries <= 0 {
		config.MaxRetries = 3
	}

	ctx, cancel := context.WithCancel(context.Background())

	pool := &WorkerPool{
		queue:   taskQueue,
		ctx:     ctx,
		cancel:  cancel,
		config:  config,
		stats:   &PoolStats{},
		workers: make([]*Worker, 0, config.Size),
	}

	pool.startWorkers()
	return pool
}

// startWorkers inicia todos os workers do pool
func (p *WorkerPool) startWorkers() {
	p.mu.Lock()
	defer p.mu.Unlock()

	for i := 0; i < p.config.Size; i++ {
		worker := NewWorker(fmt.Sprintf("worker-%d", i), p.queue, p.config, p.ctx)
		p.workers = append(p.workers, worker)

		p.wg.Add(1)
		go func(w *Worker) {
			defer p.wg.Done()
			w.Start(p.ctx)
		}(worker)
	}

	p.stats.TotalWorkers = p.config.Size
	p.stats.IdleWorkers = p.config.Size
}

// GetStats retorna as estatísticas atuais do pool
func (p *WorkerPool) GetStats() *PoolStats {
	p.mu.RLock()
	defer p.mu.RUnlock()

	// Atualiza estatísticas em tempo real
	active := 0
	for _, w := range p.workers {
		if w.IsBusy() {
			active++
		}
	}

	stats := *p.stats
	stats.ActiveWorkers = active
	stats.IdleWorkers = p.config.Size - active
	return &stats
}

// GetWorkers retorna a lista de workers
func (p *WorkerPool) GetWorkers() []*Worker {
	p.mu.RLock()
	defer p.mu.RUnlock()

	workers := make([]*Worker, len(p.workers))
	copy(workers, p.workers)
	return workers
}

// Stop para todos os workers do pool
func (p *WorkerPool) Stop() {
	p.cancel()
	p.wg.Wait()

	// Fecha a fila
	p.queue.Close()
}

// UpdateStats atualiza as estatísticas do pool
func (p *WorkerPool) UpdateStats(taskProcessed bool, taskFailed bool, duration time.Duration) {
	p.mu.Lock()
	defer p.mu.Unlock()

	if taskProcessed {
		p.stats.TasksProcessed++
	}
	if taskFailed {
		p.stats.TasksFailed++
	}

	// Atualiza duração média
	if p.stats.TasksProcessed > 0 {
		totalDuration := p.stats.AvgTaskDuration * time.Duration(p.stats.TasksProcessed-1)
		p.stats.AvgTaskDuration = (totalDuration + duration) / time.Duration(p.stats.TasksProcessed)
	} else {
		p.stats.AvgTaskDuration = duration
	}

	now := time.Now()
	p.stats.LastTaskTime = &now
}

// Utilization retorna a porcentagem de utilização do pool
func (p *WorkerPool) Utilization() float64 {
	stats := p.GetStats()
	if stats.TotalWorkers == 0 {
		return 0
	}
	return float64(stats.ActiveWorkers) / float64(stats.TotalWorkers) * 100
}
