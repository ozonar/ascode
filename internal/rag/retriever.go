package rag

import (
	"context"
	"fmt"

	"github.com/sashabaranov/go-openai"
	"github.com/ozonar/ascode/internal/embedding"
	"github.com/ozonar/ascode/internal/storage"
)

// Retriever управляет поиском релевантных chunks и генерацией ответов
type Retriever struct {
	store      *storage.Store
	embClient  *embedding.Client
	topK       int
	maxCtxLen  int
}

// NewRetriever создает новый Retriever
func NewRetriever(store *storage.Store, embClient *embedding.Client, topK int) *Retriever {
	return &Retriever{
		store:     store,
		embClient: embClient,
		topK:      topK,
		maxCtxLen: 4000,
	}
}

// SearchContext ищет релевантный контекст для запроса
func (r *Retriever) SearchContext(ctx context.Context, query string) ([]storage.ChunkRecord, error) {
	// Получаем embedding для запроса
	embedding, err := r.embClient.GetEmbedding(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("failed to get query embedding: %w", err)
	}

	// Ищем похожие chunks
	results, err := r.store.SearchSimilar(ctx, embedding, r.topK)
	if err != nil {
		return nil, fmt.Errorf("search failed: %w", err)
	}

	return results, nil
}

// Answer генерирует ответ на основе контекста и запроса
func (r *Retriever) Answer(ctx context.Context, query string, contextLimit int) (string, []storage.ChunkRecord, error) {
	// Ищем релевантный контекст
	results, err := r.SearchContext(ctx, query)
	if err != nil {
		return "", nil, err
	}

	// Формируем контекст из top результатов
	contextStr := r.buildContext(results, contextLimit)

	// Подготавливаем сообщение для LLM
	messages := []openai.ChatCompletionMessage{
		{
			Role: "system",
			Content: `You are an expert code assistant with deep knowledge of multiple programming languages. 
You analyze code, architecture, and help developers understand and work with their codebase.
When answering questions, be specific, cite the exact locations in code, and provide practical advice.`,
		},
		{
			Role: "user",
			Content: fmt.Sprintf(`Based on the following code context, please answer this question: %s

Context:
%s`, query, contextStr),
		},
	}

	// Получаем ответ от LLM
	response, err := r.embClient.Chat(ctx, messages, 0.7)
	if err != nil {
		return "", results, fmt.Errorf("failed to get LLM response: %w", err)
	}

	return response, results, nil
}

// buildContext формирует строку контекста из chunks
func (r *Retriever) buildContext(results []storage.ChunkRecord, limit int) string {
	if limit <= 0 {
		limit = r.maxCtxLen
	}

	var context string
	totalLen := 0

	for _, result := range results {
		chunk := fmt.Sprintf(`
## %s (%s:%d-%d)
Language: %s
Type: %s
---
%s
---
`, result.SymbolName, result.FilePath, result.StartLine, result.EndLine, result.Language, result.SymbolType, result.Content)

		if totalLen+len(chunk) > limit {
			break
		}

		context += chunk
		totalLen += len(chunk)
	}

	return context
}

// AnswerWithStreaming генерирует ответ с потоковой передачей (будущая реализация)
func (r *Retriever) AnswerWithStreaming(ctx context.Context, query string, contextLimit int, onChunk func(string)) error {
	// TODO: Реализовать streaming с использованием Server-Sent Events
	return nil
}

// TopK возвращает значение topK (количество возвращаемых chunks)
func (r *Retriever) TopK() int {
	return r.topK
}

// SetTopK устанавливает значение topK
func (r *Retriever) SetTopK(k int) {
	r.topK = k
}
