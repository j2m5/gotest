package handlers

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"gotest/internal/character"
	"gotest/internal/equipment"
	"gotest/internal/httpapi"
)

type EquipmentService interface {
	View(context.Context, character.Actor, int) (*equipment.View, error)
	Change(context.Context, character.Actor, equipment.Change) (*equipment.View, error)
}
type EquipmentHandler struct{ service EquipmentService }

func NewEquipmentHandler(service EquipmentService) *EquipmentHandler {
	return &EquipmentHandler{service: service}
}

func (h *EquipmentHandler) View(w http.ResponseWriter, r *http.Request) {
	ids := r.URL.Query()["character_id"]
	if len(ids) != 1 {
		respondError(w, r, equipment.ErrInvalidInput)
		return
	}
	id, err := strconv.ParseInt(ids[0], 10, 32)
	if err != nil || id <= 0 {
		respondError(w, r, equipment.ErrInvalidInput)
		return
	}
	result, err := h.service.View(r.Context(), characterActor(r.Context()), int(id))
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, 200, result)
}

func (h *EquipmentHandler) Change(w http.ResponseWriter, r *http.Request) {
	body, ok := httpapi.DecodeJSON[struct {
		CharacterID      int             `json:"character_id"`
		Slot             string          `json:"slot"`
		ItemID           json.RawMessage `json:"item_id"`
		ExpectedRevision string          `json:"expected_revision"`
	}](w, r)
	if !ok {
		return
	}
	revision, err := strconv.ParseInt(body.ExpectedRevision, 10, 64)
	if err != nil || revision < 0 || strconv.FormatInt(revision, 10) != body.ExpectedRevision || len(body.ItemID) == 0 {
		respondError(w, r, equipment.ErrInvalidInput)
		return
	}
	in := equipment.Change{CharacterID: body.CharacterID, Slot: body.Slot, ExpectedRevision: revision}
	if strings.TrimSpace(string(body.ItemID)) != "null" {
		var text string
		if json.Unmarshal(body.ItemID, &text) != nil {
			respondError(w, r, equipment.ErrInvalidInput)
			return
		}
		id, err := strconv.ParseInt(text, 10, 64)
		if err != nil || id <= 0 || strconv.FormatInt(id, 10) != text {
			respondError(w, r, equipment.ErrInvalidInput)
			return
		}
		in.ItemID = &id
	}
	result, err := h.service.Change(r.Context(), characterActor(r.Context()), in)
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, 200, result)
}
