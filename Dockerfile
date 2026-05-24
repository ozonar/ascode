FROM golang:1.23-alpine AS builder

# Устанавливаем зависимости
RUN apk add --no-cache git build-base

WORKDIR /app

# Копируем модули
COPY go.mod go.sum ./
RUN go mod download

# Копируем исходный код
COPY . .

# Собираем приложение
RUN CGO_ENABLED=1 GOOS=linux go build -o code-rag ./cmd/code-rag

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Копируем бинарь из builder'а
COPY --from=builder /app/code-rag .

# Создаем необходимые директории
RUN mkdir -p /app/data /app/repos /app/docs

# Переменные окружения
ENV LANCEDB_PATH=/app/data/lancedb
ENV REPOS_DIR=/app/repos
ENV DOCS_DIR=/app/docs
ENV HTTP_HOST=0.0.0.0
ENV MCP_HOST=0.0.0.0

EXPOSE 8080 3000

HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget --no-verbose --tries=1 --spider http://localhost:8080/health || exit 1

ENTRYPOINT ["./code-rag"]
CMD ["serve"]
