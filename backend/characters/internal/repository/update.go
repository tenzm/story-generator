package repository

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

func (r *CharacterRepository) Update(ctx context.Context, character *domain.Character) error {
	query := `
		UPDATE characters
		SET name = $1, gender = $2, age = $3, description = $4, updated_at = NOW()
		WHERE id = $5
		RETURNING updated_at
	`
	return r.db.QueryRowxContext(ctx, query,
		character.Name,
		character.Gender,
		character.Age,
		character.Description,
		character.ID,
	).Scan(&character.UpdatedAt)
}
