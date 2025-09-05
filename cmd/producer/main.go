package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"

	"go-tasker/internal/types"
)

func main() {
	log.Println("🚀 Iniciando produtor de tarefas...")

	// Configurações
	baseURL := "http://localhost:8080"
	totalTasks := 30
	concurrentTasks := 5
	delayBetweenBatches := 2 * time.Second

	log.Printf("📊 Configurações: Total=%d, Concorrência=%d, Delay=%v",
		totalTasks, concurrentTasks, delayBetweenBatches)

	// Canal para controlar concorrência
	semaphore := make(chan struct{}, concurrentTasks)

	// Canal para aguardar todas as tarefas
	done := make(chan bool, totalTasks)

	// Inicia produção de tarefas
	for i := 0; i < totalTasks; i++ {
		go func(taskNum int) {
			// Adquire semáforo
			semaphore <- struct{}{}
			defer func() {
				<-semaphore
				done <- true
			}()

			taskID := fmt.Sprintf("task-%03d", taskNum)
			log.Printf("📝 Enviando tarefa %s", taskID)

			// Cria requisição
			taskReq := types.TaskRequest{
				ID: taskID,
			}

			jsonData, err := json.Marshal(taskReq)
			if err != nil {
				log.Printf("❌ Erro ao serializar tarefa %s: %v", taskID, err)
				return
			}

			// Envia requisição
			resp, err := http.Post(
				fmt.Sprintf("%s/api/v1/tasks", baseURL),
				"application/json",
				bytes.NewBuffer(jsonData),
			)
			if err != nil {
				log.Printf("❌ Erro ao enviar tarefa %s: %v", taskID, err)
				return
			}
			defer resp.Body.Close()

			// Lê resposta
			body, err := io.ReadAll(resp.Body)
			if err != nil {
				log.Printf("❌ Erro ao ler resposta para %s: %v", taskID, err)
				return
			}

			// Verifica status da resposta
			if resp.StatusCode == http.StatusOK {
				log.Printf("✅ Tarefa %s criada com sucesso", taskID)
			} else if resp.StatusCode == http.StatusTooManyRequests {
				log.Printf("⚠️  Fila lotada para tarefa %s (HTTP 429)", taskID)
			} else {
				log.Printf("❌ Erro ao criar tarefa %s: HTTP %d - %s",
					taskID, resp.StatusCode, string(body))
			}

		}(i)

		// Pequeno delay entre tarefas para não sobrecarregar
		time.Sleep(100 * time.Millisecond)
	}

	// Aguarda todas as tarefas serem enviadas
	completed := 0
	for completed < totalTasks {
		<-done
		completed++
		log.Printf("📈 Progresso: %d/%d tarefas enviadas", completed, totalTasks)
	}

	log.Println("🎉 Todas as tarefas foram enviadas!")

	// Aguarda um pouco para ver as tarefas sendo processadas
	log.Println("⏳ Aguardando 10 segundos para ver o processamento...")
	time.Sleep(10 * time.Second)

	// Mostra estatísticas finais
	log.Println("📊 Obtendo estatísticas finais...")

	resp, err := http.Get(fmt.Sprintf("%s/api/v1/analytics", baseURL))
	if err != nil {
		log.Printf("❌ Erro ao obter estatísticas: %v", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Printf("❌ Erro ao ler estatísticas: %v", err)
		return
	}

	if resp.StatusCode == http.StatusOK {
		log.Printf("📈 Estatísticas finais: %s", string(body))
	} else {
		log.Printf("❌ Erro ao obter estatísticas: HTTP %d", resp.StatusCode)
	}

	log.Println("🏁 Produtor finalizado!")
}
