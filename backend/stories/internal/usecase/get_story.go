package usecase

import (
	"context"

	"github.com/mablinov/stories/internal/domain"
)

type GetStoryCommand struct {
	ID int64
}

type GetStoryResponse struct {
	Story *domain.Story
}

type GetStoryUsecase struct {
	repo StoryRepository
}

func NewGetStoryUsecase(repo StoryRepository) *GetStoryUsecase {
	return &GetStoryUsecase{repo: repo}
}

func (u *GetStoryUsecase) Execute(ctx context.Context, cmd GetStoryCommand) (*GetStoryResponse, error) {
	story, err := u.repo.GetByID(ctx, cmd.ID)
	if err != nil {
		return nil, err
	}

	return &GetStoryResponse{Story: story}, nil
}
