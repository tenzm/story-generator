package http

import (
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
	"github.com/mablinov/characters/internal/usecase"
)

func (h *Handler) DeleteCharacter(w http.ResponseWriter, r *http.Request) {
	vars := mux.Vars(r)
	id, err := strconv.ParseInt(vars["id"], 10, 64)
	if err != nil {
		http.Error(w, "invalid id", http.StatusBadRequest)
		return
	}

	cmd := usecase.DeleteCharacterCommand{ID: id}
	_, err = h.deleteUsecase.Execute(r.Context(), cmd)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
