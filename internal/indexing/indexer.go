package indexing

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/sirupsen/logrus"
	"github.com/ozonar/ascode/internal/chunking"
	"github.com/ozonar/ascode/internal/embedding"
	"github.com/ozonar/ascode/internal/storage"
)

// Indexer управляет индексацией кода
type Indexer struct {
	store      *storage.Store
	embClient  *embedding.Client
	chunker    *chunking.SimpleChunker
	reposDir   string
	docsDir    string
	chunkSize  int
	chunkOv    int
	logger     *logrus.Logger
}

// NewIndexer создает новый Indexer
func NewIndexer(store *storage.Store, embClient *embedding.Client, reposDir, docsDir string, chunkSize, chunkOverlap int) *Indexer {
	return &Indexer{
		store:     store,
		embClient: embClient,
		chunker:   chunking.NewSimpleChunker(chunkSize, chunkOverlap),
		reposDir:  reposDir,
		docsDir:   docsDir,
		chunkSize: chunkSize,
		chunkOv:   chunkOverlap,
		logger:    logrus.New(),
	}
}

// IndexRepo индексирует репозиторий
func (idx *Indexer) IndexRepo(ctx context.Context, repoPath, repoName string) error {
	idx.logger.Infof("Starting indexing of repository: %s at %s", repoName, repoPath)

	// Удаляем старые chunks этого репо
	if err := idx.store.DeleteByRepo(ctx, repoName); err != nil {
		idx.logger.Warnf("Failed to delete old chunks: %v", err)
	}

	var chunks []chunking.Chunk
	var texts []string

	// Ходим по всем файлам репо
	if err := filepath.Walk(repoPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			// Пропускаем скрытые папки и node_modules
			name := filepath.Base(path)
			if strings.HasPrefix(name, ".") || name == "node_modules" {
				return filepath.SkipDir
			}
			return nil
		}

		// Проверяем расширение файла
		language := chunking.GetLanguageByExtension(path)
		if language == "unknown" {
			return nil
		}

		return idx.indexFile(ctx, path, repoName, &chunks, &texts)
	}); err != nil {
		return fmt.Errorf("failed to walk repo: %w", err)
	}

	return idx.saveChunks(ctx, chunks, texts)
}

// IndexFile индексирует отдельный файл
func (idx *Indexer) IndexFile(ctx context.Context, filePath, repoName string) error {
	idx.logger.Infof("Indexing file: %s", filePath)

	// Удаляем старые chunks этого файла
	if err := idx.store.DeleteByFile(ctx, filePath); err != nil {
		idx.logger.Warnf("Failed to delete old file chunks: %v", err)
	}

	var chunks []chunking.Chunk
	var texts []string

	if err := idx.indexFile(ctx, filePath, repoName, &chunks, &texts); err != nil {
		return err
	}

	return idx.saveChunks(ctx, chunks, texts)
}

// indexFile обрабатывает один файл
func (idx *Indexer) indexFile(ctx context.Context, filePath, repoName string, chunks *[]chunking.Chunk, texts *[]string) error {
	// Читаем файл
	code, err := os.ReadFile(filePath)
	if err != nil {
		idx.logger.Warnf("Failed to read file %s: %v", filePath, err)
		return nil
	}

	language := chunking.GetLanguageByExtension(filePath)
	relPath, _ := filepath.Rel(idx.reposDir, filePath)

	// Парсим код
	parser, err := chunking.NewParser(language)
	if err != nil {
		idx.logger.Warnf("Failed to create parser for %s: %v", filePath, err)
		return nil
	}

	symbols, err := parser.ParseCode(string(code), filePath)
	if err != nil {
		idx.logger.Warnf("Failed to parse file %s: %v", filePath, err)
		return nil
	}

	// Создаем chunks для каждого символа
	for _, symbol := range symbols {
		metadata := chunking.ChunkMetadata{
			FilePath:    relPath,
			RepoName:    repoName,
			Language:    language,
			SymbolName:  symbol.Name,
			SymbolType:  chunking.SymbolTypeToHuman(symbol.Type),
			StartLine:   symbol.StartLine,
			EndLine:     symbol.EndLine,
			ParentSymbol: symbol.ParentSymbol,
			Content:     symbol.Content,
			Hash:        chunking.ComputeHash(symbol.Content),
		}

		// Разбиваем контент на chunks
		fileChunks := idx.chunker.ChunkText(symbol.Content, metadata)
		*chunks = append(*chunks, fileChunks...)

		for _, c := range fileChunks {
			*texts = append(*texts, c.Text)
		}
	}

	idx.logger.Infof("Indexed file %s: found %d symbols", filePath, len(symbols))
	return nil
}

// saveChunks сохраняет chunks с embeddings
func (idx *Indexer) saveChunks(ctx context.Context, chunks []chunking.Chunk, texts []string) error {
	idx.logger.Infof("[DEBUG] saveChunks called with %d chunks, %d texts", len(chunks), len(texts))
	if len(chunks) == 0 {
		idx.logger.Warnf("[DEBUG] No chunks to save")
		return nil
	}

	idx.logger.Infof("Creating embeddings for %d chunks", len(chunks))

	// Получаем embeddings для всех текстов
	embeddings, err := idx.embClient.GetEmbeddings(ctx, texts)
	if err != nil {
		return fmt.Errorf("failed to create embeddings: %w", err)
	}

	idx.logger.Infof("Saving %d chunks to database", len(chunks))

	// Сохраняем в базу
	if err := idx.store.SaveChunks(ctx, chunks, embeddings); err != nil {
		return fmt.Errorf("failed to save chunks: %w", err)
	}

	idx.logger.Infof("Successfully indexed %d chunks", len(chunks))
	return nil
}

// IndexDocs индексирует документы (txt, md, pdf и т.д.)
func (idx *Indexer) IndexDocs(ctx context.Context) error {
	idx.logger.Infof("Starting documentation indexing from %s", idx.docsDir)

	if _, err := os.Stat(idx.docsDir); os.IsNotExist(err) {
		idx.logger.Warnf("Docs directory not found: %s", idx.docsDir)
		return nil
	}

	var chunks []chunking.Chunk
	var texts []string

	if err := filepath.Walk(idx.docsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}

		if info.IsDir() {
			return nil
		}

		// Обрабатываем документы (txt, md)
		if strings.HasSuffix(path, ".txt") || strings.HasSuffix(path, ".md") {
			return idx.indexDoc(path, &chunks, &texts)
		}

		return nil
	}); err != nil {
		return fmt.Errorf("failed to walk docs: %w", err)
	}

	return idx.saveChunks(ctx, chunks, texts)
}

// indexDoc обрабатывает текстовый документ
func (idx *Indexer) indexDoc(filePath string, chunks *[]chunking.Chunk, texts *[]string) error {
	content, err := os.ReadFile(filePath)
	if err != nil {
		idx.logger.Warnf("Failed to read doc %s: %v", filePath, err)
		return nil
	}

	relPath, _ := filepath.Rel(idx.docsDir, filePath)

	metadata := chunking.ChunkMetadata{
		FilePath:   relPath,
		RepoName:   "docs",
		Language:   "markdown",
		SymbolName: relPath,
		SymbolType: "document",
		Content:    string(content),
		Hash:       chunking.ComputeHash(string(content)),
	}

	// Разбиваем на chunks
	docChunks := idx.chunker.ChunkText(string(content), metadata)
	*chunks = append(*chunks, docChunks...)

	for _, c := range docChunks {
		*texts = append(*texts, c.Text)
	}

	return nil
}

// GetStats возвращает статистику индекса
func (idx *Indexer) GetStats(ctx context.Context) (map[string]interface{}, error) {
	return idx.store.Stats(ctx)
}
