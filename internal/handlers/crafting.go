package handlers

import (
	"net/http"
	"strconv"

	"gotest/internal/crafting"
	"gotest/internal/httpapi"
)

type CraftingHandler struct{ repo crafting.Repository }

func NewCraftingHandler(r crafting.Repository) *CraftingHandler { return &CraftingHandler{r} }
func (h *CraftingHandler) View(w http.ResponseWriter, r *http.Request) {
	ids := r.URL.Query()["character_id"]
	if len(ids) != 1 {
		respondError(w, r, crafting.ErrInvalid)
		return
	}
	id, err := strconv.ParseInt(ids[0], 10, 32)
	if err != nil || id <= 0 {
		respondError(w, r, crafting.ErrInvalid)
		return
	}
	var before int64
	if cursor, present := r.URL.Query()["before"]; present {
		if len(cursor) != 1 {
			respondError(w, r, crafting.ErrInvalid)
			return
		}
		before, err = strconv.ParseInt(cursor[0], 10, 64)
		if err != nil || before <= 0 || strconv.FormatInt(before, 10) != cursor[0] {
			respondError(w, r, crafting.ErrInvalid)
			return
		}
	}
	res, err := h.repo.View(r.Context(), characterActor(r.Context()), int(id), before)
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, res)
}
func (h *CraftingHandler) Train(w http.ResponseWriter, r *http.Request) {
	in, ok := httpapi.DecodeJSON[crafting.TrainInput](w, r)
	if !ok {
		return
	}
	res, err := h.repo.Train(r.Context(), characterActor(r.Context()), *in)
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, res)
}
func (h *CraftingHandler) Start(w http.ResponseWriter, r *http.Request) {
	body, ok := httpapi.DecodeJSON[struct {
		crafting.StartInput
		ConfirmedPrice *int `json:"expected_price"`
	}](w, r)
	if !ok {
		return
	}
	if body.ConfirmedPrice == nil {
		respondError(w, r, crafting.ErrInvalid)
		return
	}
	in := body.StartInput
	in.ExpectedPrice = *body.ConfirmedPrice
	res, err := h.repo.Start(r.Context(), characterActor(r.Context()), in)
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, http.StatusOK, res)
}
