package repository

import (
	"github.com/jmoiron/sqlx"
)

type StoryRepository struct {
	db *sqlx.DB
}

func NewStoryRepository(db *sqlx.DB) *StoryRepository {
	return &StoryRepository{db: db}
}
