package usecase

import "context"

type DeleteCharacterCommand struct {
	ID int64
}

type DeleteCharacterResponse struct {
	Success bool
}

type DeleteCharacterUsecase struct {
	repo CharacterRepository
}

func NewDeleteCharacterUsecase(repo CharacterRepository) *DeleteCharacterUsecase {
	return &DeleteCharacterUsecase{repo: repo}
}

func (u *DeleteCharacterUsecase) Execute(ctx context.Context, cmd DeleteCharacterCommand) (*DeleteCharacterResponse, error) {
	if err := u.repo.Delete(ctx, cmd.ID); err != nil {
		return nil, err
	}

	return &DeleteCharacterResponse{Success: true}, nil
}
