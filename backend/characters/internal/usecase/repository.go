package usecase

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

type CharacterRepository interface {
	Create(ctx context.Context, character *domain.Character) error
	Update(ctx context.Context, character *domain.Character) error
	Delete(ctx context.Context, id int64) error
	GetByID(ctx context.Context, id int64) (*domain.Character, error)
	List(ctx context.Context) ([]*domain.Character, error)
}
