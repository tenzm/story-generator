# Docker Setup для Генератора мини-историй

## Архитектура

```
┌─────────────────────────────────────────────────────────────┐
│                         Port 80                              │
│                      Nginx (Reverse Proxy)                   │
└────┬────────────────────┬────────────────────┬──────────────┘
     │                    │                    │
     │ /                  │ /api/characters   │ /api/stories
     │                    │                    │
┌────▼─────────┐  ┌──────▼──────────┐  ┌─────▼────────────┐
│  Frontend    │  │   Characters     │  │    Stories       │
│  React:3000  │  │   Service:8080   │  │  Service:8081    │
└──────────────┘  └──────┬───────────┘  └─────┬────────────┘
                         │                     │
                         │                     │
                    ┌────▼─────────────────────▼────┐
                    │      PostgreSQL:5432          │
                    └───────────────────────────────┘
                    
                    ┌───────────────────────────────┐
                    │      Ollama:11434             │
                    └───────────────────────────────┘
```

## Сервисы

### 1. PostgreSQL
- **Image**: `postgres:16-alpine`
- **Внутренний порт**: 5432
- **База данных**: lab003
- **Пользователь**: postgres / postgres

### 2. Ollama
- **Image**: `ollama/ollama:latest`
- **Внутренний порт**: 11434
- **Модель**: llama2
- **Назначение**: Генерация текста историй

### 3. Characters Service
- **Build**: `backend/characters/Dockerfile`
- **Внутренний порт**: 8080
- **Маршрут через Nginx**: `/api/characters/*`
- **Зависимости**: PostgreSQL

### 4. Stories Service
- **Build**: `backend/stories/Dockerfile`
- **Внутренний порт**: 8081
- **Маршрут через Nginx**: `/api/stories/*`
- **Зависимости**: PostgreSQL, Ollama

### 5. Frontend
- **Build**: `frontend/Dockerfile`
- **Внутренний порт**: 3000
- **Маршрут через Nginx**: `/`
- **Технология**: React + serve

### 6. Nginx
- **Image**: `nginx:alpine`
- **Внешний порт**: 80
- **Конфигурация**: `nginx.conf`
- **Назначение**: Reverse proxy для всех сервисов

## Dockerfile детали

### Backend Services (Golang)
```dockerfile
# Multi-stage build
1. Builder stage: компиляция Go приложения
2. Final stage: минимальный alpine образ
   - Размер: ~15-20 MB
   - Включает только бинарник
```

### Frontend (React)
```dockerfile
# Multi-stage build
1. Builder stage: npm build
2. Final stage: serve static files
   - Размер: ~50-60 MB
   - Использует serve для статики
```

## Сетевая конфигурация

Все сервисы находятся в одной сети `lab003_network`:
- Сервисы обращаются друг к другу по имени контейнера
- Внешний доступ только через Nginx на порту 80
- PostgreSQL и Ollama не доступны извне

## Volumes

- `postgres_data` - данные PostgreSQL (сохраняются между перезапусками)
- `ollama_data` - модели и данные Ollama (сохраняются между перезапусками)

## Health Checks

### PostgreSQL
```yaml
test: pg_isready -U postgres
interval: 10s
timeout: 5s
retries: 5
```

### Ollama
```yaml
test: curl -f http://localhost:11434/api/tags
interval: 30s
timeout: 10s
retries: 5
```

## Nginx Routing

### Правила маршрутизации

1. **Frontend** (`/`)
   - Все запросы на корневой путь
   - WebSocket support для HMR (development)
   - Статические файлы

2. **Characters API** (`/api/characters/*`)
   - Rewrite: `/api/characters/` → `/`
   - Proxy pass к `characters:8080`
   - CORS headers включены

3. **Stories API** (`/api/stories/*`)
   - Rewrite: `/api/stories/` → `/`
   - Proxy pass к `stories:8081`
   - CORS headers включены

4. **Health Check** (`/health`)
   - Простой endpoint для мониторинга
   - Возвращает 200 OK

## Команды

### Запуск
```bash
# Запустить все сервисы
docker-compose up -d

# Запустить с пересборкой
docker-compose up -d --build

# Запустить только инфраструктуру
docker-compose up -d postgres ollama
```

### Логи
```bash
# Все сервисы
docker-compose logs -f

# Конкретный сервис
docker-compose logs -f characters
docker-compose logs -f stories
docker-compose logs -f frontend
docker-compose logs -f nginx
```

### Управление
```bash
# Остановить все
docker-compose down

# Остановить и удалить volumes
docker-compose down -v

# Пересобрать конкретный сервис
docker-compose up -d --build characters

# Рестарт сервиса
docker-compose restart stories
```

### Статус
```bash
# Список сервисов
docker-compose ps

# Использование ресурсов
docker stats
```

## Отладка

### Войти в контейнер
```bash
docker exec -it lab003_characters sh
docker exec -it lab003_stories sh
docker exec -it lab003_frontend sh
docker exec -it lab003_nginx sh
```

### Проверить логи Nginx
```bash
docker exec lab003_nginx cat /var/log/nginx/access.log
docker exec lab003_nginx cat /var/log/nginx/error.log
```

### Проверить подключение к БД
```bash
docker exec -it lab003_postgres psql -U postgres -d lab003
```

### Тестировать через Nginx
```bash
# Health check
curl http://localhost/health

# Characters API
curl http://localhost/api/characters/characters

# Stories API
curl http://localhost/api/stories/stories
```

## Production рекомендации

1. **Secrets Management**
   - Не храните пароли в docker-compose.yml
   - Используйте Docker secrets или .env файлы

2. **Volumes**
   - Настройте регулярные бэкапы PostgreSQL
   - Ollama модели можно сохранить отдельно

3. **Nginx**
   - Добавьте SSL/TLS сертификаты
   - Настройте rate limiting
   - Добавьте кэширование статики

4. **Monitoring**
   - Добавьте Prometheus metrics
   - Настройте централизованное логирование
   - Health checks для всех сервисов

5. **Security**
   - Запускайте контейнеры не от root
   - Сканируйте образы на уязвимости
   - Ограничьте ресурсы контейнеров

## Размеры образов

После сборки:
- `lab003_characters`: ~20 MB
- `lab003_stories`: ~20 MB
- `lab003_frontend`: ~60 MB
- `nginx:alpine`: ~40 MB
- `postgres:16-alpine`: ~240 MB
- `ollama/ollama`: ~5 GB (с моделью)

**Общий размер**: ~5.4 GB
