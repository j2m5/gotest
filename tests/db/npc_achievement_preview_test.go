package db_test

import (
	"testing"

	"gotest/internal/db"
	"gotest/internal/npc"
	"gotest/internal/world"
)

func assertNPCPreview(t *testing.T, list *npc.List, eliteID int, earned bool) {
	t.Helper()
	found := false
	want := npc.VictoryAchievement{Code: capitalAchievementCode, Name: "Защитник столицы", CartelCoins: 5, Earned: earned}
	for _, instance := range list.NPCs {
		if instance.ID == eliteID {
			found = true
			if instance.VictoryAchievement == nil || *instance.VictoryAchievement != want {
				t.Fatalf("elite preview: %+v; want %+v", instance.VictoryAchievement, want)
			}
		} else if instance.VictoryAchievement != nil {
			t.Fatalf("unbound placement exposes achievement: %+v", instance)
		}
	}
	if !found {
		t.Fatalf("elite spawn %d missing from list: %+v", eliteID, list)
	}
}

func TestNPCListAchievementPreviewAccountStateAfterRealVictory(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	repo := db.NewNPCRepository(s.pool)
	otherFaction := newPlacementPatternEncounter(t, s, ctx, capitalElitePatternRoutes[1])
	list, err := repo.List(ctx, otherFaction.actor, otherFaction.in.CharacterID, otherFaction.in.LocationID)
	if err != nil {
		t.Fatal(err)
	}
	assertNPCPreview(t, list, otherFaction.in.NPCSpawnID, false)
	// The seeded normal and elite droids share a template and name.
	if len(list.NPCs) != 4 || list.NPCs[0].Rank != "normal" || list.NPCs[0].NPCTemplateID != list.NPCs[3].NPCTemplateID || list.NPCs[0].Name != list.NPCs[3].Name {
		t.Fatalf("same-name normal fixture: %+v", list)
	}

	route := capitalElitePatternRoutes[0]
	f := capitalAchievementEncounter(t, s, ctx, route, "preview-first-start")
	assertHidden := func() {
		t.Helper()
		list, err := repo.List(ctx, f.actor, route.characterID, f.in.LocationID)
		if err != nil {
			t.Fatal(err)
		}
		for _, instance := range list.NPCs {
			if instance.ID == f.in.NPCSpawnID {
				t.Fatalf("occupied/respawning elite exposed: %+v", instance)
			}
		}
	}
	assertHidden()
	assertCapitalAchievementWin(t, f, "preview-first-win", true)
	assertHidden()
	mustExec(t, ctx, s, `UPDATE npc_spawns SET respawn_at=NULL WHERE id=$1`, f.in.NPCSpawnID)
	list, err = repo.List(ctx, f.actor, route.characterID, f.in.LocationID)
	if err != nil {
		t.Fatal(err)
	}
	assertNPCPreview(t, list, f.in.NPCSpawnID, true)

	// Another account at the same placement still sees the available account reward.
	other := repositoryActor(t, ctx, s, 2, "preview-other-account")
	otherID := 3
	c, err := db.NewCharacterRepository(s.pool).SetActive(ctx, other, &otherID)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewWorldRepository(s.pool).Move(ctx, other, world.MoveInput{CharacterID: otherID, FromLocationID: c.LocationID, LocationID: f.in.LocationID}); err != nil {
		t.Fatal(err)
	}
	list, err = repo.List(ctx, other, otherID, f.in.LocationID)
	if err != nil {
		t.Fatal(err)
	}
	assertNPCPreview(t, list, f.in.NPCSpawnID, false)

	// The original account's character in the other faction shares the earned state.
	if _, err := db.NewCharacterRepository(s.pool).SetActive(ctx, otherFaction.actor, &otherFaction.in.CharacterID); err != nil {
		t.Fatal(err)
	}
	list, err = repo.List(ctx, otherFaction.actor, otherFaction.in.CharacterID, otherFaction.in.LocationID)
	if err != nil {
		t.Fatal(err)
	}
	assertNPCPreview(t, list, otherFaction.in.NPCSpawnID, true)
}
