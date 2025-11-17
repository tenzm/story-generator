package usecase

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/mablinov/stories/internal/domain"
)

type GenerateStoryCommand struct {
	CharacterIDs []int64
	Theme        string
}

type GenerateStoryResponse struct {
	Story *domain.Story
}

type GenerateStoryUsecase struct {
	repo          StoryRepository
	ollamaClient  OllamaClient
	charactersURL string
	httpClient    *http.Client
}

func NewGenerateStoryUsecase(repo StoryRepository, ollamaClient OllamaClient, charactersURL string) *GenerateStoryUsecase {
	return &GenerateStoryUsecase{
		repo:          repo,
		ollamaClient:  ollamaClient,
		charactersURL: charactersURL,
		httpClient:    &http.Client{},
	}
}

func (u *GenerateStoryUsecase) Execute(ctx context.Context, cmd GenerateStoryCommand) (*GenerateStoryResponse, error) {
	// Fetch characters from characters service
	characters, err := u.fetchCharacters(ctx, cmd.CharacterIDs)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch characters: %w", err)
	}

	// Build prompt for Ollama
	prompt := u.buildPrompt(characters, cmd.Theme)

	// Generate story using Ollama
	content, err := u.ollamaClient.Generate(ctx, prompt)
	if err != nil {
		return nil, fmt.Errorf("failed to generate story: %w", err)
	}

	// Create story
	story := &domain.Story{
		Title:      fmt.Sprintf("История на тему: %s", cmd.Theme),
		Content:    content,
		Theme:      cmd.Theme,
		Characters: characters,
	}

	if err := u.repo.Create(ctx, story, cmd.CharacterIDs); err != nil {
		return nil, fmt.Errorf("failed to save story: %w", err)
	}

	return &GenerateStoryResponse{Story: story}, nil
}

func (u *GenerateStoryUsecase) buildPrompt(characters []domain.Character, theme string) string {
	var sb strings.Builder
	sb.WriteString("Напиши короткий рассказ на тему: ")
	sb.WriteString(theme)
	sb.WriteString("\n\nПерсонажи:\n")
	
	for _, char := range characters {
		sb.WriteString(fmt.Sprintf("- %s, %s, %d лет: %s\n", 
			char.Name, char.Gender, char.Age, char.Description))
	}
	
	sb.WriteString("\nРассказ должен быть интересным и содержать всех перечисленных персонажей.")
	
	return sb.String()
}

func (u *GenerateStoryUsecase) fetchCharacters(ctx context.Context, ids []int64) ([]domain.Character, error) {
	characters := make([]domain.Character, 0, len(ids))
	
	for _, id := range ids {
		req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/characters/%d", u.charactersURL, id), nil)
		if err != nil {
			return nil, fmt.Errorf("failed to create request for character %d: %w", id, err)
		}
		
		resp, err := u.httpClient.Do(req)
		if err != nil {
			return nil, fmt.Errorf("failed to fetch character %d: %w", id, err)
		}
		defer resp.Body.Close()
		
		if resp.StatusCode != http.StatusOK {
			body, _ := io.ReadAll(resp.Body)
			return nil, fmt.Errorf("failed to fetch character %d: status %d, body: %s", id, resp.StatusCode, string(body))
		}
		
		var character domain.Character
		if err := json.NewDecoder(resp.Body).Decode(&character); err != nil {
			return nil, fmt.Errorf("failed to decode character %d: %w", id, err)
		}
		
		characters = append(characters, character)
	}
	
	return characters, nil
}
