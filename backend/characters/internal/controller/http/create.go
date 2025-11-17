package http

import (
	"encoding/json"
	"net/http"

	"github.com/mablinov/characters/internal/usecase"
)

type CreateCharacterRequest struct {
	Name        string `json:"name"`
	Gender      string `json:"gender"`
	Age         int    `json:"age"`
	Description string `json:"description"`
}

func (h *Handler) CreateCharacter(w http.ResponseWriter, r *http.Request) {
	var req CreateCharacterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cmd := usecase.CreateCharacterCommand{
		Name:        req.Name,
		Gender:      req.Gender,
		Age:         req.Age,
		Description: req.Description,
	}

	resp, err := h.createUsecase.Execute(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Character)
}
