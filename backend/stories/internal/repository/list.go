package repository

import (
	"context"

	"github.com/mablinov/stories/internal/domain"
)

func (r *StoryRepository) List(ctx context.Context) ([]*domain.Story, error) {
	var stories []*domain.Story
	query := `SELECT id, title, content, theme, created_at, updated_at FROM stories ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &stories, query)
	if err != nil {
		return nil, err
	}

	// Get characters for each story
	for _, story := range stories {
		characters, err := r.getStoryCharacters(ctx, story.ID)
		if err != nil {
			return nil, err
		}
		story.Characters = characters
	}

	return stories, nil
}
