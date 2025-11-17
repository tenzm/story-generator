package repository

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

func (r *CharacterRepository) GetByID(ctx context.Context, id int64) (*domain.Character, error) {
	var character domain.Character
	query := `SELECT id, name, gender, age, description, created_at, updated_at FROM characters WHERE id = $1`
	err := r.db.GetContext(ctx, &character, query, id)
	if err != nil {
		return nil, err
	}
	return &character, nil
}
