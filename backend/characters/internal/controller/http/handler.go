package http

import (
	"github.com/gorilla/mux"
	"github.com/mablinov/characters/internal/usecase"
)

type Handler struct {
	createUsecase *usecase.CreateCharacterUsecase
	updateUsecase *usecase.UpdateCharacterUsecase
	deleteUsecase *usecase.DeleteCharacterUsecase
	getUsecase    *usecase.GetCharacterUsecase
	listUsecase   *usecase.ListCharactersUsecase
}

func NewHandler(
	createUsecase *usecase.CreateCharacterUsecase,
	updateUsecase *usecase.UpdateCharacterUsecase,
	deleteUsecase *usecase.DeleteCharacterUsecase,
	getUsecase *usecase.GetCharacterUsecase,
	listUsecase *usecase.ListCharactersUsecase,
) *Handler {
	return &Handler{
		createUsecase: createUsecase,
		updateUsecase: updateUsecase,
		deleteUsecase: deleteUsecase,
		getUsecase:    getUsecase,
		listUsecase:   listUsecase,
	}
}

func (h *Handler) RegisterRoutes(router *mux.Router) {
	router.HandleFunc("/characters", h.CreateCharacter).Methods("POST")
	router.HandleFunc("/characters/{id}", h.UpdateCharacter).Methods("PUT")
	router.HandleFunc("/characters/{id}", h.DeleteCharacter).Methods("DELETE")
	router.HandleFunc("/characters/{id}", h.GetCharacter).Methods("GET")
	router.HandleFunc("/characters", h.ListCharacters).Methods("GET")
}
