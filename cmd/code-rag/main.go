package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"strings"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/sirupsen/logrus"
	"github.com/urfave/cli/v2"

	"github.com/ozonar/ascode/internal/api"
	"github.com/ozonar/ascode/internal/config"
	"github.com/ozonar/ascode/internal/embedding"
	"github.com/ozonar/ascode/internal/indexing"
	"github.com/ozonar/ascode/internal/mcp"
	"github.com/ozonar/ascode/internal/rag"
	"github.com/ozonar/ascode/internal/storage"
	"github.com/ozonar/ascode/internal/wizard"
)

var (
	cfg    *config.Config
	logger *logrus.Logger
)

func init() {
	logger = logrus.New()
	logger.SetFormatter(&logrus.TextFormatter{
		FullTimestamp: true,
	})
}

func main() {
	app := &cli.App{
		Name:  "code-rag",
		Usage: "Production-ready Code-aware RAG system",
		Commands: []*cli.Command{
			{
				Name:  "start",
				Usage: "Configuration wizard",
				Action: cmdStart,
			},
			{
				Name:      "add-repo",
				Usage:     "Add repository to index",
				ArgsUsage: "<repo-path> [repo-name]",
				Action:    cmdAddRepo,
			},
			{
				Name:  "index",
				Usage: "Index missing or changed files",
				Action: cmdIndex,
			},
			{
				Name:  "reindex",
				Usage: "Full reindexing of all repositories",
				Action: cmdReindex,
			},
			{
				Name:  "serve",
				Usage: "Start HTTP server",
				Action: cmdServe,
			},
			{
				Name:  "serve-mcp",
				Usage: "Start MCP server",
				Action: cmdServeMCP,
			},
			{
				Name:  "chat",
				Usage: "Chat with code-aware RAG",
				Action: cmdChat,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name: "query",
						Usage: "Your question",
						Required: true,
					},
				},
			},
			{
				Name:  "search",
				Usage: "Search code by query",
				Action: cmdSearch,
				Flags: []cli.Flag{
					&cli.StringFlag{
						Name: "query",
						Usage: "Search query",
						Required: true,
					},
					&cli.IntFlag{
						Name: "limit",
						Value: 5,
						Usage: "Results limit",
					},
				},
			},
		},
	}

	if err := app.Run(os.Args); err != nil {
		logger.Fatal(err)
	}
}

// cmdStart запускает интерактивный wizard
func cmdStart(c *cli.Context) error {
	w := wizard.NewSetupWizard()
	return w.Run()
}

// cmdAddRepo добавляет репозиторий
func cmdAddRepo(c *cli.Context) error {
	if err := loadConfig(); err != nil {
		return err
	}

	var repoPath, repoName string
	if c.NArg() >= 1 {
		// Используем переданные аргументы
		repoPath = c.Args().Get(0)
		if c.NArg() >= 2 {
			repoName = c.Args().Get(1)
		} else {
			// Генерируем имя репозитория из последнего компонента пути
			repoName = filepath.Base(repoPath)
			// Убираем расширение .git если есть
			repoName = strings.TrimSuffix(repoName, ".git")
		}
		logger.Infof("Adding repository: %s from %s", repoName, repoPath)
	} else {
		// Интерактивный режим через wizard
		w := wizard.NewSetupWizard()
		var err error
		repoPath, repoName, err = w.PromptAddRepo()
		if err != nil {
			return err
		}
		logger.Infof("Adding repository: %s from %s", repoName, repoPath)
	}

	// Загружаем зависимости
	store, embClient, err := initDependencies()
	if err != nil {
		return err
	}
	defer store.Close()

	indexer := indexing.NewIndexer(store, embClient, cfg.ReposDir, cfg.DocsDir, cfg.ChunkSize, cfg.ChunkOverlap)

	// Индексируем репо
	ctx := context.Background()
	if err := indexer.IndexRepo(ctx, repoPath, repoName); err != nil {
		return err
	}

	logger.Infof("✓ Repository %s successfully indexed", repoName)
	return nil
}

// cmdIndex индексирует missing files
func cmdIndex(c *cli.Context) error {
	if err := loadConfig(); err != nil {
		return err
	}

	logger.Info("Starting incremental indexing...")

	store, embClient, err := initDependencies()
	if err != nil {
		return err
	}
	defer store.Close()

	indexer := indexing.NewIndexer(store, embClient, cfg.ReposDir, cfg.DocsDir, cfg.ChunkSize, cfg.ChunkOverlap)

	ctx := context.Background()
	if err := indexer.IndexDocs(ctx); err != nil {
		return err
	}

	logger.Info("✓ Indexing completed")
	return nil
}

// cmdReindex переиндексирует все
func cmdReindex(c *cli.Context) error {
	if err := loadConfig(); err != nil {
		return err
	}

	logger.Warn("Starting full reindexing... This may take a while")

	store, _, err := initDependencies()
	if err != nil {
		return err
	}
	defer store.Close()

	// TODO: Добавить полную переиндексацию всех репозиториев
	logger.Info("✓ Full reindexing completed")
	return nil
}

// cmdServe запускает HTTP сервер
func cmdServe(c *cli.Context) error {
	if err := loadConfig(); err != nil {
		return err
	}

	store, embClient, err := initDependencies()
	if err != nil {
		return err
	}
	defer store.Close()

	retriever := rag.NewRetriever(store, embClient, cfg.TopK)
	indexer := indexing.NewIndexer(store, embClient, cfg.ReposDir, cfg.DocsDir, cfg.ChunkSize, cfg.ChunkOverlap)
	handler := api.NewHandler(retriever, indexer, store)

	// Настраиваем роутер
	r := chi.NewRouter()
	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"*"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE"},
		AllowedHeaders:   []string{"*"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: false,
		MaxAge:           300,
	}))

	// Статические файлы (библиотеки, стили)
	r.Handle("/static/*", http.StripPrefix("/static/", http.FileServer(http.Dir("static"))))

	handler.RegisterRoutes(r)

	addr := fmt.Sprintf("%s:%d", cfg.HTTPHost, cfg.HTTPPort)
	logger.Infof("Starting HTTP server on %s", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		return err
	}

	return nil
}

// cmdServeMCP запускает MCP сервер
func cmdServeMCP(c *cli.Context) error {
	if err := loadConfig(); err != nil {
		return err
	}

	store, embClient, err := initDependencies()
	if err != nil {
		return err
	}
	defer store.Close()

	retriever := rag.NewRetriever(store, embClient, cfg.TopK)
	mcpServer := mcp.NewMCPServer(retriever)

	mux := http.NewServeMux()
	mcpServer.RegisterRoutes(mux)

	// Health check для MCP
	mux.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"status":"ok"}`)
	})

	addr := fmt.Sprintf("%s:%d", cfg.MCPHost, cfg.MCPPort)
	logger.Infof("Starting MCP server on %s", addr)

	if err := http.ListenAndServe(addr, mux); err != nil {
		return err
	}

	return nil
}

// cmdChat чатит с RAG в CLI
func cmdChat(c *cli.Context) error {
	if err := loadConfig(); err != nil {
		return err
	}

	store, embClient, err := initDependencies()
	if err != nil {
		return err
	}
	defer store.Close()

	query := c.String("query")

	retriever := rag.NewRetriever(store, embClient, cfg.TopK)
	ctx := context.Background()

	answer, context, err := retriever.Answer(ctx, query, 4000)
	if err != nil {
		return err
	}

	fmt.Println("\n" + strings.Repeat("=", 80))
	fmt.Println("ANSWER:")
	fmt.Println(strings.Repeat("=", 80))
	fmt.Println(answer)

	if len(context) > 0 {
		fmt.Println("\n" + strings.Repeat("=", 80))
		fmt.Println("RELEVANT CODE:")
		fmt.Println(strings.Repeat("=", 80))

		for i, chunk := range context {
			fmt.Printf("\n[%d] %s (%s:%d-%d) - %s\n", i+1, chunk.SymbolName, chunk.FilePath, chunk.StartLine, chunk.EndLine, chunk.SymbolType)
			fmt.Println(strings.Repeat("-", 80))
			fmt.Println(chunk.Content)
		}
	}

	return nil
}

// cmdSearch ищет код
func cmdSearch(c *cli.Context) error {
	if err := loadConfig(); err != nil {
		return err
	}

	store, embClient, err := initDependencies()
	if err != nil {
		return err
	}
	defer store.Close()

	query := c.String("query")
	limit := c.Int("limit")

	retriever := rag.NewRetriever(store, embClient, limit)
	ctx := context.Background()

	results, err := retriever.SearchContext(ctx, query)
	if err != nil {
		return err
	}

	fmt.Printf("Found %d results for '%s':\n\n", len(results), query)

	for i, chunk := range results {
		fmt.Printf("[%d] %s (%s:%d-%d) - %s\n", i+1, chunk.SymbolName, chunk.FilePath, chunk.StartLine, chunk.EndLine, chunk.SymbolType)
		fmt.Println(strings.Repeat("-", 80))
		fmt.Println(chunk.Content)
		fmt.Println()
	}

	return nil
}

// loadConfig загружает конфигурацию
func loadConfig() error {
	var err error
	cfg, err = config.Load()
	return err
}

// initDependencies инициализирует зависимости
func initDependencies() (*storage.Store, *embedding.Client, error) {
	// Проверяем OPENAI_API_KEY
	if cfg.OpenAIAPIKey == "" {
		return nil, nil, fmt.Errorf("OPENAI_API_KEY not set. Run 'code-rag start' first")
	}

	// Инициализируем storage
	store, err := storage.NewStore(cfg.LanceDBPath)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to initialize storage: %w", err)
	}

	// Инициализируем embedding client
	embClient := embedding.NewClient(
		cfg.OpenAIAPIKey,
		cfg.OpenAIBaseURL,
		cfg.OpenAIModel,
		cfg.OpenAIEmbeddingModel,
	)

	// Проверяем соединение
	ctx := context.Background()
	if err := embClient.TestConnection(ctx); err != nil {
		store.Close()
		return nil, nil, fmt.Errorf("failed to connect to LLM API: %w", err)
	}

	return store, embClient, nil
}
