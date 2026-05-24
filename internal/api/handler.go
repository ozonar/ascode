package api

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/sirupsen/logrus"
	"github.com/ozonar/ascode/internal/indexing"
	"github.com/ozonar/ascode/internal/rag"
	"github.com/ozonar/ascode/internal/storage"
)

// Handler обрабатывает HTTP запросы
type Handler struct {
	retriever *rag.Retriever
	indexer   *indexing.Indexer
	store     *storage.Store
	logger    *logrus.Logger
}

// NewHandler создает новый Handler
func NewHandler(retriever *rag.Retriever, indexer *indexing.Indexer, store *storage.Store) *Handler {
	return &Handler{
		retriever: retriever,
		indexer:   indexer,
		store:     store,
		logger:    logrus.New(),
	}
}

// RegisterRoutes регистрирует все HTTP маршруты
func (h *Handler) RegisterRoutes(r chi.Router) {
	r.Get("/health", h.Health)
	r.Get("/stats", h.Stats)

	// RAG API
	r.Post("/api/search", h.Search)
	r.Post("/api/chat", h.Chat)

	// Admin API
	r.Post("/api/index/repo", h.IndexRepo)
	r.Post("/api/index/file", h.IndexFile)
	r.Post("/api/index/reindex", h.Reindex)

	// UI
	r.Get("/", h.ServeUI)
}

// Health проверяет здоровье сервера
func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Stats возвращает статистику индекса
func (h *Handler) Stats(w http.ResponseWriter, r *http.Request) {
	stats, err := h.store.Stats(r.Context())
	if err != nil {
		h.writeError(w, 500, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(stats)
}

// Search ищет chunks по запросу
func (h *Handler) Search(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query string `json:"query"`
		K     int    `json:"k"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, 400, "invalid request")
		return
	}

	if req.K <= 0 {
		req.K = 5
	}

	results, err := h.retriever.SearchContext(r.Context(), req.Query)
	if err != nil {
		h.writeError(w, 500, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"results": results,
		"count":   len(results),
	})
}

// Chat отправляет запрос и получает ответ с контекстом
func (h *Handler) Chat(w http.ResponseWriter, r *http.Request) {
	var req struct {
		Query string `json:"query"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, 400, "invalid request")
		return
	}

	if req.Query == "" {
		h.writeError(w, 400, "query is required")
		return
	}

	// Получаем ответ
	answer, context, err := h.retriever.Answer(r.Context(), req.Query, 4000)
	if err != nil {
		h.writeError(w, 500, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"answer":  answer,
		"context": context,
	})
}

// IndexRepo индексирует репозиторий
func (h *Handler) IndexRepo(w http.ResponseWriter, r *http.Request) {
	var req struct {
		RepoPath string `json:"repo_path"`
		RepoName string `json:"repo_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, 400, "invalid request")
		return
	}

	if err := h.indexer.IndexRepo(r.Context(), req.RepoPath, req.RepoName); err != nil {
		h.writeError(w, 500, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// IndexFile индексирует файл
func (h *Handler) IndexFile(w http.ResponseWriter, r *http.Request) {
	var req struct {
		FilePath string `json:"file_path"`
		RepoName string `json:"repo_name"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.writeError(w, 400, "invalid request")
		return
	}

	if err := h.indexer.IndexFile(r.Context(), req.FilePath, req.RepoName); err != nil {
		h.writeError(w, 500, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

// Reindex переиндексирует все репозитории
func (h *Handler) Reindex(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать переиндексацию
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "reindex started"})
}

// ServeUI служит пользовательским интерфейсом
func (h *Handler) ServeUI(w http.ResponseWriter, r *http.Request) {
	// TODO: Реализовать простой UI
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write([]byte(htmlUI))
}

// writeError записывает ошибку в ответ
func (h *Handler) writeError(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	json.NewEncoder(w).Encode(map[string]string{"error": message})
}

// htmlUI простой HTML интерфейс
const htmlUI = `
<!DOCTYPE html>
<html>
<head>
	<title>Code-aware RAG</title>
	<meta charset="UTF-8">
	<style>
		* { margin: 0; padding: 0; box-sizing: border-box; }
		body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; background: #0d1117; color: #c9d1d9; }
		.container { max-width: 1200px; margin: 0 auto; padding: 20px; }
		header { text-align: center; margin-bottom: 40px; }
		h1 { font-size: 2.5em; margin-bottom: 10px; }
		chat-box { background: #161b22; border: 1px solid #30363d; border-radius: 6px; padding: 20px; }
		.input-group { display: flex; gap: 10px; margin-bottom: 20px; }
		input { flex: 1; padding: 10px; background: #0d1117; border: 1px solid #30363d; color: #c9d1d9; border-radius: 6px; }
		button { padding: 10px 20px; background: #238636; border: none; color: white; border-radius: 6px; cursor: pointer; }
		button:hover { background: #2ea043; }
		.results { margin-top: 20px; }
		.result-item { background: #0d1117; border: 1px solid #30363d; border-radius: 6px; padding: 15px; margin-bottom: 10px; }
		.result-meta { font-size: 0.9em; color: #8b949e; margin-bottom: 10px; }
		.result-content { font-family: 'Monaco', monospace; font-size: 0.85em; background: #161b22; padding: 10px; border-radius: 4px; overflow-x: auto; }
		.markdown-body { font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', sans-serif; }
		.markdown-body h1, .markdown-body h2, .markdown-body h3 { color: #c9d1d9; margin-top: 1em; }
		.markdown-body code { background: #161b22; padding: 2px 6px; border-radius: 4px; }
		.markdown-body pre { background: #161b22; padding: 10px; border-radius: 6px; overflow-x: auto; }
	</style>
	<script src="/static/marked.min.js"></script>
</head>
<body>
	<div class="container">
		<header>
			<h1>Code-aware RAG</h1>
			<p>Поиск по вашей кодовой базе</p>
		</header>

		<div class="chat-box">
			<div class="input-group">
				<input type="text" id="query" placeholder="Задайте вопрос о коде..." />
				<button onclick="search()">Поиск</button>
			</div>
			<div id="results" class="results"></div>
		</div>
	</div>

	<script>
		async function search() {
			const query = document.getElementById('query').value;
			if (!query) return;

			const resultsDiv = document.getElementById('results');
			resultsDiv.innerHTML = '<p>Поиск...</p>';

			try {
				const response = await fetch('/api/chat', {
					method: 'POST',
					headers: { 'Content-Type': 'application/json' },
					body: JSON.stringify({ query })
				});

				const data = await response.json();

				// Рендеринг ответа с поддержкой Markdown
				let answerHtml = 'Нет ответа';
				if (data.answer) {
					if (typeof marked !== 'undefined') {
						answerHtml = marked.parse(data.answer);
					} else {
						answerHtml = data.answer.replace(/</g, '<').replace(/>/g, '>');
					}
				}

				let html = '<div class="result-item"><strong>Ответ:</strong><div class="markdown-body">' + answerHtml + '</div></div>';

				if (data.context && data.context.length) {
					html += '<h3>Релевантный код:</h3>';
					data.context.forEach(chunk => {
						html += '<div class="result-item">' +
							'<div class="result-meta">' +
							chunk.FilePath + ' (' + chunk.SymbolName + ':' + chunk.StartLine + '-' + chunk.EndLine + ')' +
							'</div>' +
							'<div class="result-content">' + (chunk.Content || '').replace(/</g, '<').replace(/>/g, '>') + '</div>' +
							'</div>';
					});
				}

				resultsDiv.innerHTML = html;
			} catch (err) {
				resultsDiv.innerHTML = '<p style="color: red">Ошибка: ' + err.message + '</p>';
			}
		}

		document.getElementById('query').addEventListener('keypress', e => {
			if (e.key === 'Enter') search();
		});
	</script>
</body>
</html>
`
