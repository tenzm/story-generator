package http

import (
	"encoding/json"
	"net/http"

	"github.com/mablinov/stories/internal/usecase"
)

type GenerateStoryRequest struct {
	CharacterIDs []int64 `json:"character_ids"`
	Theme        string  `json:"theme"`
}

func (h *Handler) GenerateStory(w http.ResponseWriter, r *http.Request) {
	var req GenerateStoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	cmd := usecase.GenerateStoryCommand{
		CharacterIDs: req.CharacterIDs,
		Theme:        req.Theme,
	}

	resp, err := h.generateUsecase.Execute(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(resp.Story)
}
