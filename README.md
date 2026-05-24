# Code-aware RAG - Production-Ready Self-Hosted System

**Code-aware RAG (Retrieval-Augmented Generation)** — это production-ready система для семантического поиска и анализа кода в репозиториях, написанная на Go.

## ✨ Ключевые возможности

- **Code-aware Chunking**: Парсинг кода через Tree-sitter по функциям, классам, методам, модулям
- **Multiple Language Support**: Go, PHP, React (TypeScript/JSX), Python, JavaScript, Java, Rust, C#
- **Rich Metadata**: file_path, repo_name, language, symbol_name, symbol_type, start_line, end_line, parent_symbol
- **Vector Database**: LanceDB для хранения и поиска embeddings
- **OpenAI-compatible API**: Поддержка Ollama, vLLM, LM Studio через конфиг
- **MCP Server**: Model Context Protocol через HTTP для подключения к Cursor, Claude Desktop, Windsurf
- **CLI + Web UI**: Полнофункциональный интерфейс командной строки и веб-интерфейс
- **Manual Indexing**: `make reindex` — полная переиндексация, `make index` — доиндексация

## 📋 Требования

- Go 1.23+
- OpenAI API Key (или совместимый сервис)
- 2GB+ свободной памяти для LanceDB

## 🚀 Быстрый старт

### 1. Инициализация проекта

```bash
# Клонируем репозиторий
git clone https://github.com/ozonar/ascode.git
cd code-rag

# Загружаем зависимости
make install-deps

# Запускаем интерактивный wizard
make start
```

Wizard попросит:
- OpenAI API Key (или base URL для Ollama/vLLM)
- Модель для чата и embeddings
- Порты для HTTP и MCP серверов
- Пути к репозиториям и документам

### 2. Добавление репозитория

```bash
# Интерактивное добавление репозитория
make add-repo

# Или через CLI
./bin/code-rag add-repo
```

### 3. Индексация

```bash
# Полная переиндексация всех репозиториев
make reindex

# Доиндексация missing/changed файлов
make index
```

### 4. Запуск серверов

```bash
# HTTP сервер (http://localhost:8080)
make serve

# В другом терминале: MCP сервер (http://localhost:3000)
make serve-mcp
```

## 📚 Использование

### CLI

```bash
# Поиск кода
./bin/code-rag search --query "authentication middleware" --limit 10

# Чат с RAG
./bin/code-rag chat --query "Как реализована обработка ошибок в API?"

# Индексирование
./bin/code-rag index

# Полная переиндексация
./bin/code-rag reindex
```

### HTTP API

```bash
# Health check
curl http://localhost:8080/health

# Поиск кода
curl -X POST http://localhost:8080/api/search \
  -H "Content-Type: application/json" \
  -d '{"query": "authorization", "k": 5}'

# Чат
curl -X POST http://localhost:8080/api/chat \
  -H "Content-Type: application/json" \
  -d '{"query": "How is error handling implemented?"}'

# Получить статистику индекса
curl http://localhost:8080/stats
```

### Web UI

Откройте в браузере: `http://localhost:8080`

## 🔌 MCP Integration

### Cursor IDE

1. Откройте `.cursor/rules` или `cursor.json`
2. Добавьте конфигурацию:

```json
{
  "mcpServers": {
    "code-rag": {
      "url": "http://localhost:3000"
    }
  }
}
```

### Claude Desktop

1. Отредактируйте `~/.config/Claude/claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "code-rag": {
      "command": "curl",
      "args": ["http://localhost:3000/mcp"]
    }
  }
}
```

### Windsurf

Аналогично Cursor IDE.

## 🏗️ Архитектура

```
├── cmd/code-rag/           # CLI приложение
├── internal/
│   ├── config/             # Конфигурация
│   ├── chunking/           # Tree-sitter парсинг и разбиение на chunks
│   ├── indexing/           # Индексация кода
│   ├── embedding/          # OpenAI-compatible API клиент
│   ├── rag/                # Retrieval и генерация ответов
│   ├── storage/            # LanceDB интеграция
│   ├── api/                # HTTP API handlers
│   ├── mcp/                # MCP сервер
│   └── wizard/             # CLI wizard для конфигурации
├── go.mod                  # Зависимости
├── Makefile                # Build targets
└── .env.example            # Пример конфигурации
```

## 📝 Конфигурация (.env)

```env
# OpenAI Compatible API
OPENAI_API_KEY=sk-xxx
OPENAI_BASE_URL=https://api.openai.com/v1
OPENAI_MODEL=gpt-4-turbo
OPENAI_EMBEDDING_MODEL=text-embedding-3-large

# Server
HTTP_PORT=8080
HTTP_HOST=0.0.0.0

# MCP Server
MCP_PORT=3000
MCP_HOST=0.0.0.0

# Database
LANCEDB_PATH=./data/lancedb

# Repository Paths
REPOS_DIR=./repos
DOCS_DIR=./docs

# RAG
CHUNK_SIZE=1024
CHUNK_OVERLAP=128
TOP_K=5
```

## 🔧 Поддерживаемые языки программирования

| Язык | Поддержка |
|------|-----------|
| Go | ✅ Обязательная |
| PHP | ✅ Обязательная |
| TypeScript | ✅ Обязательная |
| React/JSX | ✅ Обязательная |
| Python | ✅ Дополнительная |
| JavaScript | ✅ Дополнительная |
| Java | ✅ Дополнительная |
| Rust | ✅ Дополнительная |
| C# | ✅ Дополнительная |

## 🔗 Поддерживаемые источники

- **Локальные репозитории**: Git, SVN и т.д.
- **Документы**: Markdown, TXT
- **Будущее**: Jira, Confluence, GitHub Wiki

## 🚀 Advanced Configuration

### Использование Ollama локально

```bash
# .env
OPENAI_BASE_URL=http://localhost:11434/v1
OPENAI_MODEL=llama2
OPENAI_EMBEDDING_MODEL=llama2
```

### Использование vLLM

```bash
# .env
OPENAI_BASE_URL=http://localhost:8000/v1
OPENAI_MODEL=meta-llama/Llama-2-7b-hf
OPENAI_EMBEDDING_MODEL=text-embedding-3-large
```

## 📊 Performance Tips

1. **Оптимизация chunk size**:
   - Меньше (512) — больше chunks, точнее поиск
   - Больше (2048) — быстрее индексация, меньше требования к памяти

2. **Параллельная индексация**:
   - Модифицируйте `internal/indexing/indexer.go` для использования goroutines

3. **Кэширование embeddings**:
   - Используйте Redis для кэша embeddings

## 🧪 Тестирование

```bash
# Все тесты
make test

# С coverage
go test -cover ./...

# Конкретный пакет
go test -v ./internal/chunking
```

## 📦 Production Deployment

### Docker

```dockerfile
FROM golang:1.23-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o code-rag ./cmd/code-rag

FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /app
COPY --from=builder /app/code-rag .
EXPOSE 8080 3000
CMD ["./code-rag", "serve"]
```

### Systemd Service

```ini
[Unit]
Description=Code-aware RAG Server
After=network.target

[Service]
Type=simple
User=code-rag
WorkingDirectory=/opt/code-rag
ExecStart=/opt/code-rag/bin/code-rag serve
Environment="LANCEDB_PATH=/var/lib/code-rag/lancedb"
Restart=on-failure

[Install]
WantedBy=multi-user.target
```

## 🔒 Security

- API Key защищен в `.env` (не добавляйте в git)
- MCP сервер слушает локально по умолчанию
- Валидация всех входных данных
- CORS включен для локального использования

## 🐛 Troubleshooting

### "OPENAI_API_KEY not set"
```bash
make start  # Запустите wizard
# или отредактируйте .env вручную
```

### "Failed to connect to LanceDB"
```bash
rm -rf ./data/lancedb
make reindex
```

### "Parsing failed"
- Проверьте, поддерживается ли язык
- Убедитесь, что файл имеет корректный синтаксис

## 📖 API Reference

### Search
```
POST /api/search
{
  "query": "string",
  "k": 5
}
```

### Chat
```
POST /api/chat
{
  "query": "string"
}
```

### MCP Tools
- `search_code` — поиск кода
- `analyze_code` — анализ и рекомендации

## 📄 License

MIT License

## 🤝 Contributing

Contributions welcome! Пожалуйста:
1. Fork репозиторий
2. Создайте feature branch (`git checkout -b feature/amazing-feature`)
3. Commit изменения (`git commit -m 'Add amazing feature'`)
4. Push в branch (`git push origin feature/amazing-feature`)
5. Откройте Pull Request

## 📞 Support

- Issues: GitHub Issues
- Discussions: GitHub Discussions
- Email: support@example.com

---

**Развивается активно. Следите за обновлениями! ⭐**
