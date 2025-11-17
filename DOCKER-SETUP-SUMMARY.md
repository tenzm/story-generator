# Docker + Nginx Setup - Summary

## ✅ Что было добавлено

### 1. Docker Compose (`docker-compose.yml`)
Добавлены все сервисы:
- ✅ **postgres** - база данных
- ✅ **ollama** - AI для генерации
- ✅ **characters** - бэкенд сервис персонажей
- ✅ **stories** - бэкенд сервис историй
- ✅ **frontend** - React приложение
- ✅ **nginx** - reverse proxy

Все сервисы объединены в одну сеть `lab003_network`.

### 2. Nginx Reverse Proxy (`nginx.conf`)
Настроена маршрутизация:
- ✅ `/` → Frontend (React на порту 3000)
- ✅ `/api/characters/*` → Characters service (порт 8080)
- ✅ `/api/stories/*` → Stories service (порт 8081)
- ✅ `/health` → Health check endpoint
- ✅ CORS headers для API
- ✅ Gzip compression

### 3. Dockerfiles

#### Backend Services (`backend/*/Dockerfile`)
- ✅ Multi-stage build
- ✅ Go 1.21 alpine builder
- ✅ Минимальный финальный образ (~20 MB)
- ✅ CGO disabled для статической сборки

#### Frontend (`frontend/Dockerfile`)
- ✅ Multi-stage build
- ✅ Node 18 alpine builder
- ✅ Production build с npm
- ✅ Serve статических файлов (~60 MB)

### 4. .dockerignore файлы
- ✅ `backend/characters/.dockerignore`
- ✅ `backend/stories/.dockerignore`
- ✅ `frontend/.dockerignore`
- Исключают ненужные файлы для ускорения сборки

### 5. Обновленные frontend сервисы
Изменены API endpoints:
- ✅ `characterService.js` - теперь использует `/api/characters`
- ✅ `storyService.js` - теперь использует `/api/stories`
- ✅ Поддержка как Docker (относительные пути), так и локальной разработки (env vars)

### 6. Обновленная документация

#### Новые файлы:
- ✅ `DOCKER.md` - полная документация по Docker setup
- ✅ `README-QUICK.md` - краткое руководство
- ✅ Обновлен `START.md` с Docker инструкциями
- ✅ Обновлен `Makefile` с Docker командами
- ✅ Обновлен `start.sh` для Docker запуска

### 7. Переменные окружения
Обновлены `.env.example`:
- ✅ Frontend - поддержка относительных путей
- ✅ Backend - DATABASE_URL с именем контейнера
- ✅ Stories - OLLAMA_URL с именем контейнера

## 🎯 Как это работает

### Архитектура
```
Internet (Port 80)
       ↓
    Nginx (reverse proxy)
       ↓
   ┌───┴────┬─────────┬──────────┐
   ↓        ↓         ↓          ↓
Frontend  Characters Stories  (static)
  :3000     :8080     :8081
              ↓         ↓
           PostgreSQL :5432
              ↓
           Ollama :11434
```

### Маршрутизация через Nginx
- `http://localhost/` → Frontend React app
- `http://localhost/api/characters/characters` → GET all characters
- `http://localhost/api/stories/stories/generate` → POST generate story

### Сеть
Все контейнеры в одной bridge сети `lab003_network`:
- Обращаются друг к другу по имени контейнера
- Внешний доступ только через Nginx (порт 80)
- PostgreSQL и Ollama изолированы

## 🚀 Команды для использования

### Запуск
```bash
# Способ 1: Скрипт
./start.sh

# Способ 2: Makefile
make docker-up

# Способ 3: Docker Compose напрямую
docker-compose up -d
```

### После запуска
```bash
# Загрузить модель Ollama
make ollama-pull

# Посмотреть логи
make docker-logs

# Проверить статус
docker-compose ps
```

### Доступ
- **Приложение**: http://localhost
- **Health check**: http://localhost/health

## 📊 Преимущества нового setup

1. **Один порт (80)** - все сервисы доступны через единую точку входа
2. **Изоляция** - сервисы не доступны напрямую извне
3. **Простота deployment** - один `docker-compose up`
4. **Production-ready** - готово к добавлению SSL/мониторинга
5. **Масштабируемость** - легко добавить новые сервисы
6. **CORS** - настроен на уровне Nginx
7. **Кэширование** - можно легко добавить для статики
8. **Gzip** - сжатие на уровне Nginx

## 🔄 Миграция с локальной разработки

### Было (локальная разработка):
```
Frontend :3000 → http://localhost:8080 (characters)
                → http://localhost:8081 (stories)
```

### Стало (Docker + Nginx):
```
Browser :80 → Nginx → Frontend :3000
                   → /api/characters → :8080
                   → /api/stories → :8081
```

### Для локальной разработки:
Просто используйте старый способ:
```bash
make infra-up       # Только PostgreSQL и Ollama
make characters-run # Локально на :8080
make stories-run    # Локально на :8081
make frontend-run   # Локально на :3000
```

## 🎓 Что можно улучшить

1. **SSL/TLS** - добавить Let's Encrypt
2. **Monitoring** - Prometheus + Grafana
3. **Logging** - ELK stack или Loki
4. **CI/CD** - GitHub Actions для автодеплоя
5. **Secrets** - Docker secrets вместо env vars
6. **Rate limiting** - защита от abuse
7. **Caching** - Redis для кэширования
8. **Load balancing** - несколько инстансов backend

## 📝 Важные файлы

- `docker-compose.yml` - оркестрация всех сервисов
- `nginx.conf` - конфигурация reverse proxy
- `backend/*/Dockerfile` - сборка Go сервисов
- `frontend/Dockerfile` - сборка React приложения
- `*/.dockerignore` - оптимизация сборки образов

## ✨ Итог

Теперь весь проект можно запустить одной командой и получить полностью работающее приложение на порту 80!

```bash
./start.sh
# Подождать 30 секунд
# Открыть http://localhost
# Готово! 🎉
```
