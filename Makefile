.PHONY: help docker-up docker-down docker-logs docker-build infra-up infra-down infra-logs characters-run stories-run frontend-install frontend-run clean

help:
	@echo "Доступные команды:"
	@echo ""
	@echo "Docker команды:"
	@echo "  make docker-up         - Запустить все сервисы в Docker"
	@echo "  make docker-down       - Остановить все сервисы"
	@echo "  make docker-logs       - Посмотреть логи всех сервисов"
	@echo "  make docker-build      - Пересобрать и запустить сервисы"
	@echo "  make ollama-pull       - Загрузить модель llama2"
	@echo ""
	@echo "Локальная разработка:"
	@echo "  make infra-up          - Запустить PostgreSQL и Ollama"
	@echo "  make infra-down        - Остановить инфраструктуру"
	@echo "  make infra-logs        - Посмотреть логи инфраструктуры"
	@echo "  make characters-run    - Запустить сервис персонажей"
	@echo "  make stories-run       - Запустить сервис историй"
	@echo "  make frontend-install  - Установить зависимости frontend"
	@echo "  make frontend-run      - Запустить frontend"
	@echo "  make clean             - Очистить временные файлы"

# Docker команды
docker-up:
	docker-compose up -d
	@echo ""
	@echo "✅ Все сервисы запущены!"
	@echo "🌐 Приложение доступно на: http://localhost"
	@echo "📊 API Characters: http://localhost/api/characters"
	@echo "📚 API Stories: http://localhost/api/stories"
	@echo ""
	@echo "⚠️  Не забудьте загрузить модель Ollama:"
	@echo "   make ollama-pull"

docker-down:
	docker-compose down

docker-logs:
	docker-compose logs -f

docker-build:
	docker-compose up -d --build

# Инфраструктура для локальной разработки
infra-up:
	docker-compose up -d postgres ollama
	@echo "Инфраструктура запущена!"
	@echo "PostgreSQL: localhost:5432"
	@echo "Ollama: localhost:11434"

infra-down:
	docker-compose down

infra-logs:
	docker-compose logs -f postgres ollama

ollama-pull:
	@echo "Загрузка модели llama2 (это может занять несколько минут)..."
	docker exec -it lab003_ollama ollama pull llama2
	@echo "✅ Модель загружена!"

# Локальная разработка
characters-run:
	cd backend/characters && go mod download && go run cmd/main.go

stories-run:
	cd backend/stories && go mod download && go run cmd/main.go

frontend-install:
	cd frontend && npm install

frontend-run:
	cd frontend && npm start

clean:
	rm -rf backend/characters/.env
	rm -rf backend/stories/.env
	rm -rf frontend/.env
	rm -rf frontend/node_modules
	rm -rf frontend/build
