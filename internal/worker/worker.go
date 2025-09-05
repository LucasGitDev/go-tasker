package worker

import (
	"context"
	"fmt"
	"log"
	"math/rand"
	"sync"
	"time"

	"go-tasker/internal/types"
)

// Worker representa um worker individual
type Worker struct {
	ID          string
	queue       chan *types.Task
	collector   types.MetricsCollector
	ctx         context.Context
	cancel      context.CancelFunc
	stats       *WorkerStats
	mu          sync.RWMutex
	currentTask *types.Task
	startTime   time.Time
}

// WorkerStats contém estatísticas do worker
type WorkerStats struct {
	TasksProcessed int           `json:"tasks_processed"`
	TasksFailed    int           `json:"tasks_failed"`
	TotalDuration  time.Duration `json:"total_duration"`
	AvgDuration    time.Duration `json:"avg_duration"`
	LastTaskTime   time.Time     `json:"last_task_time"`
	Status         string        `json:"status"`
	CurrentTaskID  string        `json:"current_task_id"`
	TaskStartTime  time.Time     `json:"task_start_time"`
	TaskProgress   int           `json:"task_progress"`
}

// NewWorker cria um novo worker
func NewWorker(id string, queue chan *types.Task, collector types.MetricsCollector) *Worker {
	ctx, cancel := context.WithCancel(context.Background())
	return &Worker{
		ID:        id,
		queue:     queue,
		collector: collector,
		ctx:       ctx,
		cancel:    cancel,
		stats: &WorkerStats{
			Status: "idle",
		},
		startTime: time.Now(),
	}
}

// Start inicia o worker
func (w *Worker) Start() {
	log.Printf("🚀 Worker %s iniciado", w.ID)

	for {
		select {
		case <-w.ctx.Done():
			log.Printf("🛑 Worker %s parando...", w.ID)
			return
		case task := <-w.queue:
			if task != nil {
				w.processNextTask(task)
			}
		}
	}
}

// processNextTask processa a próxima tarefa
func (w *Worker) processNextTask(task *types.Task) {
	w.mu.Lock()
	w.currentTask = task
	w.stats.Status = "running"
	w.stats.CurrentTaskID = task.ID
	w.stats.TaskStartTime = time.Now()
	w.stats.TaskProgress = 0
	w.mu.Unlock()

	log.Printf("📝 Worker %s iniciando tarefa %s", w.ID, task.ID)

	// Atualiza o coletor com o status da tarefa
	task.Status = types.TaskStatusRunning
	now := time.Now()
	task.StartedAt = &now
	w.collector.UpdateTask(task)

	// Executa a tarefa
	err := w.executeTask(task)

	w.mu.Lock()
	if err != nil {
		w.stats.TasksFailed++
		w.stats.Status = "idle"
		log.Printf("❌ Worker %s falhou na tarefa %s: %v", w.ID, task.ID, err)
	} else {
		w.stats.TasksProcessed++
		w.stats.Status = "idle"
		log.Printf("✅ Worker %s concluiu tarefa %s com sucesso", w.ID, task.ID)
	}

	// Calcula duração da tarefa
	taskDuration := time.Since(w.stats.TaskStartTime)
	w.stats.TotalDuration += taskDuration
	if w.stats.TasksProcessed > 0 {
		w.stats.AvgDuration = w.stats.TotalDuration / time.Duration(w.stats.TasksProcessed)
	}
	w.stats.LastTaskTime = time.Now()
	w.stats.CurrentTaskID = ""
	w.stats.TaskProgress = 0
	w.mu.Unlock()

	// Atualiza o coletor com o resultado final
	completedAt := time.Now()
	task.CompletedAt = &completedAt

	if err != nil {
		task.Status = types.TaskStatusFailed
		task.Error = err.Error()
	} else {
		task.Status = types.TaskStatusCompleted
	}

	// Calcula duração total
	if task.StartedAt != nil {
		duration := completedAt.Sub(*task.StartedAt)
		task.Duration = &duration
	}

	w.collector.UpdateTask(task)

	// Notifica o pool que a tarefa foi concluída
	if collector, ok := w.collector.(interface{ TaskCompleted() }); ok {
		collector.TaskCompleted()
	}
}

// executeTask executa uma tarefa específica
func (w *Worker) executeTask(task *types.Task) error {
	log.Printf("⚡ Worker %s executando tarefa %s", w.ID, task.ID)

	// Simula trabalho pesado com checkpoints
	return w.simulateHeavyWork(task)
}

// simulateHeavyWork simula trabalho pesado com checkpoints
func (w *Worker) simulateHeavyWork(task *types.Task) error {
	// Duração base da tarefa (entre 3-8 segundos)
	baseDuration := time.Duration(3+rand.Intn(6)) * time.Second

	// Simula falha ocasional (10% de chance)
	if rand.Float64() < 0.1 {
		// Simula falha após algum tempo
		failAfter := time.Duration(1+rand.Intn(3)) * time.Second
		time.Sleep(failAfter)
		log.Printf("💥 Worker %s falhou na tarefa %s após %v", w.ID, task.ID, failAfter)
		return fmt.Errorf("falha simulada na tarefa %s", task.ID)
	}

	// Simula progresso com checkpoints
	checkpoints := []int{25, 50, 75, 100}
	checkpointDuration := baseDuration / time.Duration(len(checkpoints))

	for i, checkpoint := range checkpoints {
		// Simula trabalho entre checkpoints
		time.Sleep(checkpointDuration)

		// Atualiza progresso
		w.mu.Lock()
		w.stats.TaskProgress = checkpoint
		w.mu.Unlock()

		// Log do checkpoint
		log.Printf("📊 Worker %s - Tarefa %s: %d%% concluído", w.ID, task.ID, checkpoint)

		// Atualiza o coletor com o progresso
		task.Status = types.TaskStatusRunning
		task.Progress = checkpoint
		w.collector.UpdateTask(task)

		// Simula pequena variação no tempo
		if i < len(checkpoints)-1 {
			jitter := time.Duration(rand.Intn(500)) * time.Millisecond
			time.Sleep(jitter)
		}
	}

	log.Printf("🎯 Worker %s - Tarefa %s concluída com sucesso em %v", w.ID, task.ID, baseDuration)
	return nil
}

// setBusy marca o worker como ocupado
func (w *Worker) setBusy() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stats.Status = "running"
}

// setIdle marca o worker como ocioso
func (w *Worker) setIdle() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.stats.Status = "idle"
}

// IsBusy verifica se o worker está ocupado
func (w *Worker) IsBusy() bool {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.stats.Status == "running"
}

// GetStatus retorna o status atual do worker
func (w *Worker) GetStatus() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.stats.Status
}

// GetTaskID retorna o ID da tarefa atual
func (w *Worker) GetTaskID() string {
	w.mu.RLock()
	defer w.mu.RUnlock()
	return w.stats.CurrentTaskID
}

// GetStats retorna as estatísticas do worker
func (w *Worker) GetStats() *WorkerStats {
	w.mu.RLock()
	defer w.mu.RUnlock()

	// Cria uma cópia para evitar race conditions
	stats := *w.stats
	return &stats
}

// updateStats atualiza as estatísticas do worker
func (w *Worker) updateStats() {
	w.mu.Lock()
	defer w.mu.Unlock()

	if w.stats.TasksProcessed > 0 {
		w.stats.AvgDuration = w.stats.TotalDuration / time.Duration(w.stats.TasksProcessed)
	}
}

// Stop para o worker
func (w *Worker) Stop() {
	log.Printf("🛑 Parando worker %s...", w.ID)
	w.cancel()
}
