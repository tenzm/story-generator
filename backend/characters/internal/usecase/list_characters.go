package usecase

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

type ListCharactersCommand struct{}

type ListCharactersResponse struct {
	Characters []*domain.Character
}

type ListCharactersUsecase struct {
	repo CharacterRepository
}

func NewListCharactersUsecase(repo CharacterRepository) *ListCharactersUsecase {
	return &ListCharactersUsecase{repo: repo}
}

func (u *ListCharactersUsecase) Execute(ctx context.Context, cmd ListCharactersCommand) (*ListCharactersResponse, error) {
	characters, err := u.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &ListCharactersResponse{Characters: characters}, nil
}
