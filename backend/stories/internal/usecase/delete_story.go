package usecase

import "context"

type DeleteStoryCommand struct {
	ID int64
}

type DeleteStoryResponse struct {
	Success bool
}

type DeleteStoryUsecase struct {
	repo StoryRepository
}

func NewDeleteStoryUsecase(repo StoryRepository) *DeleteStoryUsecase {
	return &DeleteStoryUsecase{repo: repo}
}

func (u *DeleteStoryUsecase) Execute(ctx context.Context, cmd DeleteStoryCommand) (*DeleteStoryResponse, error) {
	if err := u.repo.Delete(ctx, cmd.ID); err != nil {
		return nil, err
	}

	return &DeleteStoryResponse{Success: true}, nil
}
