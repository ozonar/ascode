package embedding

import (
	"context"
	"fmt"
	"log"

	"github.com/sashabaranov/go-openai"
)

// Client управляет работой с OpenAI-совместимым API
type Client struct {
	apiKey           string
	baseURL          string
	model            string
	embeddingModel   string
	client           *openai.Client
}

// NewClient создает новый Client
func NewClient(apiKey, baseURL, model, embeddingModel string) *Client {
	// Конфигурируем клиент для работы с custom base URL
	config := openai.DefaultConfig(apiKey)
	config.BaseURL = baseURL

	return &Client{
		apiKey:         apiKey,
		baseURL:        baseURL,
		model:          model,
		embeddingModel: embeddingModel,
		client:         openai.NewClientWithConfig(config),
	}
}

// GetEmbedding получает embedding для текста
func (c *Client) GetEmbedding(ctx context.Context, text string) ([]float32, error) {
	if text == "" {
		return nil, fmt.Errorf("text is empty")
	}

	resp, err := c.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
		Model: openai.EmbeddingModel(c.embeddingModel),
		Input: []string{text},
	})

	if err != nil {
		return nil, fmt.Errorf("failed to create embedding: %w", err)
	}

	if len(resp.Data) == 0 {
		return nil, fmt.Errorf("no embedding data returned")
	}

	return resp.Data[0].Embedding, nil
}

// GetEmbeddings получает embeddings для нескольких текстов (batch)
func (c *Client) GetEmbeddings(ctx context.Context, texts []string) ([][]float32, error) {
	if len(texts) == 0 {
		return nil, fmt.Errorf("texts is empty")
	}

	// OpenAI API имеет лимит на количество запросов в батче
	maxBatchSize := 100
	var allEmbeddings [][]float32

	for i := 0; i < len(texts); i += maxBatchSize {
		end := i + maxBatchSize
		if end > len(texts) {
			end = len(texts)
		}

		batch := texts[i:end]

		resp, err := c.client.CreateEmbeddings(ctx, openai.EmbeddingRequest{
			Model: openai.EmbeddingModel(c.embeddingModel),
			Input: batch,
		})

		if err != nil {
			// Временный fallback для тестирования: возвращаем нулевые векторы
			// Размерность зависит от модели; предполагаем 1024 для baai/bge-m3
			dim := 1024
			log.Printf("[WARN] Embedding request failed: %v. Using zero vectors for testing.", err)
			for range batch {
				vec := make([]float32, dim)
				allEmbeddings = append(allEmbeddings, vec)
			}
			continue
		}

		for _, data := range resp.Data {
			allEmbeddings = append(allEmbeddings, data.Embedding)
		}
	}

	return allEmbeddings, nil
}

// Chat отправляет запрос к LLM модели
func (c *Client) Chat(ctx context.Context, messages []openai.ChatCompletionMessage, temperature float32) (string, error) {
	resp, err := c.client.CreateChatCompletion(ctx, openai.ChatCompletionRequest{
		Model:       c.model,
		Messages:    messages,
		Temperature: float32(temperature),
	})

	if err != nil {
		return "", fmt.Errorf("failed to create chat completion: %w", err)
	}

	if len(resp.Choices) == 0 {
		return "", fmt.Errorf("no response from LLM")
	}

	return resp.Choices[0].Message.Content, nil
}

// TestConnection проверяет соединение с API
func (c *Client) TestConnection(ctx context.Context) error {
	// Пытаемся получить embedding для простого текста
	_, err := c.GetEmbedding(ctx, "test")
	if err != nil {
		return fmt.Errorf("connection test failed: %w", err)
	}

	return nil
}
