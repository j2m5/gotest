package handlers

import (
	"context"
	"net/http"
	"strconv"

	"gotest/internal/character"
	"gotest/internal/httpapi"
	"gotest/internal/merchant"
)

type MerchantService interface {
	Catalog(context.Context, character.Actor, int) (*merchant.Catalog, error)
	Purchase(context.Context, character.Actor, merchant.PurchaseInput) (*merchant.PurchaseResult, error)
	Sell(context.Context, character.Actor, merchant.SaleInput) (*merchant.SaleResult, error)
}
type MerchantHandler struct{ service MerchantService }

func NewMerchantHandler(service MerchantService) *MerchantHandler {
	return &MerchantHandler{service: service}
}

func (h *MerchantHandler) Catalog(w http.ResponseWriter, r *http.Request) {
	values := r.URL.Query()["character_id"]
	if len(values) != 1 {
		respondError(w, r, merchant.ErrInvalidInput)
		return
	}
	id, err := strconv.ParseInt(values[0], 10, 32)
	if err != nil || id <= 0 {
		respondError(w, r, merchant.ErrInvalidInput)
		return
	}
	result, err := h.service.Catalog(r.Context(), characterActor(r.Context()), int(id))
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, 200, result)
}

func (h *MerchantHandler) Purchase(w http.ResponseWriter, r *http.Request) {
	body, ok := httpapi.DecodeJSON[struct {
		CharacterID   int    `json:"character_id"`
		OfferID       int    `json:"offer_id"`
		ExpectedPrice string `json:"expected_price"`
		RequestID     string `json:"request_id"`
	}](w, r)
	if !ok {
		return
	}
	price, err := strconv.ParseInt(body.ExpectedPrice, 10, 64)
	if err != nil || price <= 0 || strconv.FormatInt(price, 10) != body.ExpectedPrice {
		respondError(w, r, merchant.ErrInvalidInput)
		return
	}
	result, err := h.service.Purchase(r.Context(), characterActor(r.Context()), merchant.PurchaseInput{
		CharacterID: body.CharacterID, OfferID: body.OfferID, ExpectedPrice: price, RequestID: body.RequestID,
	})
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, 200, result)
}

func (h *MerchantHandler) Sell(w http.ResponseWriter, r *http.Request) {
	body, ok := httpapi.DecodeJSON[struct {
		CharacterID   int    `json:"character_id"`
		ItemID        string `json:"item_id"`
		ExpectedPrice string `json:"expected_price"`
		RequestID     string `json:"request_id"`
	}](w, r)
	if !ok {
		return
	}
	itemID, itemErr := strconv.ParseInt(body.ItemID, 10, 64)
	price, priceErr := strconv.ParseInt(body.ExpectedPrice, 10, 64)
	if itemErr != nil || itemID <= 0 || strconv.FormatInt(itemID, 10) != body.ItemID || priceErr != nil || price <= 0 || strconv.FormatInt(price, 10) != body.ExpectedPrice {
		respondError(w, r, merchant.ErrInvalidInput)
		return
	}
	result, err := h.service.Sell(r.Context(), characterActor(r.Context()), merchant.SaleInput{CharacterID: body.CharacterID, ItemID: itemID, ExpectedPrice: price, RequestID: body.RequestID})
	if err != nil {
		respondError(w, r, err)
		return
	}
	httpapi.WriteJSON(w, 200, result)
}
