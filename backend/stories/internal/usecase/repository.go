package usecase

import (
	"context"

	"github.com/mablinov/stories/internal/domain"
)

type StoryRepository interface {
	Create(ctx context.Context, story *domain.Story, characterIDs []int64) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*domain.Story, error)
	List(ctx context.Context) ([]*domain.Story, error)
}

type OllamaClient interface {
	Generate(ctx context.Context, prompt string) (string, error)
}
