package world_test

import (
	"gotest/internal/world"
	"testing"
)

// Removing the order grant, or letting it bypass ownership/core/content guards,
// must break this policy test.
func TestMajorOrderAccess(t *testing.T) {
	order := &world.MajorOrder{PlanetID: 10, Status: "active"}
	for _, tc := range []struct {
		name    string
		planet  world.Planet
		content bool
		status  string
		allowed bool
		reason  string
	}{
		{"neutral target", world.Planet{ID: 10}, true, "active", true, "major_order"},
		{"another planet", world.Planet{ID: 11}, true, "active", false, "invasion_required"},
		{"expired", world.Planet{ID: 10}, true, "expired", false, "invasion_required"},
		{"completed", world.Planet{ID: 10}, true, "completed", false, "invasion_required"},
		{"core", world.Planet{ID: 10, CoreFaction: &world.Faction{ID: 2}}, true, "active", false, "raid_required"},
		{"foreign owner", world.Planet{ID: 10, ControllingFaction: &world.Faction{ID: 2}}, true, "active", false, "invasion_required"},
		{"owned", world.Planet{ID: 10, ControllingFaction: &world.Faction{ID: 1}}, true, "active", true, "available"},
		{"empty target", world.Planet{ID: 10}, false, "active", false, "locations_unavailable"},
		{"empty owned", world.Planet{ID: 10, ControllingFaction: &world.Faction{ID: 1}}, false, "active", false, "locations_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			order.Status = tc.status
			got := world.AccessWithMajorOrder(1, tc.planet, tc.content, order)
			if got.CanTravel != tc.allowed || got.Reason != tc.reason {
				t.Fatalf("access: %+v", got)
			}
		})
	}
}
