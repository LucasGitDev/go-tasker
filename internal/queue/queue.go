package queue

import (
	"context"
	"fmt"
	"sync"
	"time"

	"go-tasker/internal/types"
)

// TaskQueue representa uma fila bufferizada de tarefas
type TaskQueue struct {
	queue    chan *types.Task
	capacity int
	mu       sync.RWMutex
	stats    *QueueStats
	ctx      context.Context
	cancel   context.CancelFunc
}

// QueueStats representa estatísticas da fila
type QueueStats struct {
	Enqueued    int       `json:"enqueued"`
	Dequeued    int       `json:"dequeued"`
	Overflowed  int       `json:"overflowed"`
	LastEnqueue time.Time `json:"last_enqueue"`
	LastDequeue time.Time `json:"last_dequeue"`
}

// NewTaskQueue cria uma nova fila de tarefas
func NewTaskQueue(capacity int) *TaskQueue {
	ctx, cancel := context.WithCancel(context.Background())

	return &TaskQueue{
		queue:    make(chan *types.Task, capacity),
		capacity: capacity,
		stats:    &QueueStats{},
		ctx:      ctx,
		cancel:   cancel,
	}
}

// Enqueue adiciona uma tarefa à fila
func (q *TaskQueue) Enqueue(task *types.Task) error {
	select {
	case q.queue <- task:
		q.mu.Lock()
		q.stats.Enqueued++
		q.stats.LastEnqueue = time.Now()
		q.mu.Unlock()
		return nil
	case <-q.ctx.Done():
		return fmt.Errorf("queue is closed")
	default:
		q.mu.Lock()
		q.stats.Overflowed++
		q.mu.Unlock()
		return fmt.Errorf("queue is full (capacity: %d)", q.capacity)
	}
}

// Dequeue remove uma tarefa da fila
func (q *TaskQueue) Dequeue() (*types.Task, error) {
	select {
	case task := <-q.queue:
		q.mu.Lock()
		q.stats.Dequeued++
		q.stats.LastDequeue = time.Now()
		q.mu.Unlock()
		return task, nil
	case <-q.ctx.Done():
		return nil, fmt.Errorf("queue is closed")
	case <-time.After(100 * time.Millisecond):
		return nil, fmt.Errorf("timeout waiting for task")
	}
}

// Size retorna o tamanho atual da fila
func (q *TaskQueue) Size() int {
	return len(q.queue)
}

// Capacity retorna a capacidade máxima da fila
func (q *TaskQueue) Capacity() int {
	return q.capacity
}

// IsFull verifica se a fila está cheia
func (q *TaskQueue) IsFull() bool {
	return len(q.queue) == q.capacity
}

// IsEmpty verifica se a fila está vazia
func (q *TaskQueue) IsEmpty() bool {
	return len(q.queue) == 0
}

// Utilization retorna a porcentagem de utilização da fila
func (q *TaskQueue) Utilization() float64 {
	if q.capacity == 0 {
		return 0
	}
	return float64(q.Size()) / float64(q.capacity) * 100
}

// Stats retorna as estatísticas da fila
func (q *TaskQueue) Stats() *QueueStats {
	q.mu.RLock()
	defer q.mu.RUnlock()

	stats := *q.stats
	return &stats
}

// Close fecha a fila
func (q *TaskQueue) Close() {
	q.cancel()
	close(q.queue)
}

// Drain esvazia a fila e retorna todas as tarefas
func (q *TaskQueue) Drain() []*types.Task {
	var tasks []*types.Task

	for {
		select {
		case task := <-q.queue:
			tasks = append(tasks, task)
		default:
			return tasks
		}
	}
}
