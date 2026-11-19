package routes_test

import (
	"context"
	"gotest/internal/attributes"
	"gotest/internal/auth"
	"gotest/internal/character"
	"gotest/internal/equipment"
	"gotest/internal/inventory"
	"gotest/internal/item"
	"math"
	"testing"
	"time"
)

type equipmentStub struct {
	empty bool
	err   error
}

func (s *equipmentStub) View(_ context.Context, _ character.Actor, id int) (*equipment.View, error) {
	stats, _ := attributes.Calculate(item.Stats{Mastery: 10, Endurance: 10, Power: 10}, item.Stats{}, 100)
	result := &equipment.View{CharacterID: id, Revision: math.MaxInt64, Attributes: stats, Slots: []equipment.Slot{}}
	for _, code := range []string{"head", "chest", "wrists", "hands", "waist", "legs", "feet", "main_hand", "off_hand", "ear", "implant_1", "implant_2", "relic_1", "relic_2"} {
		slot := equipment.Slot{Code: code, Name: code, TemplateSlot: equipment.SlotKind(code)}
		if !s.empty && code == "chest" {
			slot.Item = &inventory.Item{ID: 9007199254740994, Template: merchantTemplate(), CreatedAt: time.Now().UTC(), EquippedSlot: &code}
		}
		result.Slots = append(result.Slots, slot)
	}
	return result, s.err
}
func (s *equipmentStub) Change(ctx context.Context, actor character.Actor, in equipment.Change) (*equipment.View, error) {
	return s.View(ctx, actor, in.CharacterID)
}

func TestEquipmentRoutesKeepAuthMethodsAndUnavailableContract(t *testing.T) {
	h := router(t, &authStub{user: &auth.Identity{ID: 1}}, false, 30)
	for _, method := range []string{"GET", "PUT"} {
		path, body := "/api/equipment?character_id=1", ""
		if method == "PUT" {
			body = `{"character_id":1,"slot":"chest","item_id":null,"expected_revision":"0"}`
		}
		requireAPIError(t, request(h, method, path, body, nil), 401, "unauthenticated")
		requireAPIError(t, request(h, method, path, body, characterCookie()), 503, "not_ready")
	}
	w := request(h, "POST", "/api/equipment", "", characterCookie())
	requireAPIError(t, w, 405, "method_not_allowed")
	if w.Header().Get("Allow") != "GET, PUT" {
		t.Fatal(w.Header().Get("Allow"))
	}
}
