package world_test

import (
	"encoding/json"
	"gotest/internal/world"
	"testing"
)

// Omitting the operation from navigation must lose its round-trip contract.
func TestInvasionNavigationJSON(t *testing.T) {
	var nav world.Navigation
	if err := json.Unmarshal([]byte(`{"invasion":{"code":"manaan","title":"Manaan","planet_id":10,"planet_name":"Manaan","location_id":20,"location_name":"Landing","attacker":{"id":1,"code":"republic","name":"Republic"},"defender":{"id":2,"code":"empire","name":"Empire"},"role":"attacker","target_name":"Garrison","progress":2,"required_progress":10,"starts_at":"2026-01-01T00:00:00Z","ends_at":"2026-01-02T00:00:00Z","status":"active"}}`), &nav); err != nil {
		t.Fatal(err)
	}
	encoded, err := json.Marshal(nav)
	if err != nil {
		t.Fatal(err)
	}
	var got map[string]json.RawMessage
	if err := json.Unmarshal(encoded, &got); err != nil {
		t.Fatal(err)
	}
	if _, ok := got["invasion"]; !ok {
		t.Fatal("navigation discarded invasion projection")
	}
}

// The operation grants only its attacker the defender's occupied noncore world.
func TestInvasionAccess(t *testing.T) {
	for _, tc := range []struct {
		name                         string
		faction, planet, owner, core int
		status                       string
		content, allowed             bool
		reason                       string
	}{
		{"attacker", 1, 10, 2, 0, "active", true, true, "invasion"},
		{"defender", 2, 10, 2, 0, "active", true, true, "available"},
		{"third party", 3, 10, 2, 0, "active", true, false, "invasion_required"},
		{"another enemy world", 1, 11, 2, 0, "active", true, false, "invasion_required"},
		{"enemy core", 1, 10, 2, 2, "active", true, false, "raid_required"},
		{"ownership changed", 1, 10, 3, 0, "active", true, false, "invasion_required"},
		{"neutral", 1, 10, 0, 0, "active", true, false, "invasion_required"},
		{"repelled", 1, 10, 2, 0, "repelled", true, false, "invasion_required"},
		{"captured with stale owner", 1, 10, 2, 0, "captured", true, false, "invasion_required"},
		{"captured owned", 1, 10, 1, 0, "captured", true, true, "available"},
		{"empty", 1, 10, 2, 0, "active", false, false, "locations_unavailable"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			planet := world.Planet{ID: tc.planet}
			if tc.owner != 0 {
				planet.ControllingFaction = &world.Faction{ID: tc.owner}
			}
			if tc.core != 0 {
				planet.CoreFaction = &world.Faction{ID: tc.core}
			}
			invasion := &world.Invasion{PlanetID: 10, Attacker: world.Faction{ID: 1}, Defender: world.Faction{ID: 2}, Status: tc.status}
			got := world.AccessWithOperations(tc.faction, planet, tc.content, nil, invasion)
			if got.CanTravel != tc.allowed || got.Reason != tc.reason {
				t.Fatalf("access: %+v", got)
			}
		})
	}
}
