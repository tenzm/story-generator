-- +goose Up
CREATE TABLE IF NOT EXISTS stories (
    id BIGSERIAL PRIMARY KEY,
    title VARCHAR(500) NOT NULL,
    content TEXT NOT NULL,
    theme VARCHAR(255) NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS story_characters (
    id BIGSERIAL PRIMARY KEY,
    story_id BIGINT NOT NULL REFERENCES stories(id) ON DELETE CASCADE,
    character_id BIGINT NOT NULL,
    character_name VARCHAR(255) NOT NULL,
    character_gender VARCHAR(50) NOT NULL,
    character_age INTEGER NOT NULL,
    character_description TEXT NOT NULL,
    created_at TIMESTAMP NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_story_characters_story_id ON story_characters(story_id);

-- +goose Down
DROP TABLE IF EXISTS story_characters;
DROP TABLE IF EXISTS stories;
