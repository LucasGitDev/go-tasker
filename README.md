# Go-Tasker

Um serviço de processamento de tarefas em Go que demonstra execução paralela e independente de goroutines com controle de concorrência e monitoramento em tempo real.

## 🎯 Objetivo

Este projeto tem como objetivo evidenciar, de forma visual e prática, que goroutines executam em paralelo e de forma independente, através de um sistema de processamento de tarefas com dashboard em tempo real.

## 🏗️ Arquitetura

### Componentes Principais

- **API REST**: Recebe tarefas via requisições HTTP
- **Sistema de Filas**: Buffer configurável para controle de concorrência
- **Pool de Workers**: Workers configuráveis para processamento paralelo
- **Coletor de Métricas**: Agregação in-memory de estatísticas
- **Dashboard Web**: Interface visual para monitoramento em tempo real

### Fluxo de Processamento

1. **Recebimento**: Tarefas são recebidas via POST com ID externo
2. **Enfileiramento**: Tarefas são adicionadas à fila bufferizada
3. **Processamento**: Workers do pool processam tarefas em paralelo
4. **Checkpoints**: Progresso é reportado durante execução
5. **Métricas**: Coletor agrega estatísticas em tempo real
6. **Visualização**: Dashboard consome métricas via polling

## 🚀 Funcionalidades

### API Endpoints

- `POST /tasks` - Submete uma nova tarefa
- `GET /tasks/{id}` - Consulta status de uma tarefa
- `GET /analytics` - Retorna snapshot completo das métricas
- `GET /dashboard` - Dashboard web para visualização

### Controle de Concorrência

- **Fila Bufferizada**: Configurável para evitar sobrecarga
- **Backpressure**: Retorna HTTP 429 quando fila está lotada
- **Pool de Workers**: Número configurável de workers paralelos
- **Timeout**: Controle de tempo máximo de execução

### Métricas Coletadas

- **Fila**: Tamanho atual e histórico
- **Workers**: Status e utilização
- **Throughput**: Tarefas processadas por segundo
- **Tempos**: Latência e duração de execução
- **Sucessos/Falhas**: Taxa de sucesso e erros
- **Progresso**: Checkpoints por tarefa ativa

## 🛠️ Tecnologias

- **Go**: Linguagem principal
- **Gin**: Framework web para API REST
- **HTML/CSS/JavaScript**: Dashboard frontend
- **Script Go**: Produtor de tarefas para testes de carga

## 📦 Instalação e Execução

### Pré-requisitos

- Go 1.21+
- Git

### Instalação

```bash
# Clone o repositório
git clone <repository-url>
cd go-tasks

# Instale as dependências
go mod tidy

# Execute o servidor
go run cmd/main.go
```

### Configuração

O servidor será iniciado na porta `8080` por padrão. As configurações podem ser ajustadas via variáveis de ambiente:

- `PORT`: Porta do servidor (padrão: 8080)
- `WORKER_POOL_SIZE`: Número de workers (padrão: 5)
- `QUEUE_SIZE`: Tamanho da fila (padrão: 100)
- `TASK_TIMEOUT`: Timeout de execução em segundos (padrão: 30)

## 🧪 Testes de Carga

### Executando Testes de Carga

```bash
# Execute o servidor em um terminal
go run cmd/server/main.go

# Em outro terminal, execute o produtor de tarefas
go run cmd/producer/main.go
```

### Cenários de Teste

- **Carga Normal**: 10 usuários simultâneos por 30 segundos
- **Pico de Carga**: 50 usuários simultâneos por 10 segundos
- **Teste de Backpressure**: 100 usuários simultâneos para testar HTTP 429

## 📊 Dashboard

Acesse `http://localhost:8080/dashboard` para visualizar:

- **Gráfico de Tarefas Ativas**: Porcentagem de tarefas em execução
- **Status da Fila**: Tamanho atual e histórico
- **Utilização de Workers**: Workers ativos vs. ociosos
- **Métricas de Performance**: Throughput, latência, taxa de sucesso
- **Logs em Tempo Real**: Atualizações automáticas a cada 2 segundos

## 🔧 Estrutura do Projeto

```
go-tasks/
├── cmd/
│   └── main.go          # Ponto de entrada da aplicação
├── internal/
│   ├── api/             # Handlers da API REST
│   ├── queue/           # Sistema de filas
│   ├── worker/          # Pool de workers
│   ├── metrics/         # Coletor de métricas
│   └── dashboard/       # Templates e assets do dashboard
├── cmd/
│   ├── server/          # Servidor principal da API
│   └── producer/        # Produtor de tarefas para testes
├── go.mod
├── go.sum
└── README.md
```

## 📈 Monitoramento

### Métricas Disponíveis

- **Tarefas Processadas**: Total e por segundo
- **Tarefas na Fila**: Atual e histórico
- **Workers Ativos**: Número de workers ocupados
- **Tempo Médio de Execução**: Latência por tarefa
- **Taxa de Sucesso**: Porcentagem de tarefas concluídas com sucesso
- **Erros**: Detalhes de falhas e timeouts

### Alertas

- Fila com mais de 80% de ocupação
- Taxa de erro acima de 5%
- Tempo médio de execução acima do threshold

## 🎯 Demonstração de Goroutines

O projeto demonstra visualmente:

1. **Paralelismo**: Múltiplas tarefas executando simultaneamente
2. **Independência**: Cada goroutine executa independentemente
3. **Concorrência Controlada**: Pool de workers limita recursos
4. **Comunicação**: Goroutines comunicam via channels
5. **Sincronização**: Coordenação sem bloqueio

## 🤝 Contribuição

1. Fork o projeto
2. Crie uma branch para sua feature (`git checkout -b feature/AmazingFeature`)
3. Commit suas mudanças (`git commit -m 'Add some AmazingFeature'`)
4. Push para a branch (`git push origin feature/AmazingFeature`)
5. Abra um Pull Request

## 📝 Licença

Este projeto está sob a licença MIT. Veja o arquivo `LICENSE` para mais detalhes.

## 🐛 Problemas Conhecidos

- Dashboard pode apresentar latência em alta carga
- Métricas são mantidas apenas em memória (não persistidas)
- Não há autenticação/autorização implementada

## 🔮 Roadmap

- [ ] Persistência de métricas em banco de dados
- [ ] Autenticação e autorização
- [ ] Configuração via arquivo YAML
- [ ] Métricas exportadas para Prometheus
- [ ] Logs estruturados
- [ ] Health checks
- [ ] Graceful shutdown
