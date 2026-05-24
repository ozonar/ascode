package storage

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/ozonar/ascode/internal/chunking"
)

// TestNewStore проверяет создание нового Store
func TestNewStore(t *testing.T) {
	// Используем временную директорию для теста
	tmpDir := t.TempDir()

	store, err := NewStore(tmpDir)
	assert.NoError(t, err)
	assert.NotNil(t, store)

	defer store.Close()

	// Проверяем, что таблица создана
	stats, err := store.Stats(context.Background())
	assert.NoError(t, err)
	assert.NotNil(t, stats)
}

// TestSaveAndSearch проверяет сохранение и поиск chunks
func TestSaveAndSearch(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := NewStore(tmpDir)
	assert.NoError(t, err)
	defer store.Close()

	ctx := context.Background()

	// Создаем тестовые chunks
	chunks := []chunking.Chunk{
		{
			Metadata: chunking.ChunkMetadata{
				FilePath:   "test.go",
				RepoName:   "test-repo",
				Language:   "go",
				SymbolName: "TestFunc",
				SymbolType: "function",
				StartLine:  1,
				EndLine:    10,
				Content:    "func TestFunc() {}",
				Hash:       "abc123",
			},
			Text: "TestFunc\n\nfunc TestFunc() {}",
		},
	}

	// Создаем mock embeddings размерности 1536
	embedding := make([]float32, 1536)
	for i := range embedding {
		embedding[i] = float32(i) * 0.001
	}
	embeddings := [][]float32{embedding}

	// Сохраняем chunks
	err = store.SaveChunks(ctx, chunks, embeddings)
	assert.NoError(t, err)

	// Ищем похожие chunks (используя тот же embedding)
	results, err := store.SearchSimilar(ctx, embeddings[0], 1)
	assert.NoError(t, err)
	assert.Greater(t, len(results), 0)
	assert.Equal(t, "TestFunc", results[0].SymbolName)
}

// TestDeleteByRepo проверяет удаление chunks репозитория
func TestDeleteByRepo(t *testing.T) {
	tmpDir := t.TempDir()
	store, err := NewStore(tmpDir)
	assert.NoError(t, err)
	defer store.Close()

	ctx := context.Background()

	// Сохраняем chunk
	chunks := []chunking.Chunk{
		{
			Metadata: chunking.ChunkMetadata{
				FilePath:   "test.go",
				RepoName:   "test-repo",
				Language:   "go",
				SymbolName: "TestFunc",
				SymbolType: "function",
				Content:    "func TestFunc() {}",
				Hash:       "abc123",
			},
			Text: "TestFunc",
		},
	}

	// Создаем mock embedding размерности 1536
	embedding := make([]float32, 1536)
	for i := range embedding {
		embedding[i] = float32(i) * 0.001
	}
	embeddings := [][]float32{embedding}
	err = store.SaveChunks(ctx, chunks, embeddings)
	assert.NoError(t, err)

	// Удаляем chunks репозитория
	err = store.DeleteByRepo(ctx, "test-repo")
	assert.NoError(t, err)

	// Проверяем, что chunks удалены
	results, err := store.GetByRepo(ctx, "test-repo")
	assert.NoError(t, err)
	assert.Equal(t, 0, len(results))
}
