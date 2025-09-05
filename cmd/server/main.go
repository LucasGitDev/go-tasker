package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"go-tasker/internal/api"
	"go-tasker/internal/metrics"
	"go-tasker/internal/queue"
	"go-tasker/internal/worker"

	"go-tasker/internal/config"

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("🚀 Iniciando Go-Tasker...")

	// Carrega configuração do sistema
	cfg := config.LoadFromEnv()

	// Valida configuração
	if errors := cfg.Validate(); len(errors) > 0 {
		log.Fatalf("❌ Erro na configuração: %v", errors)
	}

	log.Printf("📊 Configurações: Fila=%d, Workers=%d, Timeout=%v",
		cfg.Queue.Size, cfg.Worker.PoolSize, cfg.Worker.TaskTimeout)

	// Cria a fila de tarefas
	taskQueue := queue.NewTaskQueue(cfg.Queue.Size)
	log.Printf("✅ Fila criada com capacidade %d", cfg.Queue.Size)

	// Cria o pool de workers
	workerConfig := &worker.PoolConfig{
		Size:        cfg.Worker.PoolSize,
		TaskTimeout: cfg.Worker.TaskTimeout,
		IdleTimeout: cfg.Worker.IdleTimeout,
		MaxRetries:  cfg.Worker.MaxRetries,
	}

	workerPool := worker.NewWorkerPool(workerConfig, taskQueue)
	log.Printf("✅ Pool de workers criado com %d workers", cfg.Worker.PoolSize)

	// Cria o coletor de métricas
	collector := metrics.NewCollector(taskQueue, workerPool)
	log.Println("✅ Coletor de métricas criado")

	// Inicia atualizações periódicas das métricas
	collector.StartPeriodicUpdate(2 * time.Second)
	log.Println("✅ Atualizações periódicas de métricas iniciadas")

	// Cria os handlers da API
	handlers := api.NewHandlers(collector, taskQueue, workerPool)
	log.Println("✅ Handlers da API criados")

	// Configura o router Gin
	router := gin.Default()

	// Adiciona middleware de logging
	router.Use(gin.Logger())
	router.Use(gin.Recovery())

	// Configura as rotas
	api.SetupRoutes(router, handlers)
	log.Println("✅ Rotas da API configuradas")

	// Configura graceful shutdown
	_, cancel := context.WithCancel(context.Background())
	defer cancel()

	// Canal para receber sinais de interrupção
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// Inicia o servidor em uma goroutine
	go func() {
		log.Printf("🌐 Servidor iniciando na porta %s", cfg.Server.Port)
		if err := router.Run(":" + cfg.Server.Port); err != nil {
			log.Fatalf("❌ Erro ao iniciar servidor: %v", err)
		}
	}()

	// Aguarda sinal de interrupção
	<-sigChan
	log.Println("🛑 Recebido sinal de interrupção, iniciando shutdown...")

	// Inicia graceful shutdown
	_, shutdownCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer shutdownCancel()

	// Para o pool de workers
	log.Println("🔄 Parando pool de workers...")
	workerPool.Stop()
	log.Println("✅ Pool de workers parado")

	// Executa cleanup das métricas
	log.Println("🧹 Executando cleanup das métricas...")
	collector.Cleanup()
	log.Println("✅ Cleanup concluído")

	log.Println("🎉 Go-Tasker encerrado com sucesso!")
}
