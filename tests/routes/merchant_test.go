package routes_test

import (
	"context"
	"math"
	"testing"
	"time"

	"gotest/internal/auth"
	"gotest/internal/character"
	"gotest/internal/inventory"
	"gotest/internal/item"
	"gotest/internal/merchant"
)

type merchantStub struct {
	empty bool
	err   error
}

func merchantTemplate() item.Template {
	return item.Template{ID: 1, Code: "sith_warrior_vendor_chest", Name: "Походная броня послушника", ClassID: 1, Slot: "chest", RequiredLevel: 10, Quality: "premium", Icon: "images/items/sith_warrior_vendor_chest.png", Stats: item.Stats{Mastery: 8, Endurance: 10, Power: 2, ArmorRating: 32}, SourceURL: "private-reference", SourceID: "18446744073709551615"}
}
func (s *merchantStub) Catalog(_ context.Context, _ character.Actor, id int) (*merchant.Catalog, error) {
	result := &merchant.Catalog{CharacterID: id, Merchant: merchant.Merchant{ID: 1, Code: "equipment", Name: "Торговец", Image: "images/scenes/merchant.jpg"}, Offers: []merchant.Offer{}}
	if !s.empty {
		result.Offers = append(result.Offers, merchant.Offer{ID: 1, Template: merchantTemplate(), PriceCredits: 30})
	}
	return result, s.err
}
func (s *merchantStub) Purchase(_ context.Context, _ character.Actor, in merchant.PurchaseInput) (*merchant.PurchaseResult, error) {
	return &merchant.PurchaseResult{PurchaseID: 9007199254740993, ItemID: 9007199254740994, CharacterID: in.CharacterID, PriceCredits: in.ExpectedPrice, BalanceAfter: math.MaxInt64 - 30, Replayed: true}, s.err
}

func (s *merchantStub) Sell(_ context.Context, _ character.Actor, in merchant.SaleInput) (*merchant.SaleResult, error) {
	return &merchant.SaleResult{SaleID: 9007199254740993, ItemID: in.ItemID, CharacterID: in.CharacterID, PriceCredits: in.ExpectedPrice, BalanceAfter: math.MaxInt64, Replayed: true}, s.err
}

type inventoryStub struct {
	empty bool
	err   error
}

func (s *inventoryStub) List(_ context.Context, _ character.Actor, id int, _ int64) (*inventory.List, error) {
	result := &inventory.List{CharacterID: id, Items: []inventory.Item{}}
	if !s.empty {
		cursor := "9007199254740994"
		result.NextCursor = &cursor
		result.Items = append(result.Items, inventory.Item{ID: 9007199254740994, Template: merchantTemplate(), CreatedAt: time.Now().UTC()})
	}
	return result, s.err
}
func TestMerchantRoutesRequireAuthenticationAndAvailableServices(t *testing.T) {
	h := router(t, &authStub{user: &auth.Identity{ID: 1}}, false, 30)
	for _, endpoint := range []struct{ method, path, body string }{
		{"GET", "/api/merchant?character_id=1", ""}, {"GET", "/api/inventory?character_id=1", ""},
		{"POST", "/api/merchant/purchase", `{"character_id":1,"offer_id":1,"expected_price":"30","request_id":"test"}`},
		{"POST", "/api/merchant/sell", `{"character_id":1,"item_id":"1","expected_price":"7","request_id":"sale:test"}`},
	} {
		requireAPIError(t, request(h, endpoint.method, endpoint.path, endpoint.body, nil), 401, "unauthenticated")
		requireAPIError(t, request(h, endpoint.method, endpoint.path, endpoint.body, characterCookie()), 503, "not_ready")
		requireAPIError(t, request(h, "DELETE", endpoint.path, "", characterCookie()), 405, "method_not_allowed")
	}
}
