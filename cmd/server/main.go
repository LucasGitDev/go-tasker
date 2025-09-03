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

	"github.com/gin-gonic/gin"
)

func main() {
	log.Println("🚀 Iniciando Go-Tasker...")

	// Configurações do sistema
	queueSize := getEnvInt("QUEUE_SIZE", 100)
	workerPoolSize := getEnvInt("WORKER_POOL_SIZE", 5)
	taskTimeout := getEnvDuration("TASK_TIMEOUT", 30*time.Second)
	port := getEnv("PORT", "8080")

	log.Printf("📊 Configurações: Fila=%d, Workers=%d, Timeout=%v",
		queueSize, workerPoolSize, taskTimeout)

	// Cria a fila de tarefas
	taskQueue := queue.NewTaskQueue(queueSize)
	log.Printf("✅ Fila criada com capacidade %d", queueSize)

	// Cria o pool de workers
	workerConfig := &worker.PoolConfig{
		Size:        workerPoolSize,
		TaskTimeout: taskTimeout,
		IdleTimeout: 60 * time.Second,
		MaxRetries:  3,
	}

	workerPool := worker.NewWorkerPool(workerConfig, taskQueue)
	log.Printf("✅ Pool de workers criado com %d workers", workerPoolSize)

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
		log.Printf("🌐 Servidor iniciando na porta %s", port)
		if err := router.Run(":" + port); err != nil {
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

// getEnv retorna uma variável de ambiente ou valor padrão
func getEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvInt retorna uma variável de ambiente como int ou valor padrão
func getEnvInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intValue, err := time.ParseDuration(value); err == nil {
			return int(intValue)
		}
	}
	return defaultValue
}

// getEnvDuration retorna uma variável de ambiente como Duration ou valor padrão
func getEnvDuration(key string, defaultValue time.Duration) time.Duration {
	if value := os.Getenv(key); value != "" {
		if duration, err := time.ParseDuration(value); err == nil {
			return duration
		}
	}
	return defaultValue
}
