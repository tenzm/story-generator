package http

import (
	"github.com/gorilla/mux"
	"github.com/mablinov/stories/internal/usecase"
)

type Handler struct {
	generateUsecase *usecase.GenerateStoryUsecase
	deleteUsecase   *usecase.DeleteStoryUsecase
	getUsecase      *usecase.GetStoryUsecase
	listUsecase     *usecase.ListStoriesUsecase
}

func NewHandler(
	generateUsecase *usecase.GenerateStoryUsecase,
	deleteUsecase *usecase.DeleteStoryUsecase,
	getUsecase *usecase.GetStoryUsecase,
	listUsecase *usecase.ListStoriesUsecase,
) *Handler {
	return &Handler{
		generateUsecase: generateUsecase,
		deleteUsecase:   deleteUsecase,
		getUsecase:      getUsecase,
		listUsecase:     listUsecase,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/stories/generate", h.GenerateStory).Methods("POST")
	router.HandleFunc("/stories/{id}", h.DeleteStory).Methods("DELETE")
	router.HandleFunc("/stories/{id}", h.GetStory).Methods("GET")
	router.HandleFunc("/stories", h.ListStories).Methods("GET")
}
