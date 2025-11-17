# Генератор мини-историй / фанфиков

Проект состоит из трех компонентов:
- **backend/characters** - микросервис для управления персонажами
- **backend/stories** - микросервис для управления и генерации историй
- **frontend** - React приложение для взаимодействия с сервисами

Все сервисы объединены через **Nginx reverse proxy** и доступны на порту **80**.

## Архитектура

### Backend сервисы (Golang)
Оба сервиса реализованы с использованием чистой архитектуры:
- `/internal/domain` - доменные модели
- `/internal/usecase` - бизнес-логика
- `/internal/repository` - работа с базой данных
- `/internal/controller` - HTTP handlers
- `/internal/config` - конфигурация
- `/internal/app` - инициализация приложения
- `/cmd/main.go` - точка входа

### Технологии
- **Golang** - backend сервисы
- **PostgreSQL** - база данных
- **Ollama** - генерация текста (LLM)
- **React** - frontend
- **Nginx** - reverse proxy
- **Docker Compose** - оркестрация контейнеров

## Быстрый запуск (Docker Compose)

### 1. Запустить все сервисы

```bash
docker-compose up -d
```

Это запустит:
- PostgreSQL (внутренний порт 5432)
- Ollama (внутренний порт 11434)
- Characters service (внутренний порт 8080)
- Stories service (внутренний порт 8081)
- Frontend (внутренний порт 3000)
- Nginx (внешний порт 80)

### 2. Загрузить модель Ollama

```bash
docker exec -it lab003_ollama ollama pull llama2
```

### 3. Открыть приложение

Откройте браузер: **http://localhost**

### API Endpoints через Nginx

- **Frontend**: `http://localhost/`
- **Characters API**: `http://localhost/api/characters`
- **Stories API**: `http://localhost/api/stories`
- **Health Check**: `http://localhost/health`

### Управление

```bash
# Остановить все сервисы
docker-compose down

# Посмотреть логи
docker-compose logs -f

# Посмотреть логи конкретного сервиса
docker-compose logs -f characters
docker-compose logs -f stories
docker-compose logs -f frontend
docker-compose logs -f nginx

# Пересобрать и запустить
docker-compose up -d --build

# Удалить все (включая volumes)
docker-compose down -v
```

## Локальная разработка (без Docker)

### 1. Запустить инфраструктуру (PostgreSQL и Ollama)

```bash
docker-compose up -d postgres ollama
```

### 2. Загрузить модель Ollama

```bash
docker exec -it lab003_ollama ollama pull llama2
```

### 3. Запустить сервис персонажей

```bash
cd backend/characters
go mod download
go run cmd/main.go
```

Сервис запустится на `http://localhost:8080`

### 4. Запустить сервис историй

```bash
cd backend/stories
go mod download
go run cmd/main.go
```

Сервис запустится на `http://localhost:8081`

### 5. Запустить frontend

```bash
cd frontend

# Создать .env файл для локальной разработки
cat > .env << EOF
REACT_APP_CHARACTERS_API=http://localhost:8080
REACT_APP_STORIES_API=http://localhost:8081
EOF

npm install
npm start
```

Frontend запустится на `http://localhost:3000`

## Использование Makefile

Для упрощения работы с проектом доступны команды:

```bash
make help              # Показать все доступные команды
make infra-up          # Запустить PostgreSQL и Ollama
make infra-down        # Остановить инфраструктуру
make ollama-pull       # Загрузить модель llama2
make characters-run    # Запустить сервис персонажей
make stories-run       # Запустить сервис историй
make frontend-install  # Установить зависимости frontend
make frontend-run      # Запустить frontend
```

## API Endpoints

### Characters API (через Nginx: /api/characters)

- `POST /api/characters/characters` - создать персонажа
- `PUT /api/characters/characters/{id}` - обновить персонажа
- `DELETE /api/characters/characters/{id}` - удалить персонажа
- `GET /api/characters/characters/{id}` - получить персонажа
- `GET /api/characters/characters` - получить список персонажей

### Stories API (через Nginx: /api/stories)

- `POST /api/stories/stories/generate` - сгенерировать историю
- `DELETE /api/stories/stories/{id}` - удалить историю
- `GET /api/stories/stories/{id}` - получить историю
- `GET /api/stories/stories` - получить список историй

## Переменные окружения

### Characters Service
```
HTTP_PORT=8080
DATABASE_URL=postgres://postgres:postgres@postgres:5432/lab003?sslmode=disable
LOG_LEVEL=info
```

### Stories Service
```
HTTP_PORT=8081
DATABASE_URL=postgres://postgres:postgres@postgres:5432/lab003?sslmode=disable
OLLAMA_URL=http://ollama:11434
LOG_LEVEL=info
```

### Frontend
```
# Для Docker/Production с Nginx
REACT_APP_CHARACTERS_API=/api/characters
REACT_APP_STORIES_API=/api/stories

# Для локальной разработки
REACT_APP_CHARACTERS_API=http://localhost:8080
REACT_APP_STORIES_API=http://localhost:8081
```

## Nginx конфигурация

Nginx настроен как reverse proxy:
- `/` → Frontend (React)
- `/api/characters/*` → Characters service
- `/api/stories/*` → Stories service
- `/health` → Health check endpoint

Все сервисы доступны через единый порт 80.

## Миграции базы данных

Миграции запускаются автоматически при старте каждого сервиса с использованием `goose`.

Миграции находятся в:
- `backend/characters/internal/app/migrations/`
- `backend/stories/internal/app/migrations/`

## Разработка

### Тестирование API через Nginx

```bash
# Создать персонажа
curl -X POST http://localhost/api/characters/characters \
  -H "Content-Type: application/json" \
  -d '{
    "name": "Иван",
    "gender": "мужской",
    "age": 25,
    "description": "Храбрый рыцарь"
  }'

# Получить список персонажей
curl http://localhost/api/characters/characters

# Сгенерировать историю
curl -X POST http://localhost/api/stories/stories/generate \
  -H "Content-Type: application/json" \
  -d '{
    "character_ids": [1, 2],
    "theme": "приключение в лесу"
  }'

# Получить список историй
curl http://localhost/api/stories/stories
```

## Структура базы данных

### characters
- id (bigserial)
- name (varchar)
- gender (varchar)
- age (integer)
- description (text)
- created_at (timestamp)
- updated_at (timestamp)

### stories
- id (bigserial)
- title (varchar)
- content (text)
- theme (varchar)
- created_at (timestamp)
- updated_at (timestamp)

### story_characters
- id (bigserial)
- story_id (bigint)
- character_id (bigint)
- character_name (varchar)
- character_gender (varchar)
- character_age (integer)
- character_description (text)
- created_at (timestamp)

## Troubleshooting

### Ollama не отвечает
```bash
# Проверить статус
docker logs lab003_ollama

# Перезапустить
docker-compose restart ollama

# Загрузить модель заново
docker exec -it lab003_ollama ollama pull llama2
```

### Backend сервисы не стартуют
```bash
# Проверить логи
docker-compose logs characters
docker-compose logs stories

# Проверить что PostgreSQL запущен
docker-compose ps postgres

# Пересобрать
docker-compose up -d --build characters stories
```

### Frontend не загружается
```bash
# Проверить логи
docker-compose logs frontend
docker-compose logs nginx

# Пересобрать
docker-compose up -d --build frontend nginx
```
