package repository

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

func (r *CharacterRepository) Create(ctx context.Context, character *domain.Character) error {
	query := `
		INSERT INTO characters (name, gender, age, description)
		VALUES ($1, $2, $3, $4)
		RETURNING id, created_at, updated_at
	`
	return r.db.QueryRowxContext(ctx, query,
		character.Name,
		character.Gender,
		character.Age,
		character.Description,
	).Scan(&character.ID, &character.CreatedAt, &character.UpdatedAt)
}
