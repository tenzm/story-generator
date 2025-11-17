#!/bin/bash

echo "🚀 Запуск генератора мини-историй в Docker..."
echo ""

# Проверка Docker
if ! command -v docker &> /dev/null; then
    echo "❌ Docker не установлен. Установите Docker и попробуйте снова."
    exit 1
fi

# Проверка Docker Compose
if ! command -v docker-compose &> /dev/null; then
    echo "❌ Docker Compose не установлен. Установите Docker Compose и попробуйте снова."
    exit 1
fi

# Запуск всех сервисов
echo "📦 Запуск всех сервисов..."
docker-compose up -d --build

echo "⏳ Ожидание запуска сервисов (30 секунд)..."
sleep 30

# Проверка Ollama
echo "🤖 Проверка Ollama..."
if docker exec lab003_ollama ollama list 2>/dev/null | grep -q "llama2"; then
    echo "✅ Модель llama2 уже загружена"
else
    echo "📥 Загрузка модели llama2 (это может занять несколько минут)..."
    docker exec lab003_ollama ollama pull llama2
fi

echo ""
echo "✅ Все сервисы запущены!"
echo ""
echo "🌐 Приложение доступно на: http://localhost"
echo "📊 API Characters: http://localhost/api/characters"
echo "📚 API Stories: http://localhost/api/stories"
echo "🏥 Health check: http://localhost/health"
echo ""
echo "📋 Управление:"
echo "  docker-compose logs -f           # Посмотреть логи"
echo "  docker-compose down              # Остановить сервисы"
echo "  docker-compose ps                # Статус сервисов"
echo ""
