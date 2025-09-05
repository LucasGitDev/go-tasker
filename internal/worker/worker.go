package worker

import (
	"context"
	"crypto/rand"
	"log"
	"math/big"
	"sync"
	"time"

	"go-tasker/internal/queue"
	"go-tasker/internal/types"
)

// Worker representa um worker individual que processa tarefas
type Worker struct {
	ID       string
	queue    *queue.TaskQueue
	config   *PoolConfig
	ctx      context.Context
	mu       sync.RWMutex
	status   string
	taskID   *string
	started  time.Time
	lastTask *time.Time
	stats    *WorkerStats
}

// WorkerStats representa estatísticas individuais do worker
type WorkerStats struct {
	TasksProcessed int           `json:"tasks_processed"`
	TasksFailed    int           `json:"tasks_failed"`
	TotalDuration  time.Duration `json:"total_duration"`
	LastTaskTime   *time.Time    `json:"last_task_time,omitempty"`
}

// NewWorker cria um novo worker
func NewWorker(id string, taskQueue *queue.TaskQueue, config *PoolConfig, ctx context.Context) *Worker {
	return &Worker{
		ID:      id,
		queue:   taskQueue,
		config:  config,
		ctx:     ctx,
		status:  "idle",
		started: time.Now(),
		stats:   &WorkerStats{},
	}
}

// Start inicia o worker para processar tarefas
func (w *Worker) Start(ctx context.Context) {
	log.Printf("Worker %s started", w.ID)

	for {
		select {
		case <-ctx.Done():
			log.Printf("Worker %s stopping", w.ID)
			return
		default:
			w.processNextTask()
		}
	}
}

// processNextTask processa a próxima tarefa da fila
func (w *Worker) processNextTask() {
	task, err := w.queue.Dequeue()
	if err != nil {
		// Fila vazia ou fechada, aguarda um pouco
		time.Sleep(100 * time.Millisecond)
		return
	}

	w.setBusy(task.ID)
	defer w.setIdle()

	log.Printf("Worker %s processing task %s", w.ID, task.ID)

	// Processa a tarefa com timeout
	startTime := time.Now()
	success := w.executeTask(task)
	duration := time.Since(startTime)

	// Atualiza estatísticas
	w.updateStats(success, duration)

	if success {
		log.Printf("Worker %s completed task %s in %v", w.ID, task.ID, duration)
	} else {
		log.Printf("Worker %s failed task %s in %v", w.ID, task.ID, duration)
	}
}

// executeTask executa uma tarefa específica
func (w *Worker) executeTask(task *types.Task) bool {
	// Simula execução da tarefa com checkpoints
	task.Status = types.TaskStatusRunning
	now := time.Now()
	task.StartedAt = &now

	// Cria contexto com timeout
	ctx, cancel := context.WithTimeout(w.ctx, w.config.TaskTimeout)
	defer cancel()

	// Simula trabalho pesado com checkpoints
	return w.simulateHeavyWork(ctx, task)
}

// simulateHeavyWork simula trabalho pesado com checkpoints
func (w *Worker) simulateHeavyWork(ctx context.Context, task *types.Task) bool {
	// Gera tempo aleatório para simular trabalho variável
	randomInt, err := rand.Int(rand.Reader, big.NewInt(10))
	if err != nil {
		log.Printf("Error generating random time: %v", err)
		randomInt = big.NewInt(5)
	}

	workDuration := time.Duration(randomInt.Int64()) * time.Second

	// Simula checkpoints durante a execução
	checkpoints := []types.Checkpoint{
		{Timestamp: time.Now(), Progress: 25, Message: "Inicializando processamento"},
		{Timestamp: time.Now().Add(workDuration / 4), Progress: 50, Message: "Processando dados"},
		{Timestamp: time.Now().Add(workDuration / 2), Progress: 75, Message: "Finalizando operações"},
		{Timestamp: time.Now().Add(workDuration), Progress: 100, Message: "Tarefa concluída"},
	}

	task.Checkpoints = checkpoints
	task.Progress = 0

	// Simula progresso incremental
	for i := 0; i < len(checkpoints); i++ {
		select {
		case <-ctx.Done():
			task.Status = types.TaskStatusTimeout
			task.Error = "Task timeout"
			return false
		case <-time.After(workDuration / time.Duration(len(checkpoints))):
			task.Progress = checkpoints[i].Progress
			// Atualiza o coletor de métricas com o progresso
			if w.queue != nil {
				// Notifica progresso (implementar callback se necessário)
			}
		}
	}

	// Simula sucesso ou falha (90% de sucesso)
	success := randomInt.Int64() < 9 // 90% chance de sucesso

	if success {
		task.Status = types.TaskStatusCompleted
		completedAt := time.Now()
		task.CompletedAt = &completedAt
		duration := completedAt.Sub(*task.StartedAt)
		task.Duration = &duration
	} else {
		task.Status = types.TaskStatusFailed
		task.Error = "Simulated failure"
	}

	return success
}

// setBusy marca o worker como ocupado
func (w *Worker) setBusy(taskID string) {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.status = "busy"
	w.taskID = &taskID
	now := time.Now()
	w.lastTask = &now
}

// setIdle marca o worker como ocioso
func (w *Worker) setIdle() {
	w.mu.Lock()
	defer w.mu.Unlock()

	w.status = "idle"
	w.taskID = nil
}

// IsBusy verifica se o worker está ocupado
func (w *Worker) IsBusy() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.status == "busy"
}

// GetStatus retorna o status atual do worker
func (w *Worker) GetStatus() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.status
}

// GetTaskID retorna o ID da tarefa atual (se houver)
func (w *Worker) GetTaskID() *string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.taskID
}

// GetStats retorna as estatísticas do worker
func (w *Worker) GetStats() *WorkerStats {
	w.mu.RLock()
	defer w.mu.RUnlock()

	stats := *w.stats
	return &stats
}

// updateStats atualiza as estatísticas do worker
func (w *Worker) updateStats(success bool, duration time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()

	if success {
		w.stats.TasksProcessed++
	} else {
		w.stats.TasksFailed++
	}

	w.stats.TotalDuration += duration
	now := time.Now()
	w.stats.LastTaskTime = &now
}
