package routes_test

import (
	"context"
	"gotest/internal/auth"
	"gotest/internal/character"
	"gotest/internal/crafting"
	"net/http"
	"testing"
	"time"
)

type craftingStub struct{ err error }

func (s *craftingStub) View(context.Context, character.Actor, int, int64) (*crafting.View, error) {
	return &crafting.View{CharacterID: 10, ServerTime: time.Now(), Professions: []crafting.Profession{}, Materials: []crafting.Material{}, Missions: []crafting.Mission{}, Recipes: []crafting.Recipe{}, Recent: []crafting.Job{}}, s.err
}
func (s *craftingStub) Train(context.Context, character.Actor, crafting.TrainInput) (*crafting.Result, error) {
	return &crafting.Result{}, s.err
}
func (s *craftingStub) Start(context.Context, character.Actor, crafting.StartInput) (*crafting.Result, error) {
	return &crafting.Result{JobID: 1}, s.err
}
func TestCraftingRoutesRequireAccount(t *testing.T) {
	h := router(t, &authStub{user: &auth.Identity{ID: 1}}, false, 30)
	for _, tc := range []struct{ path, method string }{{"/api/crafting?character_id=1", "GET"}, {"/api/crafting/train", "POST"}, {"/api/crafting/start", "POST"}} {
		if w := request(h, tc.method, tc.path, "", nil); w.Code != http.StatusUnauthorized {
			t.Fatalf("%s anonymous %d", tc.path, w.Code)
		}
		if w := request(h, tc.method, tc.path, "", &http.Cookie{Name: "session_token", Value: "test"}); w.Code != http.StatusServiceUnavailable {
			t.Fatalf("%s unconfigured %d", tc.path, w.Code)
		}
	}
}
