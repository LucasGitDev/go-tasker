package config

import (
	"os"
	"strconv"
	"time"
)

// Config representa a configuração do sistema
type Config struct {
	Server  ServerConfig  `json:"server"`
	Queue   QueueConfig   `json:"queue"`
	Worker  WorkerConfig  `json:"worker"`
	Metrics MetricsConfig `json:"metrics"`
	Logging LoggingConfig `json:"logging"`
}

// ServerConfig configurações do servidor
type ServerConfig struct {
	Port         string        `json:"port"`
	ReadTimeout  time.Duration `json:"read_timeout"`
	WriteTimeout time.Duration `json:"write_timeout"`
	IdleTimeout  time.Duration `json:"idle_timeout"`
}

// QueueConfig configurações da fila
type QueueConfig struct {
	Size            int           `json:"size"`
	MaxRetries      int           `json:"max_retries"`
	RetryDelay      time.Duration `json:"retry_delay"`
	CleanupInterval time.Duration `json:"cleanup_interval"`
}

// WorkerConfig configurações dos workers
type WorkerConfig struct {
	PoolSize     int           `json:"pool_size"`
	TaskTimeout  time.Duration `json:"task_timeout"`
	IdleTimeout  time.Duration `json:"idle_timeout"`
	MaxRetries   int           `json:"max_retries"`
	RetryBackoff time.Duration `json:"retry_backoff"`
}

// MetricsConfig configurações das métricas
type MetricsConfig struct {
	UpdateInterval time.Duration `json:"update_interval"`
	HistorySize    int           `json:"history_size"`
	RetentionDays  int           `json:"retention_days"`
}

// LoggingConfig configurações de logging
type LoggingConfig struct {
	Level      string `json:"level"`
	Format     string `json:"format"`
	OutputFile string `json:"output_file"`
}

// LoadFromEnv carrega configuração das variáveis de ambiente
func LoadFromEnv() *Config {
	return &Config{
		Server: ServerConfig{
			Port:         getEnv("PORT", "8080"),
			ReadTimeout:  getEnvDuration("SERVER_READ_TIMEOUT", 30*time.Second),
			WriteTimeout: getEnvDuration("SERVER_WRITE_TIMEOUT", 30*time.Second),
			IdleTimeout:  getEnvDuration("SERVER_IDLE_TIMEOUT", 60*time.Second),
		},
		Queue: QueueConfig{
			Size:            getEnvInt("QUEUE_SIZE", 100),
			MaxRetries:      getEnvInt("QUEUE_MAX_RETRIES", 3),
			RetryDelay:      getEnvDuration("QUEUE_RETRY_DELAY", 5*time.Second),
			CleanupInterval: getEnvDuration("QUEUE_CLEANUP_INTERVAL", 24*time.Hour),
		},
		Worker: WorkerConfig{
			PoolSize:     getEnvInt("WORKER_POOL_SIZE", 5),
			TaskTimeout:  getEnvDuration("TASK_TIMEOUT", 30*time.Second),
			IdleTimeout:  getEnvDuration("WORKER_IDLE_TIMEOUT", 60*time.Second),
			MaxRetries:   getEnvInt("WORKER_MAX_RETRIES", 3),
			RetryBackoff: getEnvDuration("WORKER_RETRY_BACKOFF", 2*time.Second),
		},
		Metrics: MetricsConfig{
			UpdateInterval: getEnvDuration("METRICS_UPDATE_INTERVAL", 2*time.Second),
			HistorySize:    getEnvInt("METRICS_HISTORY_SIZE", 100),
			RetentionDays:  getEnvInt("METRICS_RETENTION_DAYS", 7),
		},
		Logging: LoggingConfig{
			Level:      getEnv("LOG_LEVEL", "info"),
			Format:     getEnv("LOG_FORMAT", "text"),
			OutputFile: getEnv("LOG_OUTPUT_FILE", ""),
		},
	}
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
		if intValue, err := strconv.Atoi(value); err == nil {
			return intValue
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

// Validate valida a configuração
func (c *Config) Validate() []string {
	var errors []string

	// Validações do servidor
	if c.Server.Port == "" {
		errors = append(errors, "Porta do servidor é obrigatória")
	}

	// Validações da fila
	if c.Queue.Size <= 0 {
		errors = append(errors, "Tamanho da fila deve ser maior que 0")
	}
	if c.Queue.Size > 10000 {
		errors = append(errors, "Tamanho da fila deve ser no máximo 10000")
	}

	// Validações dos workers
	if c.Worker.PoolSize <= 0 {
		errors = append(errors, "Tamanho do pool de workers deve ser maior que 0")
	}
	if c.Worker.PoolSize > 1000 {
		errors = append(errors, "Tamanho do pool de workers deve ser no máximo 1000")
	}
	if c.Worker.TaskTimeout <= 0 {
		errors = append(errors, "Timeout da tarefa deve ser maior que 0")
	}

	// Validações das métricas
	if c.Metrics.UpdateInterval <= 0 {
		errors = append(errors, "Intervalo de atualização das métricas deve ser maior que 0")
	}
	if c.Metrics.HistorySize <= 0 {
		errors = append(errors, "Tamanho do histórico deve ser maior que 0")
	}

	return errors
}

// IsDevelopment verifica se está em modo desenvolvimento
func (c *Config) IsDevelopment() bool {
	return os.Getenv("GIN_MODE") == "debug" || os.Getenv("ENV") == "development"
}

// IsProduction verifica se está em modo produção
func (c *Config) IsProduction() bool {
	return os.Getenv("GIN_MODE") == "release" || os.Getenv("ENV") == "production"
}
