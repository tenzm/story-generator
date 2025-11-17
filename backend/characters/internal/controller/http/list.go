package http

import (
	"encoding/json"
	"net/http"

	"github.com/mablinov/characters/internal/domain"
	"github.com/mablinov/characters/internal/usecase"
)

func (h *Handler) ListCharacters(w http.ResponseWriter, r *http.Request) {
	cmd := usecase.ListCharactersCommand{}
	resp, err := h.listUsecase.Execute(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	
	// Ensure we always return an array, never null
	characters := resp.Characters
	if characters == nil {
		characters = []*domain.Character{}
	}
	
	json.NewEncoder(w).Encode(characters)
}
