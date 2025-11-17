package repository

import (
	"context"

	"github.com/mablinov/characters/internal/domain"
)

func (r *CharacterRepository) List(ctx context.Context) ([]*domain.Character, error) {
	var characters []*domain.Character
	query := `SELECT id, name, gender, age, description, created_at, updated_at FROM characters ORDER BY created_at DESC`
	err := r.db.SelectContext(ctx, &characters, query)
	if err != nil {
		return nil, err
	}
	return characters, nil
}
