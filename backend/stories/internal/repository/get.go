package repository

import (
	"context"

	"github.com/mablinov/stories/internal/domain"
)

func (r *StoryRepository) GetByID(ctx context.Context, id int64) (*domain.Story, error) {
	var story domain.Story
	query := `SELECT id, title, content, theme, created_at, updated_at FROM stories WHERE id = $1`
	err := r.db.GetContext(ctx, &story, query, id)
	if err != nil {
		return nil, err
	}

	// Get associated characters
	characters, err := r.getStoryCharacters(ctx, id)
	if err != nil {
		return nil, err
	}
	story.Characters = characters

	return &story, nil
}

func (r *StoryRepository) getStoryCharacters(ctx context.Context, storyID int64) ([]domain.Character, error) {
	var characters []domain.Character
	query := `
		SELECT sc.character_id as id, sc.character_name as name, 
		       sc.character_gender as gender, sc.character_age as age, 
		       sc.character_description as description
		FROM story_characters sc
		WHERE sc.story_id = $1
	`
	err := r.db.SelectContext(ctx, &characters, query, storyID)
	if err != nil {
		return nil, err
	}
	return characters, nil
}
