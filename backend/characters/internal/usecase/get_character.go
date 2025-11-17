package usecase

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

type GetCharacterCommand struct {
	ID int64
}

type GetCharacterResponse struct {
	Character *domain.Character
}

type GetCharacterUsecase struct {
	repo CharacterRepository
}

func NewGetCharacterUsecase(repo CharacterRepository) *GetCharacterUsecase {
	return &GetCharacterUsecase{repo: repo}
}

func (u *GetCharacterUsecase) Execute(ctx context.Context, cmd GetCharacterCommand) (*GetCharacterResponse, error) {
	character, err := u.repo.GetByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}

	return &GetCharacterResponse{Character: character}, nil
}
