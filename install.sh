#!/bin/bash
set -e

echo "🚀 Code-aware RAG Setup"
echo "======================"

# Проверяем Go
if ! command -v go &> /dev/null; then
    echo "❌ Go не установлен. Пожалуйста установите Go 1.23+"
    exit 1
fi

echo "✓ Go версия: $(go version)"

# Скачиваем зависимости
echo ""
echo "📦 Загружаем зависимости..."
go mod download
go mod tidy

# Собираем проект
echo ""
echo "🔨 Собираем приложение..."
make build

# Запускаем wizard
echo ""
echo "⚙️  Запускаем конфигурацию..."
./bin/code-rag start

echo ""
echo "✅ Установка завершена!"
echo ""
echo "📖 Следующие шаги:"
echo "  1. Добавьте репозиторий:    make add-repo"
echo "  2. Индексируйте код:         make index"
echo "  3. Запустите сервер:         make serve"
echo "  4. Откройте браузер:         http://localhost:8080"
echo ""
