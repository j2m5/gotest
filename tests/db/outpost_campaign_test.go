package db_test

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"testing"
	"time"

	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/outpost"
	"gotest/internal/seed"
)

func installManaanOutposts(t *testing.T, ctx context.Context, s *testStorage) int {
	t.Helper()
	if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "operations", "manaan-outposts")); err != nil {
		t.Fatal(err)
	}
	var id int
	if err := s.pool.QueryRow(ctx, `SELECT id FROM outposts WHERE code='manaan_platform_control'`).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return id
}

func TestOutpostCampaignOutcomesUnifyAllOwners(t *testing.T) {
	for _, captured := range []bool{false, true} {
		t.Run(fmt.Sprintf("captured=%t", captured), func(t *testing.T) {
			duration := time.Hour
			if !captured {
				duration = 3 * time.Second
			}
			f := newInvasionFixture(t, 1, duration)
			id := installManaanOutposts(t, f.ctx, f.s)
			mustExec(t, f.ctx, f.s, `UPDATE outposts SET max_hp=1 WHERE id=$1`, id)
			mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=1 WHERE id=1`)
			mustExec(t, f.ctx, f.s, `UPDATE characters SET location_id=$1 WHERE id=1`, f.location)
			actor := repositoryActor(t, f.ctx, f.s, 1, "outpost-outcome")
			var key string
			if err := f.s.pool.QueryRow(f.ctx, `SELECT assault_key FROM outpost_fronts WHERE outpost_id=$1`, id).Scan(&key); err != nil {
				t.Fatal(err)
			}
			hit, err := db.NewOutpostRepository(f.s.pool).Strike(f.ctx, actor, outpost.StrikeInput{CharacterID: 1, OutpostID: id, AssaultKey: key, Key: "gain-foothold"})
			if err != nil || !hit.Captured {
				t.Fatalf("partial occupation: %+v %v", hit, err)
			}
			var imperial int
			count := func() int {
				t.Helper()
				if err := f.s.pool.QueryRow(f.ctx, `SELECT count(*) FROM outpost_fronts f JOIN factions a ON a.id=f.owner_faction_id WHERE a.code='sith_empire'`).Scan(&imperial); err != nil {
					t.Fatal(err)
				}
				return imperial
			}
			if count() != 1 {
				t.Fatalf("wanted exactly one occupied port, got %d", imperial)
			}
			if captured {
				mustExec(t, f.ctx, f.s, `UPDATE characters SET global_cooldown_ready_at=NULL WHERE id=1`)
				winMajorOrderEncounter(t, f.start(t, 1, f.attackSpawn, "take-planet"), "finish-planet")
				if count() != 5 {
					t.Fatalf("winning attacker owns %d objects", imperial)
				}
			} else {
				mustExec(t, f.ctx, f.s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.03) FROM planet_invasions WHERE id=$1`, f.id)
				if count() != 0 {
					t.Fatalf("repelled attacker retains %d objects", imperial)
				}
			}
			var reset int
			if err := f.s.pool.QueryRow(f.ctx, `SELECT count(*) FROM outpost_fronts WHERE operation_key IS NULL AND assault_key='' AND hp=max_hp AND guards_left=guard_count`).Scan(&reset); err != nil || reset != 5 {
				t.Fatalf("peaceful planet: %d %v", reset, err)
			}
		})
	}
}

func TestOutpostRecruitCaptureAndCounterattack(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	id := installManaanOutposts(t, ctx, s)
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT id FROM factions WHERE code='sith_empire') WHERE code='manaan'`)
	if _, err := seed.Run(ctx, s.pool, filepath.Join("..", "..", "operations", "republic-manaan")); err != nil {
		t.Fatal(err)
	}
	location := locationAt(t, ctx, s, "manaan", 1)
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id IN(1,2,3)`, location)
	mustExec(t, ctx, s, `UPDATE users SET character_id=CASE id WHEN 1 THEN 2 ELSE 3 END WHERE id IN(1,2);
 SELECT grant_starting_weapon(1); SELECT grant_starting_weapon(2); SELECT grant_starting_weapon(3);
 INSERT INTO character_abilities(character_id,ability_id) SELECT c.id,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id ON CONFLICT DO NOTHING`)
	primary, ally := repositoryActor(t, ctx, s, 1, "field-consul"), repositoryActor(t, ctx, s, 2, "field-trooper")
	repo := db.NewOutpostRepository(s.pool)
	var stamp string
	var spawn int
	guard := func() {
		t.Helper()
		err := s.pool.QueryRow(ctx, `SELECT f.assault_key,s.id FROM outpost_fronts f
 JOIN outpost_garrisons g ON g.outpost_id=f.outpost_id AND g.faction_id=f.owner_faction_id
 JOIN npc_spawns s ON s.location_npc_id=g.location_npc_id WHERE f.outpost_id=$1 AND s.slot=1`, id).Scan(&stamp, &spawn)
		if err != nil {
			t.Fatal(err)
		}
	}
	guard()
	battles := seededCombatRepository(s.pool, ordinaryCombatSeed)
	b, err := battles.Start(ctx, primary, combat.StartInput{CharacterID: 2, LocationID: location, NPCSpawnID: spawn, OutpostAssaultKey: stamp, Key: "field-guard"})
	if err != nil {
		t.Fatal(err)
	}
	b, err = battles.Use(ctx, primary, b.Battle.ID, combat.UseInput{CharacterID: 2, AbilityID: basicAbilityID(t, ctx, s, 2), Key: "field-guard-hit"})
	if err != nil || b.Battle.Status != combat.Active || b.Battle.NPC.HPCurrent >= b.Battle.NPC.HP {
		t.Fatalf("ordinary basic attack: %+v %v", b, err)
	}
	// Play at the real global cooldown with original health, equipment, energy and guard count.
	assault := func(actor character.Actor, char int) {
		t.Helper()
		for n := 1; n <= 12; n++ {
			in := outpost.StrikeInput{CharacterID: char, OutpostID: id, AssaultKey: stamp, Key: fmt.Sprintf("field-%d-%d", char, n)}
			var result *outpost.StrikeResult
			for {
				result, err = repo.Strike(ctx, actor, in)
				if !errors.Is(err, outpost.ErrCooldown) {
					break
				}
				time.Sleep(150 * time.Millisecond)
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.Captured {
				t.Logf("Level-one character %d captured the dispatch post in %d strikes with %d HP", char, n, result.Character.HPCurrent)
				return
			}
		}
		t.Fatal("post did not fall")
	}
	assault(ally, 3)
	ended, err := battles.View(ctx, primary, b.Battle.ID, 2, 0)
	if err != nil || ended.Battle.Status != combat.Surrendered {
		t.Fatalf("guard surrender: %+v %v", ended, err)
	}
	// A restarted dispatcher, including competing game processes, delivers the offline ally once.
	results := make(chan error, 2)
	for range 2 {
		go func() { _, err := db.NewOutpostRepository(s.pool).DeliverNextReward(ctx); results <- err }()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if more, err := repo.DeliverNextReward(ctx); err != nil || more {
		t.Fatalf("reward delivered twice: %v %v", more, err)
	}
	imperialID := 1
	if _, err = db.NewCharacterRepository(s.pool).SetActive(ctx, primary, &imperialID); err != nil {
		t.Fatal(err)
	}
	guard()
	assault(primary, imperialID)
	var receipts, paid, settled, progress int
	err = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM outpost_rewards WHERE delivered_at IS NOT NULL),
 (SELECT count(*) FROM wallet_entries WHERE source='outpost'),(SELECT count(*) FROM outpost_rounds WHERE captured_at IS NOT NULL),
 (SELECT progress FROM planet_invasions WHERE code='republic_manaan_counteroffensive')`).Scan(&receipts, &paid, &settled, &progress)
	if err != nil || receipts != 3 || paid != 3 || settled != 2 || progress != 0 {
		t.Fatalf("delivered/wallet/captures/invasion: %d/%d/%d/%d %v", receipts, paid, settled, progress, err)
	}
}
