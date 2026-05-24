package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/sirupsen/logrus"
	"github.com/ozonar/ascode/internal/rag"
)

// MCPServer реализует Model Context Protocol через HTTP
type MCPServer struct {
	retriever *rag.Retriever
	logger    *logrus.Logger
}

// NewMCPServer создает новый MCP сервер
func NewMCPServer(retriever *rag.Retriever) *MCPServer {
	return &MCPServer{
		retriever: retriever,
		logger:    logrus.New(),
	}
}

// RegisterRoutes регистрирует MCP маршруты
func (m *MCPServer) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("/mcp/resources/list", m.ListResources)
	mux.HandleFunc("/mcp/resources/read", m.ReadResource)
	mux.HandleFunc("/mcp/tools/list", m.ListTools)
	mux.HandleFunc("/mcp/tools/call", m.CallTool)
}

// ListResources возвращает список доступных ресурсов (chunks)
func (m *MCPServer) ListResources(w http.ResponseWriter, r *http.Request) {
	resources := []map[string]interface{}{
		{
			"name":     "code_search",
			"description": "Поиск кода в репозитории",
			"mimeType": "application/json",
		},
		{
			"name":     "code_analysis",
			"description": "Анализ кода и ответы на вопросы",
			"mimeType": "application/json",
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"resources": resources,
	})
}

// ReadResource читает ресурс
func (m *MCPServer) ReadResource(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")

	if name == "" {
		http.Error(w, "name parameter required", http.StatusBadRequest)
		return
	}

	// TODO: Реализовать чтение специфических ресурсов
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"name": name,
		"data": "resource data",
	})
}

// ListTools возвращает список доступных инструментов
func (m *MCPServer) ListTools(w http.ResponseWriter, r *http.Request) {
	tools := []map[string]interface{}{
		{
			"name": "search_code",
			"description": "Поиск кода по запросу",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]string{
						"type": "string",
						"description": "Поисковый запрос",
					},
					"limit": map[string]interface{}{
						"type": "integer",
						"description": "Максимальное количество результатов",
						"default": 5,
					},
				},
				"required": []string{"query"},
			},
		},
		{
			"name": "analyze_code",
			"description": "Анализировать код и получить рекомендации",
			"inputSchema": map[string]interface{}{
				"type": "object",
				"properties": map[string]interface{}{
					"query": map[string]string{
						"type": "string",
						"description": "Вопрос об анализе",
					},
				},
				"required": []string{"query"},
			},
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"tools": tools,
	})
}

// CallTool вызывает инструмент
func (m *MCPServer) CallTool(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Name   string                 `json:"name"`
		Input  map[string]interface{} `json:"input"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, fmt.Sprintf("decode error: %v", err), http.StatusBadRequest)
		return
	}

	var result interface{}
	var err error

	switch req.Name {
	case "search_code":
		result, err = m.searchCode(r.Context(), req.Input)
	case "analyze_code":
		result, err = m.analyzeCode(r.Context(), req.Input)
	default:
		http.Error(w, "unknown tool", http.StatusBadRequest)
		return
	}

	if err != nil {
		http.Error(w, fmt.Sprintf("tool error: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"result": result,
	})
}

// searchCode ищет код по запросу
func (m *MCPServer) searchCode(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	query, ok := input["query"].(string)
	if !ok || query == "" {
		return nil, fmt.Errorf("query is required")
	}

	limit := 5
	if l, ok := input["limit"].(float64); ok {
		limit = int(l)
	}

	// Сохраняем оригинальный retriever limit
	origK := m.retriever.TopK()
	m.retriever.SetTopK(limit)

	results, err := m.retriever.SearchContext(ctx, query)

	// Восстанавливаем оригинальный limit
	m.retriever.SetTopK(origK)

	if err != nil {
		return nil, err
	}

	return results, nil
}

// analyzeCode анализирует код и дает рекомендации
func (m *MCPServer) analyzeCode(ctx context.Context, input map[string]interface{}) (interface{}, error) {
	query, ok := input["query"].(string)
	if !ok || query == "" {
		return nil, fmt.Errorf("query is required")
	}

	answer, context, err := m.retriever.Answer(ctx, query, 4000)
	if err != nil {
		return nil, err
	}

	return map[string]interface{}{
		"answer": answer,
		"context": context,
	}, nil
}
