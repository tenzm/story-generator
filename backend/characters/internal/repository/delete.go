package repository

import (
	"context"
	"database/sql"
)

func (r *CharacterRepository) Delete(ctx context.Context, id int64) error {
	query := `DELETE FROM characters WHERE id = $1`
	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return err
	}
	
	rows, err := result.RowsAffected()
	if err != nil {
		return err
	}
	
	if rows == 0 {
		return sql.ErrNoRows
	}
	
	return nil
}
