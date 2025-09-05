package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-tasker/internal/api"
	"go-tasker/internal/config"
	"go-tasker/internal/metrics"
	"go-tasker/internal/queue"
	"go-tasker/internal/types"
	"go-tasker/internal/worker"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("🚀 Iniciando Go-Tasker...")

	// Carrega configuração do sistema
	cfg := config.LoadFromEnv()

	// Valida configuração
	if errors := cfg.Validate(); len(errors) > 0 {
		log.Fatalf("❌ Erros de configuração: %v", errors)
	}

	log.Printf("⚙️ Configuração carregada: Porta=%d, Fila=%d, Workers=%d",
		cfg.Server.Port, cfg.Queue.Size, cfg.Worker.PoolSize)

	// Cria componentes do sistema
	taskQueue := queue.NewTaskQueue(cfg.Queue.Size)

	// Cria o coletor primeiro
	collector := metrics.NewCollector(taskQueue, nil) // Será atualizado depois

	workerConfig := &worker.PoolConfig{
		PoolSize:      cfg.Worker.PoolSize,
		TaskTimeout:   cfg.Worker.TaskTimeout,
		IdleTimeout:   cfg.Worker.IdleTimeout,
		MaxRetries:    cfg.Worker.MaxRetries,
		RetryBackoff:  cfg.Worker.RetryBackoff,
		MaxConcurrent: cfg.Worker.PoolSize, // Limite = número de workers
	}

	workerPool := worker.NewWorkerPool(workerConfig, collector)

	// Atualiza o coletor com o worker pool
	collector.SetWorkerPool(workerPool)

	// Inicia o coletor de métricas
	collector.StartPeriodicUpdate(2 * time.Second)

	// Inicia o pool de workers
	workerPool.Start()

	// Inicia o processador de fila (conecta fila aos workers)
	go processQueue(taskQueue, workerPool, collector)

	// Cria handlers da API
	handlers := api.NewHandlers(collector, taskQueue, workerPool)

	// Configura rotas
	router := gin.Default()
	api.SetupRoutes(router, handlers)

	// Cria servidor HTTP
	srv := &http.Server{
		Addr:    ":" + cfg.Server.Port,
		Handler: router,
	}

	// Canal para receber sinais de parada
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, os.Interrupt, syscall.SIGTERM)

	// Inicia servidor em goroutine separada
	go func() {
		log.Printf("🌐 Servidor iniciando na porta %d...", cfg.Server.Port)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("❌ Erro ao iniciar servidor: %v", err)
		}
	}()

	// Aguarda sinal de parada
	<-stop
	log.Println("🛑 Recebido sinal de parada, encerrando servidor...")

	// Contexto com timeout para shutdown graceful
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Para o servidor HTTP
	if err := srv.Shutdown(ctx); err != nil {
		log.Printf("⚠️ Erro durante shutdown do servidor: %v", err)
	}

	// Para o pool de workers
	workerPool.Stop()

	// Limpa o coletor
	collector.Cleanup()

	log.Println("🎉 Go-Tasker encerrado com sucesso!")
}

// processQueue processa tarefas da fila e as envia para os workers
func processQueue(taskQueue *queue.TaskQueue, workerPool *worker.WorkerPool, collector *metrics.Collector) {
	log.Println("🔄 Processador de fila iniciado...")

	ticker := time.NewTicker(100 * time.Millisecond) // Verifica a cada 100ms
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			// Verifica se há tarefas na fila E se o pool tem capacidade
			if taskQueue.Size() > 0 {
				poolStats := workerPool.GetStats()

				// Só processa se o pool não estiver cheio
				if poolStats.ActiveTasks < poolStats.TaskLimit {
					// Tenta obter uma tarefa da fila
					task, err := taskQueue.Dequeue()
					if err != nil {
						log.Printf("⚠️ Erro ao desenfileirar tarefa: %v", err)
						continue
					}

					if task != nil {
						log.Printf("📤 Enviando tarefa %s para o pool de workers (fila: %d, ativas: %d/%d)",
							task.ID, taskQueue.Size(), poolStats.ActiveTasks, poolStats.TaskLimit)

						// Atualiza status para "running" no coletor
						task.Status = types.TaskStatusRunning
						collector.UpdateTask(task)

						// Submete a tarefa para o pool de workers
						if err := workerPool.SubmitTask(task); err != nil {
							log.Printf("❌ Erro ao submeter tarefa %s: %v", task.ID, err)
							// Recoloca a tarefa na fila em caso de erro
							taskQueue.Enqueue(task)
						}
					}
				} else {
					// Pool cheio, aguarda
					log.Printf("⏳ Pool cheio (%d/%d), aguardando... (fila: %d)",
						poolStats.ActiveTasks, poolStats.TaskLimit, taskQueue.Size())
				}
			}
		}
	}
}
