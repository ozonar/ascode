package wizard

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/AlecAivazis/survey/v2"
	"github.com/sirupsen/logrus"
)

// SetupWizard проводит интерактивное конфигурирование
type SetupWizard struct {
	logger *logrus.Logger
}

// NewSetupWizard создает новый SetupWizard
func NewSetupWizard() *SetupWizard {
	return &SetupWizard{
		logger: logrus.New(),
	}
}

// Run запускает интерактивный wizard
func (w *SetupWizard) Run() error {
	fmt.Println(`
╔════════════════════════════════════════════╗
║  Code-aware RAG Configuration Wizard       ║
╚════════════════════════════════════════════╝
`)

	// Проверяем существует ли .env
	if _, err := os.Stat(".env"); err == nil {
		overwrite := false
		prompt := &survey.Confirm{
			Message: ".env файл уже существует. Перезаписать?",
			Default: false,
		}
		survey.AskOne(prompt, &overwrite)

		if !overwrite {
			fmt.Println("Использую существующий .env")
			return nil
		}
	}

	// Собираем параметры
	var openaiKey, openaiBase, openaiModel, openaiEmbed string
	var httpPort, mcpPort int
	var reposDir, docsDir string

	// OpenAI параметры
	prompt1 := &survey.Password{
		Message: "Введите OpenAI API Key (или другой provider):",
	}
	survey.AskOne(prompt1, &openaiKey)

	prompt2 := &survey.Input{
		Message: "Введите базовый URL (https://api.openai.com/v1 для OpenAI):",
		Default: "https://api.openai.com/v1",
	}
	survey.AskOne(prompt2, &openaiBase)

	prompt3 := &survey.Input{
		Message: "Введите модель для чата (gpt-4-turbo, llama2 и т.д.):",
		Default: "gpt-4-turbo",
	}
	survey.AskOne(prompt3, &openaiModel)

	prompt4 := &survey.Input{
		Message: "Введите модель для embeddings (text-embedding-3-large и т.д.):",
		Default: "text-embedding-3-large",
	}
	survey.AskOne(prompt4, &openaiEmbed)

	// HTTP параметры
	prompt5 := &survey.Input{
		Message: "HTTP порт:",
		Default: "8080",
	}
	var httpPortStr string
	survey.AskOne(prompt5, &httpPortStr)
	fmt.Sscanf(httpPortStr, "%d", &httpPort)

	// MCP параметры
	prompt6 := &survey.Input{
		Message: "MCP сервера порт:",
		Default: "3000",
	}
	var mcpPortStr string
	survey.AskOne(prompt6, &mcpPortStr)
	fmt.Sscanf(mcpPortStr, "%d", &mcpPort)

	// Пути
	prompt7 := &survey.Input{
		Message: "Папка с репозиториями:",
		Default: "./repos",
	}
	survey.AskOne(prompt7, &reposDir)

	prompt8 := &survey.Input{
		Message: "Папка с документами:",
		Default: "./docs",
	}
	survey.AskOne(prompt8, &docsDir)

	// Создаем директории если их нет
	os.MkdirAll(reposDir, 0755)
	os.MkdirAll(docsDir, 0755)
	os.MkdirAll("data/lancedb", 0755)

	// Пишем .env
	envContent := fmt.Sprintf(`# OpenAI Compatible API Configuration
OPENAI_API_KEY=%s
OPENAI_BASE_URL=%s
OPENAI_MODEL=%s
OPENAI_EMBEDDING_MODEL=%s

# Server Configuration
HTTP_PORT=%d
HTTP_HOST=0.0.0.0

# MCP Server Configuration
MCP_PORT=%d
MCP_HOST=0.0.0.0

# Database Configuration
LANCEDB_PATH=./data/lancedb

# Repository Paths
REPOS_DIR=%s
DOCS_DIR=%s

# Logging
LOG_LEVEL=info

# RAG Configuration
CHUNK_SIZE=1024
CHUNK_OVERLAP=128
TOP_K=5
`, openaiKey, openaiBase, openaiModel, openaiEmbed, httpPort, mcpPort, reposDir, docsDir)

	if err := os.WriteFile(".env", []byte(envContent), 0600); err != nil {
		return fmt.Errorf("failed to write .env: %w", err)
	}

	fmt.Println("✓ .env успешно создан")
	fmt.Println("\nСледующие шаги:")
	fmt.Println("1. code-rag add-repo - добавить репозиторий")
	fmt.Println("2. code-rag make index - индексировать код")
	fmt.Println("3. code-rag serve - запустить HTTP сервер")

	return nil
}

// PromptAddRepo запрашивает параметры для добавления репозитория
func (w *SetupWizard) PromptAddRepo() (string, string, error) {
	var repoPath, repoName string

	prompt1 := &survey.Input{
		Message: "Введите путь к репозиторию:",
	}
	if err := survey.AskOne(prompt1, &repoPath); err != nil {
		return "", "", err
	}

	// Проверяем существует ли папка
	if _, err := os.Stat(repoPath); os.IsNotExist(err) {
		w.logger.Errorf("Папка не найдена: %s", repoPath)
		return "", "", err
	}

	// Предлагаем имя по умолчанию
	defaultName := filepath.Base(repoPath)

	prompt2 := &survey.Input{
		Message: "Введите имя репозитория для индекса:",
		Default: defaultName,
	}
	if err := survey.AskOne(prompt2, &repoName); err != nil {
		return "", "", err
	}

	return repoPath, repoName, nil
}
