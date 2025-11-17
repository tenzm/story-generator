# Структура проекта

```
lab-003/
├── docker-compose.yml                    # PostgreSQL + Ollama
├── Makefile                              # Утилиты для запуска
├── readme.md                             # Техническое задание
├── README.md                             # Документация проекта
│
├── backend/
│   ├── characters/                       # Сервис персонажей (порт 8080)
│   │   ├── cmd/
│   │   │   └── main.go                  # Точка входа
│   │   ├── internal/
│   │   │   ├── app/
│   │   │   │   ├── app.go               # Run(ctx, cfg) + инициализация
│   │   │   │   └── migrations/          # SQL миграции (embedded)
│   │   │   │       └── 001_create_characters_table.sql
│   │   │   ├── config/
│   │   │   │   └── config.go            # Конфигурация (env/v11)
│   │   │   ├── controller/
│   │   │   │   └── http/
│   │   │   │       ├── handler.go       # HTTP handler (routes)
│   │   │   │       ├── create.go        # Handler: создать
│   │   │   │       ├── update.go        # Handler: обновить
│   │   │   │       ├── delete.go        # Handler: удалить
│   │   │   │       ├── get.go           # Handler: получить
│   │   │   │       └── list.go          # Handler: список
│   │   │   ├── domain/
│   │   │   │   └── character.go         # Доменная модель
│   │   │   ├── repository/
│   │   │   │   ├── repository.go        # Репозиторий (sqlx)
│   │   │   │   ├── create.go            # Repository: создать
│   │   │   │   ├── update.go            # Repository: обновить
│   │   │   │   ├── delete.go            # Repository: удалить
│   │   │   │   ├── get.go               # Repository: получить
│   │   │   │   └── list.go              # Repository: список
│   │   │   └── usecase/
│   │   │       ├── repository.go        # Интерфейсы
│   │   │       ├── create_character.go  # Usecase: создать
│   │   │       ├── update_character.go  # Usecase: обновить
│   │   │       ├── delete_character.go  # Usecase: удалить
│   │   │       ├── get_character.go     # Usecase: получить
│   │   │       └── list_characters.go   # Usecase: список
│   │   ├── go.mod
│   │   ├── .env.example
│   │   └── .gitignore
│   │
│   └── stories/                          # Сервис историй (порт 8081)
│       ├── cmd/
│       │   └── main.go                  # Точка входа
│       ├── internal/
│       │   ├── app/
│       │   │   ├── app.go               # Run(ctx, cfg) + инициализация
│       │   │   └── migrations/          # SQL миграции (embedded)
│       │   │       └── 001_create_stories_tables.sql
│       │   ├── config/
│       │   │   └── config.go            # Конфигурация (env/v11)
│       │   ├── controller/
│       │   │   └── http/
│       │   │       ├── handler.go       # HTTP handler (routes)
│       │   │       ├── generate.go      # Handler: сгенерировать
│       │   │       ├── delete.go        # Handler: удалить
│       │   │       ├── get.go           # Handler: получить
│       │   │       └── list.go          # Handler: список
│       │   ├── domain/
│       │   │   └── story.go             # Доменная модель
│       │   ├── ollama/
│       │   │   └── client.go            # Клиент для Ollama
│       │   ├── repository/
│       │   │   ├── repository.go        # Репозиторий (sqlx)
│       │   │   ├── create.go            # Repository: создать
│       │   │   ├── delete.go            # Repository: удалить
│       │   │   ├── get.go               # Repository: получить
│       │   │   └── list.go              # Repository: список
│       │   └── usecase/
│       │       ├── repository.go        # Интерфейсы
│       │       ├── generate_story.go    # Usecase: сгенерировать
│       │       ├── delete_story.go      # Usecase: удалить
│       │       ├── get_story.go         # Usecase: получить
│       │       └── list_stories.go      # Usecase: список
│       ├── go.mod
│       ├── .env.example
│       └── .gitignore
│
└── frontend/                             # React приложение (порт 3000)
    ├── public/
    │   └── index.html
    ├── src/
    │   ├── pages/
    │   │   ├── Characters.js            # Страница персонажей
    │   │   └── Stories.js               # Страница историй
    │   ├── services/
    │   │   ├── characterService.js      # API клиент персонажей
    │   │   └── storyService.js          # API клиент историй
    │   ├── App.js                       # Главный компонент + роутинг
    │   ├── App.css                      # Стили
    │   ├── index.js                     # Точка входа
    │   └── index.css                    # Глобальные стили
    ├── package.json
    ├── .env.example
    ├── .gitignore
    └── README.md
```

## Реализованные функции

### ✅ Сервис персонажей (characters)
- CRUD операции для персонажей
- Валидация данных
- PostgreSQL хранилище
- Миграции базы данных
- CORS для frontend

### ✅ Сервис историй (stories)
- Генерация историй через Ollama
- Получение информации о персонажах из characters service
- Хранение историй с привязкой к персонажам
- CRUD операции для историй
- PostgreSQL хранилище

### ✅ Frontend (React)
- Управление персонажами (создание, редактирование, удаление, просмотр)
- Генерация историй с выбором персонажей и темы
- Просмотр и удаление историй
- Современный UI с модальными окнами
- Responsive дизайн

## Технологический стек

### Backend
- **Go 1.21**
- **gorilla/mux** - HTTP роутер
- **sqlx** + **lib/pq** - PostgreSQL драйвер
- **goose/v3** - миграции
- **caarlos0/env/v11** - конфигурация

### Frontend
- **React 18**
- **react-router-dom** - роутинг
- **axios** - HTTP клиент

### Инфраструктура
- **PostgreSQL 16** - база данных
- **Ollama (llama2)** - генерация текста
- **Docker Compose** - оркестрация

## Архитектурные решения

1. **Чистая архитектура** - разделение на слои (domain, usecase, repository, controller)
2. **Command/Response pattern** - структурированные команды для usecases
3. **Embedded миграции** - миграции упакованы в бинарник
4. **Graceful shutdown** - корректное завершение работы сервисов
5. **CORS middleware** - поддержка кросс-доменных запросов
6. **Микросервисная архитектура** - независимые сервисы
