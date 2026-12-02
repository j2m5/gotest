package handlers

import (
	"net/http"
	"strconv"

	"gotest/internal/httpapi"
	"gotest/internal/outpost"
)

type OutpostHandler struct{ repository outpost.Repository }

func NewOutpostHandler(repository outpost.Repository) *OutpostHandler {
	return &OutpostHandler{repository: repository}
}

func (h *OutpostHandler) List(w http.ResponseWriter, r *http.Request) {
	characterID, characterErr := strconv.ParseInt(r.URL.Query().Get("character_id"), 10, 32)
	planetID, planetErr := strconv.ParseInt(r.URL.Query().Get("planet_id"), 10, 32)
	if characterErr != nil || planetErr != nil || characterID <= 0 || planetID <= 0 {
		respondError(w, r, outpost.ErrInvalidInput)
		return
	}
	result, err := h.repository.List(r.Context(), characterActor(r.Context()), int(characterID), int(planetID))
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}

func (h *OutpostHandler) Strike(w http.ResponseWriter, r *http.Request) {
	in, ok := httpapi.DecodeJSON[outpost.StrikeInput](w, r)
	if !ok {
		return
	}
	result, err := h.repository.Strike(r.Context(), characterActor(r.Context()), *in)
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, result)
}
