package repository

import (
	"context"

	"github.com/mablinov/stories/internal/domain"
)

func (r *StoryRepository) Create(ctx context.Context, story *domain.Story, characterIDs []int64) error {
	tx, err := r.db.BeginTxx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()

	query := `
		INSERT INTO stories (title, content, theme)
		VALUES ($1, $2, $3)
		RETURNING id, created_at, updated_at
	`
	err = tx.QueryRowxContext(ctx, query,
		story.Title,
		story.Content,
		story.Theme,
	).Scan(&story.ID, &story.CreatedAt, &story.UpdatedAt)
	if err != nil {
		return err
	}

	// Insert character associations with their data
	for _, char := range story.Characters {
		_, err = tx.ExecContext(ctx, `
			INSERT INTO story_characters (story_id, character_id, character_name, character_gender, character_age, character_description)
			VALUES ($1, $2, $3, $4, $5, $6)
		`, story.ID, char.ID, char.Name, char.Gender, char.Age, char.Description)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}
