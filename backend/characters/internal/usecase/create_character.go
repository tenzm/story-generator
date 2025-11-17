package usecase

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

type CreateCharacterCommand struct {
	Name        string
	Gender      string
	Age         int
	Description string
}

type CreateCharacterResponse struct {
	Character *domain.Character
}

type CreateCharacterUsecase struct {
	repo CharacterRepository
}

func NewCreateCharacterUsecase(repo CharacterRepository) *CreateCharacterUsecase {
	return &CreateCharacterUsecase{repo: repo}
}

func (u *CreateCharacterUsecase) Execute(ctx context.Context, cmd CreateCharacterCommand) (*CreateCharacterResponse, error) {
	character := &domain.Character{
		Name:        cmd.Name,
		Gender:      cmd.Gender,
		Age:         cmd.Age,
		Description: cmd.Description,
	}

	if err := u.repo.Create(ctx, character); err != nil {
		return nil, err
	}

	return &CreateCharacterResponse{Character: character}, nil
}
