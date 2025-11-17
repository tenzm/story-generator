package http

import (
	"encoding/json"
	"net/http"

	"github.com/mablinov/stories/internal/domain"
	"github.com/mablinov/stories/internal/usecase"
)

func (h *Handler) ListStories(w http.ResponseWriter, r *http.Request) {
	cmd := usecase.ListStoriesCommand{}
	resp, err := h.listUsecase.Execute(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	
	// Ensure we always return an array, never null
	stories := resp.Stories
	if stories == nil {
		stories = []*domain.Story{}
	}
	
	json.NewEncoder(w).Encode(stories)
}
