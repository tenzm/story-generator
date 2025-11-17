# 🎭 Генератор мини-историй / фанфиков

Полнофункциональное приложение для создания персонажей и генерации историй с помощью AI (Ollama).

## ⚡ Быстрый старт

```bash
# 1. Клонируйте репозиторий
git clone <repository-url>
cd lab-003

# 2. Запустите все сервисы в Docker
./start.sh
# или
make docker-up

# 3. Загрузите модель Ollama
make ollama-pull

# 4. Откройте приложение
open http://localhost
```

Готово! 🎉

## 🏗️ Архитектура

- **Frontend**: React приложение
- **Backend**: 2 микросервиса на Go (Characters, Stories)
- **Database**: PostgreSQL
- **AI**: Ollama (llama2)
- **Proxy**: Nginx reverse proxy

Все сервисы доступны через **один порт (80)** с разными префиксами.

## 📚 Документация

- [START.md](./START.md) - Подробная инструкция по запуску
- [DOCKER.md](./DOCKER.md) - Docker конфигурация и отладка
- [PROJECT_STRUCTURE.md](./PROJECT_STRUCTURE.md) - Структура проекта
- [REFACTORING.md](./REFACTORING.md) - История рефакторинга

## 🚀 Основные команды

### Docker (Production)

```bash
make docker-up        # Запустить все сервисы
make docker-down      # Остановить все сервисы
make docker-logs      # Посмотреть логи
make docker-build     # Пересобрать и запустить
make ollama-pull      # Загрузить модель llama2
```

### Локальная разработка

```bash
make infra-up         # Запустить PostgreSQL и Ollama
make characters-run   # Запустить сервис персонажей
make stories-run      # Запустить сервис историй
make frontend-run     # Запустить frontend
```

## 🌐 Endpoints

После запуска доступны:

- **Frontend**: http://localhost/
- **Characters API**: http://localhost/api/characters/
- **Stories API**: http://localhost/api/stories/
- **Health Check**: http://localhost/health

## 🛠️ Технологии

### Backend
- Go 1.21
- Clean Architecture
- PostgreSQL + sqlx
- Goose (migrations)
- Gorilla Mux

### Frontend
- React 18
- React Router
- Axios

### Infrastructure
- Docker & Docker Compose
- Nginx (reverse proxy)
- Ollama (AI)

## 📋 Требования

- Docker 20.10+
- Docker Compose 2.0+
- (Опционально) Go 1.21+ для локальной разработки
- (Опционально) Node.js 18+ для локальной разработки

## 🎯 Функции

### Персонажи
- ✅ Создание персонажа (имя, пол, возраст, описание)
- ✅ Редактирование персонажа
- ✅ Удаление персонажа
- ✅ Просмотр списка персонажей

### Истории
- ✅ Генерация истории с помощью AI
- ✅ Выбор персонажей для истории
- ✅ Указание темы истории
- ✅ Просмотр сгенерированных историй
- ✅ Удаление историй

## 🔧 Конфигурация

Все настройки находятся в `docker-compose.yml` и `nginx.conf`.

Для изменения портов или других параметров смотрите:
- Backend: `backend/*/internal/config/`
- Frontend: `frontend/.env.example`

## 📊 Мониторинг

```bash
# Статус сервисов
docker-compose ps

# Логи в реальном времени
docker-compose logs -f

# Использование ресурсов
docker stats
```

## 🐛 Troubleshooting

См. раздел Troubleshooting в [START.md](./START.md#troubleshooting)

Основные проблемы:
- Ollama не загружает модель → `make ollama-pull`
- Frontend не загружается → проверьте логи nginx
- Backend ошибки → проверьте подключение к PostgreSQL

## 📝 Лицензия

MIT

## 👥 Авторы

- Разработано для TOP IT Labs

---

**Нужна помощь?** Откройте issue или смотрите документацию в папке проекта.
