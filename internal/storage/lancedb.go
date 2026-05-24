package storage

import (
	"context"
	"fmt"
	"log"

	"github.com/apache/arrow/go/v17/arrow"
	"github.com/apache/arrow/go/v17/arrow/array"
	"github.com/apache/arrow/go/v17/arrow/memory"
	"github.com/lancedb/lancedb-go/pkg/contracts"
	"github.com/lancedb/lancedb-go/pkg/lancedb"
	"github.com/ozonar/ascode/internal/chunking"
)

// Вспомогательные функции для приведения типов из map[string]interface{}
func asString(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}

func asInt32(v interface{}) int32 {
	switch val := v.(type) {
	case int32:
		return val
	case int64:
		return int32(val)
	case float64:
		return int32(val)
	case int:
		return int32(val)
	default:
		return 0
	}
}

func asFloat32Slice(v interface{}) []float32 {
	if slice, ok := v.([]float32); ok {
		return slice
	}
	if slice, ok := v.([]float64); ok {
		res := make([]float32, len(slice))
		for i, f := range slice {
			res[i] = float32(f)
		}
		return res
	}
	return nil
}

// ChunkRecord представляет chunk в LanceDB
type ChunkRecord struct {
	ID           string    `parquet:"id"`
	FilePath     string    `parquet:"file_path"`
	RepoName     string    `parquet:"repo_name"`
	Language     string    `parquet:"language"`
	SymbolName   string    `parquet:"symbol_name"`
	SymbolType   string    `parquet:"symbol_type"`
	StartLine    int32     `parquet:"start_line"`
	EndLine      int32     `parquet:"end_line"`
	ParentSymbol string    `parquet:"parent_symbol"`
	Content      string    `parquet:"content"`
	Embedding    []float32 `parquet:"embedding"`
	Hash         string    `parquet:"hash"`
	Metadata     string    `parquet:"metadata"` // JSON сериализованная metadata
}

// Store управляет работой с LanceDB
type Store struct {
	db           contracts.IConnection
	table        contracts.ITable
	path         string
	embeddingDim int // размерность векторов (0 если неизвестна)
}

// NewStore создает новый Store
func NewStore(path string) (*Store, error) {
	ctx := context.Background()
	conn, err := lancedb.Connect(ctx, path, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to LanceDB: %w", err)
	}

	store := &Store{
		db:           conn,
		path:         path,
		embeddingDim: 0, // неизвестно до первого сохранения
	}

	// Таблица будет инициализирована лениво при первом вызове SaveChunks
	log.Printf("[DEBUG] Store created, table not initialized yet")
	return store, nil
}

// ensureTable гарантирует, что таблица существует с заданной размерностью векторов.
// Если таблица уже существует, но размерность не совпадает, таблица будет пересоздана (данные удалятся).
func (s *Store) ensureTable(ctx context.Context, embeddingDim int) error {
	tableName := "chunks"
	names, err := s.db.TableNames(ctx)
	if err != nil {
		return fmt.Errorf("failed to list tables: %w", err)
	}

	exists := false
	for _, n := range names {
		if n == tableName {
			exists = true
			break
		}
	}

	if exists {
		table, err := s.db.OpenTable(ctx, tableName)
		if err != nil {
			return fmt.Errorf("failed to open existing table: %w", err)
		}
		// Пытаемся определить размерность таблицы через схему (если возможно)
		// Пока что предполагаем, что размерность совпадает с переданной.
		// Если таблица уже была открыта ранее, s.embeddingDim может быть уже установлен.
		// Если s.embeddingDim != embeddingDim, нужно пересоздать таблицу.
		if s.embeddingDim != 0 && s.embeddingDim != embeddingDim {
			log.Printf("[WARN] Table embedding dimension mismatch: stored %d, requested %d. Dropping table.", s.embeddingDim, embeddingDim)
			// Удаляем таблицу
			if err := s.db.DropTable(ctx, tableName); err != nil {
				log.Printf("[ERROR] Failed to drop table: %v", err)
				// Продолжаем использовать существующую таблицу (может привести к ошибкам)
			} else {
				// После удаления создаём новую таблицу
				exists = false
			}
		} else {
			s.table = table
			s.embeddingDim = embeddingDim
			log.Printf("[DEBUG] Opened existing table, assuming embedding dimension %d", embeddingDim)
			return nil
		}
	}

	if !exists {
		// Создаем схему через SchemaBuilder
		schemaBuilder := lancedb.NewSchemaBuilder()
		schemaBuilder.AddStringField("id", false)
		schemaBuilder.AddStringField("file_path", false)
		schemaBuilder.AddStringField("repo_name", false)
		schemaBuilder.AddStringField("language", false)
		schemaBuilder.AddStringField("symbol_name", false)
		schemaBuilder.AddStringField("symbol_type", false)
		schemaBuilder.AddInt32Field("start_line", false)
		schemaBuilder.AddInt32Field("end_line", false)
		schemaBuilder.AddStringField("parent_symbol", false)
		schemaBuilder.AddStringField("content", false)
		// Векторное поле с заданной размерностью
		schemaBuilder.AddVectorField("embedding", embeddingDim, contracts.VectorDataTypeFloat32, false)
		schemaBuilder.AddStringField("hash", false)
		schemaBuilder.AddStringField("metadata", false)

		schema, err := schemaBuilder.Build()
		if err != nil {
			return fmt.Errorf("failed to build schema: %w", err)
		}

		table, err := s.db.CreateTable(ctx, tableName, schema)
		if err != nil {
			return fmt.Errorf("failed to create table: %w", err)
		}
		s.table = table
		s.embeddingDim = embeddingDim
		log.Printf("[DEBUG] Created table with embedding dimension %d", embeddingDim)
		return nil
	}

	// Если мы здесь, значит таблица существовала, мы её удалили и нужно создать заново.
	// Повторяем создание таблицы (код дублируется, но для простоты оставим).
	schemaBuilder := lancedb.NewSchemaBuilder()
	schemaBuilder.AddStringField("id", false)
	schemaBuilder.AddStringField("file_path", false)
	schemaBuilder.AddStringField("repo_name", false)
	schemaBuilder.AddStringField("language", false)
	schemaBuilder.AddStringField("symbol_name", false)
	schemaBuilder.AddStringField("symbol_type", false)
	schemaBuilder.AddInt32Field("start_line", false)
	schemaBuilder.AddInt32Field("end_line", false)
	schemaBuilder.AddStringField("parent_symbol", false)
	schemaBuilder.AddStringField("content", false)
	schemaBuilder.AddVectorField("embedding", embeddingDim, contracts.VectorDataTypeFloat32, false)
	schemaBuilder.AddStringField("hash", false)
	schemaBuilder.AddStringField("metadata", false)

	schema, err := schemaBuilder.Build()
	if err != nil {
		return fmt.Errorf("failed to build schema: %w", err)
	}

	table, err := s.db.CreateTable(ctx, tableName, schema)
	if err != nil {
		return fmt.Errorf("failed to create table: %w", err)
	}
	s.table = table
	s.embeddingDim = embeddingDim
	log.Printf("[DEBUG] Recreated table with embedding dimension %d", embeddingDim)
	return nil
}

// SaveChunks сохраняет chunks с embeddings в базу
func (s *Store) SaveChunks(ctx context.Context, chunks []chunking.Chunk, embeddings [][]float32) error {
	log.Printf("[DEBUG] SaveChunks called with %d chunks, %d embeddings", len(chunks), len(embeddings))
	if len(chunks) != len(embeddings) {
		return fmt.Errorf("chunks and embeddings count mismatch")
	}

	numRecords := len(chunks)
	if numRecords == 0 {
		log.Printf("[DEBUG] No chunks to save")
		return nil
	}

	// Определяем размерность по первому эмбеддингу
	embeddingDim := len(embeddings[0])
	if embeddingDim == 0 {
		return fmt.Errorf("embedding dimension is zero")
	}
	// Проверяем, что все эмбеддинги имеют одинаковую размерность
	for i, emb := range embeddings {
		if len(emb) != embeddingDim {
			return fmt.Errorf("inconsistent embedding dimensions: chunk %d has %d, expected %d", i, len(emb), embeddingDim)
		}
	}

	// Гарантируем, что таблица существует с правильной размерностью
	log.Printf("[DEBUG] Ensuring table with embedding dimension %d", embeddingDim)
	if err := s.ensureTable(ctx, embeddingDim); err != nil {
		return fmt.Errorf("failed to ensure table: %w", err)
	}

	pool := memory.NewGoAllocator()

	// Создаём builders для каждого поля (явно, чтобы избежать приведения типов)
	idBuilder := array.NewStringBuilder(pool)
	defer idBuilder.Release()
	filePathBuilder := array.NewStringBuilder(pool)
	defer filePathBuilder.Release()
	repoNameBuilder := array.NewStringBuilder(pool)
	defer repoNameBuilder.Release()
	languageBuilder := array.NewStringBuilder(pool)
	defer languageBuilder.Release()
	symbolNameBuilder := array.NewStringBuilder(pool)
	defer symbolNameBuilder.Release()
	symbolTypeBuilder := array.NewStringBuilder(pool)
	defer symbolTypeBuilder.Release()
	startLineBuilder := array.NewInt32Builder(pool)
	defer startLineBuilder.Release()
	endLineBuilder := array.NewInt32Builder(pool)
	defer endLineBuilder.Release()
	parentSymbolBuilder := array.NewStringBuilder(pool)
	defer parentSymbolBuilder.Release()
	contentBuilder := array.NewStringBuilder(pool)
	defer contentBuilder.Release()
	// Векторное поле embedding: FixedSizeList<Float32> с динамической размерностью
	embeddingDim32 := int32(embeddingDim)
	embeddingListType := arrow.FixedSizeListOf(embeddingDim32, arrow.PrimitiveTypes.Float32)
	embeddingBuilder := array.NewFixedSizeListBuilder(pool, embeddingDim32, arrow.PrimitiveTypes.Float32)
	defer embeddingBuilder.Release()
	hashBuilder := array.NewStringBuilder(pool)
	defer hashBuilder.Release()
	metadataBuilder := array.NewStringBuilder(pool)
	defer metadataBuilder.Release()

	// Заполняем builders
	log.Printf("[DEBUG] Filling builders for %d chunks, embedding dimension %d", numRecords, embeddingDim)
	for idx, chunk := range chunks {
		meta := chunk.Metadata
		embed := embeddings[idx]

		// Проверяем размерность embedding (уже проверили, но для надёжности)
		if len(embed) != embeddingDim {
			log.Printf("[ERROR] Embedding dimension mismatch: expected %d, got %d", embeddingDim, len(embed))
			return fmt.Errorf("embedding dimension mismatch: expected %d, got %d", embeddingDim, len(embed))
		}

		idBuilder.Append(meta.Hash)
		filePathBuilder.Append(meta.FilePath)
		repoNameBuilder.Append(meta.RepoName)
		languageBuilder.Append(meta.Language)
		symbolNameBuilder.Append(meta.SymbolName)
		symbolTypeBuilder.Append(meta.SymbolType)
		startLineBuilder.Append(int32(meta.StartLine))
		endLineBuilder.Append(int32(meta.EndLine))
		parentSymbolBuilder.Append(meta.ParentSymbol)
		contentBuilder.Append(chunk.Text)
		// Добавляем embedding
		embeddingBuilder.Append(true)
		valueBuilder := embeddingBuilder.ValueBuilder().(*array.Float32Builder)
		valueBuilder.AppendValues(embed, nil)
		hashBuilder.Append(meta.Hash)
		metadataBuilder.Append("{}") // TODO: сериализовать метаданные
	}
	log.Printf("[DEBUG] Builders filled")

	// Создаём массивы
	idArray := idBuilder.NewArray()
	defer idArray.Release()
	filePathArray := filePathBuilder.NewArray()
	defer filePathArray.Release()
	repoNameArray := repoNameBuilder.NewArray()
	defer repoNameArray.Release()
	languageArray := languageBuilder.NewArray()
	defer languageArray.Release()
	symbolNameArray := symbolNameBuilder.NewArray()
	defer symbolNameArray.Release()
	symbolTypeArray := symbolTypeBuilder.NewArray()
	defer symbolTypeArray.Release()
	startLineArray := startLineBuilder.NewArray()
	defer startLineArray.Release()
	endLineArray := endLineBuilder.NewArray()
	defer endLineArray.Release()
	parentSymbolArray := parentSymbolBuilder.NewArray()
	defer parentSymbolArray.Release()
	contentArray := contentBuilder.NewArray()
	defer contentArray.Release()
	embeddingArray := embeddingBuilder.NewArray()
	defer embeddingArray.Release()
	hashArray := hashBuilder.NewArray()
	defer hashArray.Release()
	metadataArray := metadataBuilder.NewArray()
	defer metadataArray.Release()

	// Создаём схему (должна соответствовать схеме таблицы)
	fields := []arrow.Field{
		{Name: "id", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "file_path", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "repo_name", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "language", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "symbol_name", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "symbol_type", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "start_line", Type: arrow.PrimitiveTypes.Int32, Nullable: false},
		{Name: "end_line", Type: arrow.PrimitiveTypes.Int32, Nullable: false},
		{Name: "parent_symbol", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "content", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "embedding", Type: embeddingListType, Nullable: false},
		{Name: "hash", Type: arrow.BinaryTypes.String, Nullable: false},
		{Name: "metadata", Type: arrow.BinaryTypes.String, Nullable: false},
	}
	schema := arrow.NewSchema(fields, nil)

	// Создаём Record
	log.Printf("[DEBUG] Creating Arrow record with %d columns", len(fields))
	columns := []arrow.Array{
		idArray,
		filePathArray,
		repoNameArray,
		languageArray,
		symbolNameArray,
		symbolTypeArray,
		startLineArray,
		endLineArray,
		parentSymbolArray,
		contentArray,
		embeddingArray,
		hashArray,
		metadataArray,
	}
	record := array.NewRecord(schema, columns, int64(numRecords))
	defer record.Release()
	log.Printf("[DEBUG] Arrow record created with %d rows", record.NumRows())

	// Добавляем в таблицу
	log.Printf("[DEBUG] Adding %d records to LanceDB table", numRecords)
	err := s.table.AddRecords(ctx, []arrow.Record{record}, nil)
	if err != nil {
		log.Printf("[ERROR] Failed to add records: %v", err)
		return fmt.Errorf("failed to add records: %w", err)
	}

	log.Printf("[DEBUG] Saved %d chunks to LanceDB", numRecords)
	return nil
}

// SearchSimilar ищет похожие chunks по embedding'у
func (s *Store) SearchSimilar(ctx context.Context, embedding []float32, limit int) ([]ChunkRecord, error) {
	if s.table == nil {
		// Таблица не инициализирована, значит данных нет
		log.Printf("[DEBUG] Table not initialized, returning empty results")
		return []ChunkRecord{}, nil
	}

	// Проверяем размерность embedding (опционально)
	if s.embeddingDim > 0 && len(embedding) != s.embeddingDim {
		log.Printf("[WARN] Embedding dimension mismatch: query has %d, table expects %d", len(embedding), s.embeddingDim)
		// Продолжаем, возможно LanceDB сам справится
	}

	// Используем векторный поиск
	results, err := s.table.VectorSearch(ctx, "embedding", embedding, limit)
	if err != nil {
		return nil, fmt.Errorf("vector search failed: %w", err)
	}

	records := make([]ChunkRecord, 0, len(results))
	for _, row := range results {
		rec := ChunkRecord{
			ID:           asString(row["id"]),
			FilePath:     asString(row["file_path"]),
			RepoName:     asString(row["repo_name"]),
			Language:     asString(row["language"]),
			SymbolName:   asString(row["symbol_name"]),
			SymbolType:   asString(row["symbol_type"]),
			StartLine:    asInt32(row["start_line"]),
			EndLine:      asInt32(row["end_line"]),
			ParentSymbol: asString(row["parent_symbol"]),
			Content:      asString(row["content"]),
			Embedding:    asFloat32Slice(row["embedding"]),
			Hash:         asString(row["hash"]),
			Metadata:     asString(row["metadata"]),
		}
		records = append(records, rec)
	}

	return records, nil
}

// GetByRepo получает все chunks определенного репозитория
func (s *Store) GetByRepo(ctx context.Context, repoName string) ([]ChunkRecord, error) {
	if s.table == nil {
		// Таблица не инициализирована, данных нет
		log.Printf("[DEBUG] Table not initialized, returning empty results for repo %s", repoName)
		return []ChunkRecord{}, nil
	}

	results, err := s.table.SelectWithFilter(ctx, fmt.Sprintf("repo_name = '%s'", repoName))
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	records := make([]ChunkRecord, 0, len(results))
	for _, row := range results {
		rec := ChunkRecord{
			ID:           asString(row["id"]),
			FilePath:     asString(row["file_path"]),
			RepoName:     asString(row["repo_name"]),
			Language:     asString(row["language"]),
			SymbolName:   asString(row["symbol_name"]),
			SymbolType:   asString(row["symbol_type"]),
			StartLine:    asInt32(row["start_line"]),
			EndLine:      asInt32(row["end_line"]),
			ParentSymbol: asString(row["parent_symbol"]),
			Content:      asString(row["content"]),
			Embedding:    asFloat32Slice(row["embedding"]),
			Hash:         asString(row["hash"]),
			Metadata:     asString(row["metadata"]),
		}
		records = append(records, rec)
	}

	return records, nil
}

// DeleteByRepo удаляет все chunks определенного репозитория
func (s *Store) DeleteByRepo(ctx context.Context, repoName string) error {
	if s.table == nil {
		// Таблица не инициализирована, нечего удалять
		log.Printf("[DEBUG] Table not initialized, nothing to delete for repo %s", repoName)
		return nil
	}

	err := s.table.Delete(ctx, fmt.Sprintf("repo_name = '%s'", repoName))
	if err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}
	return nil
}

// DeleteByFile удаляет chunks определенного файла
func (s *Store) DeleteByFile(ctx context.Context, filePath string) error {
	if s.table == nil {
		// Таблица не инициализирована, нечего удалять
		log.Printf("[DEBUG] Table not initialized, nothing to delete for file %s", filePath)
		return nil
	}

	err := s.table.Delete(ctx, fmt.Sprintf("file_path = '%s'", filePath))
	if err != nil {
		return fmt.Errorf("delete failed: %w", err)
	}
	return nil
}

// GetChunksByFile получает chunks определенного файла
func (s *Store) GetChunksByFile(ctx context.Context, filePath string) ([]ChunkRecord, error) {
	if s.table == nil {
		// Таблица не инициализирована, данных нет
		log.Printf("[DEBUG] Table not initialized, returning empty results for file %s", filePath)
		return []ChunkRecord{}, nil
	}

	results, err := s.table.SelectWithFilter(ctx, fmt.Sprintf("file_path = '%s'", filePath))
	if err != nil {
		return nil, fmt.Errorf("query failed: %w", err)
	}

	records := make([]ChunkRecord, 0, len(results))
	for _, row := range results {
		rec := ChunkRecord{
			ID:           asString(row["id"]),
			FilePath:     asString(row["file_path"]),
			RepoName:     asString(row["repo_name"]),
			Language:     asString(row["language"]),
			SymbolName:   asString(row["symbol_name"]),
			SymbolType:   asString(row["symbol_type"]),
			StartLine:    asInt32(row["start_line"]),
			EndLine:      asInt32(row["end_line"]),
			ParentSymbol: asString(row["parent_symbol"]),
			Content:      asString(row["content"]),
			Embedding:    asFloat32Slice(row["embedding"]),
			Hash:         asString(row["hash"]),
			Metadata:     asString(row["metadata"]),
		}
		records = append(records, rec)
	}

	return records, nil
}

// Close закрывает соединение с БД
func (s *Store) Close() error {
	if s.db != nil {
		return s.db.Close()
	}
	return nil
}

// Stats возвращает статистику индекса
func (s *Store) Stats(ctx context.Context) (map[string]interface{}, error) {
	if s.table == nil {
		return map[string]interface{}{"total_chunks": 0}, nil
	}

	count, err := s.table.Count(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to count rows: %w", err)
	}

	return map[string]interface{}{
		"total_chunks": count,
	}, nil
}
