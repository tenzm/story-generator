# Рефакторинг: Разделение методов по файлам

## Изменения

### Backend Characters Service

**Repository** (`internal/repository/`):
- `repository.go` - основная структура и конструктор
- `create.go` - метод Create
- `update.go` - метод Update
- `delete.go` - метод Delete
- `get.go` - метод GetByID
- `list.go` - метод List

**Controller** (`internal/controller/http/`):
- `handler.go` - основная структура и RegisterRoutes
- `create.go` - handler CreateCharacter
- `update.go` - handler UpdateCharacter
- `delete.go` - handler DeleteCharacter
- `get.go` - handler GetCharacter
- `list.go` - handler ListCharacters

**Usecase** (`internal/usecase/`) - уже был разделен:
- `repository.go` - интерфейсы
- `create_character.go` - CreateCharacterUsecase
- `update_character.go` - UpdateCharacterUsecase
- `delete_character.go` - DeleteCharacterUsecase
- `get_character.go` - GetCharacterUsecase
- `list_characters.go` - ListCharactersUsecase

### Backend Stories Service

**Repository** (`internal/repository/`):
- `repository.go` - основная структура и конструктор
- `create.go` - метод Create
- `delete.go` - метод Delete
- `get.go` - метод GetByID + getStoryCharacters
- `list.go` - метод List

**Controller** (`internal/controller/http/`):
- `handler.go` - основная структура и RegisterRoutes
- `generate.go` - handler GenerateStory
- `delete.go` - handler DeleteStory
- `get.go` - handler GetStory
- `list.go` - handler ListStories

**Usecase** (`internal/usecase/`) - уже был разделен:
- `repository.go` - интерфейсы
- `generate_story.go` - GenerateStoryUsecase
- `delete_story.go` - DeleteStoryUsecase
- `get_story.go` - GetStoryUsecase
- `list_stories.go` - ListStoriesUsecase

## Преимущества новой структуры

1. **Лучшая организация кода** - каждый метод в отдельном файле
2. **Удобство навигации** - легко найти нужный метод
3. **Упрощение code review** - изменения в одном методе не затрагивают другие
4. **Следование принципу SRP** - каждый файл отвечает за одну операцию
5. **Масштабируемость** - легко добавлять новые методы

## Структура остается прежней

Все файлы остались в тех же пакетах:
- `package repository`
- `package http`
- `package usecase`

Компиляция и импорты работают без изменений.
