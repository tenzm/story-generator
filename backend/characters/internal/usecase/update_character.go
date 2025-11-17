package usecase

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

type UpdateCharacterCommand struct {
	ID          int64
	Name        string
	Gender      string
	Age         int
	Description string
}

type UpdateCharacterResponse struct {
	Character *domain.Character
}

type UpdateCharacterUsecase struct {
	repo CharacterRepository
}

func NewUpdateCharacterUsecase(repo CharacterRepository) *UpdateCharacterUsecase {
	return &UpdateCharacterUsecase{repo: repo}
}

func (u *UpdateCharacterUsecase) Execute(ctx context.Context, cmd UpdateCharacterCommand) (*UpdateCharacterResponse, error) {
	character := &domain.Character{
		ID:          cmd.ID,
		Name:        cmd.Name,
		Gender:      cmd.Gender,
		Age:         cmd.Age,
		Description: cmd.Description,
	}

	if err := u.repo.Update(ctx, character); err != nil {
		return nil, err
	}

	return &UpdateCharacterResponse{Character: character}, nil
}
