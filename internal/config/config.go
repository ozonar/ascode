package config

import (
	"fmt"
	"os"
	"strconv"

	"github.com/joho/godotenv"
	"github.com/sirupsen/logrus"
)

// Config содержит все параметры приложения
type Config struct {
	// OpenAI API
	OpenAIAPIKey          string
	OpenAIBaseURL         string
	OpenAIModel           string
	OpenAIEmbeddingModel  string

	// Server
	HTTPHost string
	HTTPPort int

	// MCP Server
	MCPHost string
	MCPPort int

	// Database
	LanceDBPath string

	// Paths
	ReposDir string
	DocsDir  string

	// Logging
	LogLevel string

	// RAG
	ChunkSize    int
	ChunkOverlap int
	TopK         int
}

// Load загружает конфиг из .env файла и переменных окружения
func Load() (*Config, error) {
	// Загружаем .env если существует
	_ = godotenv.Load()

	cfg := &Config{
		OpenAIAPIKey:         os.Getenv("OPENAI_API_KEY"),
		OpenAIBaseURL:        getEnvOrDefault("OPENAI_BASE_URL", "https://api.openai.com/v1"),
		OpenAIModel:          getEnvOrDefault("OPENAI_MODEL", "gpt-4-turbo"),
		OpenAIEmbeddingModel: getEnvOrDefault("OPENAI_EMBEDDING_MODEL", "text-embedding-3-large"),

		HTTPHost: getEnvOrDefault("HTTP_HOST", "0.0.0.0"),
		HTTPPort: getEnvAsInt("HTTP_PORT", 8080),

		MCPHost: getEnvOrDefault("MCP_HOST", "0.0.0.0"),
		MCPPort: getEnvAsInt("MCP_PORT", 3000),

		LanceDBPath: getEnvOrDefault("LANCEDB_PATH", "./data/lancedb"),
		ReposDir:    getEnvOrDefault("REPOS_DIR", "./repos"),
		DocsDir:     getEnvOrDefault("DOCS_DIR", "./docs"),

		LogLevel:     getEnvOrDefault("LOG_LEVEL", "info"),
		ChunkSize:    getEnvAsInt("CHUNK_SIZE", 1024),
		ChunkOverlap: getEnvAsInt("CHUNK_OVERLAP", 128),
		TopK:         getEnvAsInt("TOP_K", 5),
	}

	// Валидация критических параметров
	if cfg.OpenAIAPIKey == "" {
		return nil, fmt.Errorf("OPENAI_API_KEY не установлен")
	}

	return cfg, nil
}

// getEnvOrDefault получает переменную окружения или возвращает дефолтное значение
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// getEnvAsInt получает переменную окружения как int
func getEnvAsInt(key string, defaultValue int) int {
	if value := os.Getenv(key); value != "" {
		if intVal, err := strconv.Atoi(value); err == nil {
			return intVal
		}
		logrus.Warnf("Не удалось преобразовать %s в int, используем дефолт %d", key, defaultValue)
	}
	return defaultValue
}
