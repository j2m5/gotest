package handlers

import (
	"context"
	"net/http"
	"strconv"

	"gotest/internal/character"
	"gotest/internal/httpapi"
	"gotest/internal/inventory"
)

type InventoryService interface {
	List(context.Context, character.Actor, int, int64) (*inventory.List, error)
}
type InventoryHandler struct{ service InventoryService }

func NewInventoryHandler(service InventoryService) *InventoryHandler {
	return &InventoryHandler{service: service}
}
func (h *InventoryHandler) List(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()["character_id"]
	if len(values) != 1 {
		respondError(w, r, inventory.ErrInvalidInput)
		return
	}
	id, err := strconv.ParseInt(values[0], 10, 32)
	if err != nil || id <= 0 {
		respondError(w, r, inventory.ErrInvalidInput)
		return
	}
	var before int64
	if values, exists := r.URL.Query()["before"]; exists {
		if len(values) != 1 {
			respondError(w, r, inventory.ErrInvalidInput)
			return
		}
		before, err = strconv.ParseInt(values[0], 10, 64)
		if err != nil || before <= 0 || strconv.FormatInt(before, 10) != values[0] {
			respondError(w, r, inventory.ErrInvalidInput)
			return
		}
	}
	result, err := h.service.List(r.Context(), characterActor(r.Context()), int(id), before)
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, 200, result)
}
