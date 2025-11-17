package usecase

import (
	"context"

	"github.com/mablinov/stories/internal/domain"
)

type ListStoriesCommand struct{}

type ListStoriesResponse struct {
	Stories []*domain.Story
}

type ListStoriesUsecase struct {
	repo StoryRepository
}

func NewListStoriesUsecase(repo StoryRepository) *ListStoriesUsecase {
	return &ListStoriesUsecase{repo: repo}
}

func (u *ListStoriesUsecase) Execute(ctx context.Context, cmd ListStoriesCommand) (*ListStoriesResponse, error) {
	stories, err := u.repo.List(ctx)
	if err != nil {
		return nil, err
	}

	return &ListStoriesResponse{Stories: stories}, nil
}
