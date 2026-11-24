package db_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"reflect"
	"sync"
	"testing"

	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/seed"
	"gotest/internal/wallet"
	"gotest/internal/world"
)

const capitalAchievementCode = "capital_elite_victory"

func capitalAchievementEncounter(t *testing.T, s *testStorage, ctx context.Context, route placementPatternRoute, key string) executionFixture {
	t.Helper()
	mustExec(t, ctx, s, `UPDATE characters SET level=50,experience=(SELECT experience_required FROM levels WHERE level=50),hp=10000,hp_current=10000,mp_current=mp WHERE id=$1`, route.characterID)
	var userID int
	if err := s.pool.QueryRow(ctx, `SELECT user_id FROM characters WHERE id=$1`, route.characterID).Scan(&userID); err != nil {
		t.Fatal(err)
	}
	actor := repositoryActor(t, ctx, s, userID, key)
	c, err := db.NewCharacterRepository(s.pool).SetActive(ctx, actor, &route.characterID)
	if err != nil {
		t.Fatal(err)
	}
	in := combat.StartInput{CharacterID: route.characterID, Key: key}
	if err := s.pool.QueryRow(ctx, `SELECT l.id,sp.id FROM location_npcs n
 JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
 JOIN npc_templates nt ON nt.id=n.npc_template_id JOIN npc_spawns sp ON sp.location_npc_id=n.id
 WHERE p.code=$1 AND l.code=$2 AND n.code=$3 AND nt.code=$4 AND sp.slot=1`, route.planet, route.area, route.code, route.template).Scan(&in.LocationID, &in.NPCSpawnID); err != nil {
		t.Fatal(err)
	}
	if _, err := db.NewWorldRepository(s.pool).Move(ctx, actor, world.MoveInput{CharacterID: c.ID, FromLocationID: c.LocationID, LocationID: in.LocationID}); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `SELECT grant_starting_weapon($1)`, route.characterID)
	mustExec(t, ctx, s, `INSERT INTO character_abilities(character_id,ability_id) SELECT $1,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=$1 ON CONFLICT DO NOTHING`, route.characterID)
	f := executionFixture{s: s, ctx: ctx, actor: actor, in: in, r: seededCombatRepository(s.pool, ordinaryCombatSeed)}
	f.abilityID = basicAbilityID(t, ctx, s, route.characterID)
	mustExec(t, ctx, s, `UPDATE abilities SET damage=10000 WHERE id=$1`, f.abilityID)
	started, err := f.r.Start(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	f.battle = started.Battle
	return f
}

func assertCapitalAchievementWin(t *testing.T, f executionFixture, key string, awarded bool) {
	t.Helper()
	result, err := f.cast(key)
	if err != nil || result.Battle.Status != combat.Won {
		t.Fatalf("capital elite victory: %+v, %v", result, err)
	}
	view := f.view(t)
	last := view.Events[len(view.Events)-1]
	if last.Kind != "won" || last.Credits != 450 || last.Experience != 0 {
		t.Fatalf("cap victory must preserve 450 credits and no extra XP: %+v", last)
	}
	raw, err := json.Marshal(last)
	if err != nil {
		t.Fatal(err)
	}
	var payload struct {
		Achievement *struct {
			Code  string `json:"code"`
			Name  string `json:"name"`
			Coins string `json:"cartel_coins"`
		} `json:"achievement"`
	}
	if err := json.Unmarshal(raw, &payload); err != nil {
		t.Fatal(err)
	}
	if awarded {
		if payload.Achievement == nil || payload.Achievement.Code != capitalAchievementCode || payload.Achievement.Name != "Защитник столицы" || payload.Achievement.Coins != "5" {
			t.Fatalf("first elite victory must award achievement and 5 cartel coins: %s", raw)
		}
	} else if payload.Achievement != nil {
		t.Fatalf("repeated/control win awarded achievement: %s", raw)
	}
}

func TestCapitalAchievementFirstEliteVictory(t *testing.T) {
	for _, route := range capitalElitePatternRoutes {
		t.Run(route.planet, func(t *testing.T) {
			s, ctx := characterTestStorage(t, true)
			f := capitalAchievementEncounter(t, s, ctx, route, "achievement-start")
			assertCapitalAchievementWin(t, f, "achievement-win", true)
			assertCapitalAchievementLedger(t, f, 1, 5)
		})
	}
}

func assertCapitalAchievementLedger(t *testing.T, f executionFixture, receipts int, coins int64) {
	t.Helper()
	var count, entries int
	var balance int64
	if err := f.s.pool.QueryRow(f.ctx, `SELECT
 (SELECT count(*) FROM user_achievements WHERE user_id=$1),
 (SELECT balance FROM wallets WHERE user_id=$1 AND currency='cartel_coins'),
 (SELECT count(*) FROM wallet_entries e JOIN wallets w ON w.id=e.wallet_id WHERE w.user_id=$1 AND e.source='achievement')`, f.actor.UserID).Scan(&count, &balance, &entries); err != nil {
		t.Fatal(err)
	}
	if count != receipts || entries != receipts || balance != coins {
		t.Fatalf("durable achievement receipts/entries/coins=%d/%d/%d; want %d/%d/%d", count, entries, balance, receipts, receipts, coins)
	}
	if receipts == 1 {
		var key, description string
		var amount int64
		var receiptBattle int64
		if err := f.s.pool.QueryRow(f.ctx, `SELECT e.operation_key,e.description,e.amount,u.battle_id
 FROM user_achievements u JOIN wallets w ON w.user_id=u.user_id AND w.currency='cartel_coins'
 JOIN wallet_entries e ON e.wallet_id=w.id AND e.source='achievement' WHERE u.user_id=$1`, f.actor.UserID).Scan(&key, &description, &amount, &receiptBattle); err != nil {
			t.Fatal(err)
		}
		if key != fmt.Sprintf("pve:%d", receiptBattle) || description != "Достижение «Защитник столицы»" || amount != 5 {
			t.Fatalf("achievement ledger identity: %q/%q/%d", key, description, amount)
		}
	}
}

func TestCapitalAchievementAccountOnceAcrossBothCharactersAndReplay(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	f := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[0], "republic-start")
	assertCapitalAchievementWin(t, f, "republic-win", true)
	before := f.view(t)
	f.r = db.NewCombatRepository(s.pool)
	result, err := f.cast("republic-win")
	if err != nil || !result.Replayed || !reflect.DeepEqual(before.Events, f.view(t).Events) {
		t.Fatalf("restart/replay changed victory: %+v, %v", result, err)
	}
	g := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[1], "empire-start")
	assertCapitalAchievementWin(t, g, "empire-win", false)
	assertCapitalAchievementLedger(t, g, 1, 5)
	var credits, extraXP int64
	if err := s.pool.QueryRow(ctx, `SELECT sum(w.balance),sum(c.experience-l.experience_required)
 FROM characters c JOIN wallets w ON w.character_id=c.id AND w.currency='credits'
 JOIN levels l ON l.level=c.level WHERE c.user_id=1`).Scan(&credits, &extraXP); err != nil {
		t.Fatal(err)
	}
	if credits != 900 || extraXP != 0 {
		t.Fatalf("both legitimate wins: credits=%d extraXP=%d", credits, extraXP)
	}
}

func TestCapitalAchievementOtherAccountCanEarn(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	f := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[0], "first-account")
	assertCapitalAchievementWin(t, f, "win-first", true)
	// Advance only spawn readiness; the second account wins through real Start/Use.
	mustExec(t, ctx, s, `UPDATE npc_spawns SET respawn_at=NULL WHERE id=$1`, f.in.NPCSpawnID)
	route := capitalElitePatternRoutes[0]
	route.characterID = 3
	g := capitalAchievementEncounter(t, s, ctx, route, "other-account")
	assertCapitalAchievementWin(t, g, "other-win", true)
	assertCapitalAchievementLedger(t, g, 1, 5)
	assertCapitalAchievementLedger(t, f, 1, 5)
}

func TestCapitalAchievementConcurrentKillingBlowIsIdempotent(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	f := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[0], "concurrent-start")
	var wg sync.WaitGroup
	results := make(chan *combat.Result, 2)
	errors := make(chan error, 2)
	for range 2 {
		wg.Add(1)
		go func() { defer wg.Done(); result, err := f.cast("same-killing-blow"); results <- result; errors <- err }()
	}
	wg.Wait()
	replayed := 0
	for range 2 {
		if err := <-errors; err != nil {
			t.Fatal(err)
		}
		result := <-results
		if result.Battle.Status != combat.Won {
			t.Fatal(result)
		}
		if result.Replayed {
			replayed++
		}
	}
	if replayed != 1 {
		t.Fatalf("replayed %d concurrent commands, want 1", replayed)
	}
	assertCapitalAchievementLedger(t, f, 1, 5)
	if events := f.view(t).Events; len(events) != 3 || events[2].Kind != "won" {
		t.Fatalf("duplicate victory history: %+v", events)
	}
}

func TestCapitalAchievementSnapshotSurvivesCatalogEditAndDetach(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	f := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[0], "snapshot-start")
	mustExec(t, ctx, s, `UPDATE achievements SET name='Изменено',cartel_coins=99 WHERE code=$1`, capitalAchievementCode)
	mustExec(t, ctx, s, `UPDATE location_npcs SET victory_achievement_id=NULL`)
	f.r = db.NewCombatRepository(s.pool)
	assertCapitalAchievementWin(t, f, "snapshot-win", true)
	assertCapitalAchievementLedger(t, f, 1, 5)
}

func TestCapitalAchievementPreseedActiveBattleHasNoGrant(t *testing.T) {
	s, ctx := characterTestStorageThroughSeed(t, "", capitalElitePatternSeed)
	f := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[0], "before-achievement-seed")
	if _, err := seed.Run(ctx, s.pool, testSeedDirectory(t, "", "62_capital_elite_achievement.sql")); err != nil {
		t.Fatal(err)
	}
	f.r = db.NewCombatRepository(s.pool)
	assertCapitalAchievementWin(t, f, "old-battle-win", false)
	assertCapitalAchievementLedger(t, f, 0, 0)
}

func TestCapitalAchievementPremiumFailureRollsBackAndRetries(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	f := capitalAchievementEncounter(t, s, ctx, capitalElitePatternRoutes[0], "rollback-start")
	mustExec(t, ctx, s, `UPDATE wallets SET balance=$1 WHERE user_id=1 AND currency='cartel_coins'`, int64(math.MaxInt64))
	before := characterStatsSnapshot(t, ctx, s)
	if _, err := f.cast("retry-win"); !errors.Is(err, wallet.ErrOverflow) {
		t.Fatalf("premium overflow: %v", err)
	}
	view := f.view(t)
	if view.Battle.Status != combat.Active || view.Battle.NPC.HPCurrent != view.Battle.NPC.HP || len(view.Events) != 1 || before != characterStatsSnapshot(t, ctx, s) {
		t.Fatalf("failed premium payment committed partial victory: %+v", view)
	}
	assertCapitalAchievementLedger(t, f, 0, math.MaxInt64)
	var receipts, credits int64
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM character_experience_rewards WHERE character_id=$1),(SELECT balance FROM wallets WHERE character_id=$1 AND currency='credits')`, f.in.CharacterID).Scan(&receipts, &credits); err != nil {
		t.Fatal(err)
	}
	if receipts != 0 || credits != 0 {
		t.Fatalf("failed payment retained XP/credits: %d/%d", receipts, credits)
	}
	mustExec(t, ctx, s, `UPDATE wallets SET balance=0 WHERE user_id=1 AND currency='cartel_coins'`)
	assertCapitalAchievementWin(t, f, "retry-win", true)
	assertCapitalAchievementLedger(t, f, 1, 5)
}

func TestCapitalAchievementOtherPlacementsDoNotGrant(t *testing.T) {
	for _, route := range []placementPatternRoute{
		{2, "coruscant", "sealed_sectors", "elite", "ancient_automaton"},
		{1, "dromund_kaas", "sealed_sanctum", "normal", "guardian_droid"},
		{2, "coruscant", "deep_underlevels", "extra_elite", "ancient_automaton"},
	} {
		t.Run(route.planet+"/"+route.area+"/"+route.code, func(t *testing.T) {
			s, ctx := characterTestStorage(t, true)
			if route.code == "extra_elite" {
				mustExec(t, ctx, s, `INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT n.location_id,n.npc_template_id,'extra_elite',4,50,'elite' FROM location_npcs n
 JOIN locations l ON l.id=n.location_id WHERE l.code='deep_underlevels' AND n.code='elite'`)
				mustExec(t, ctx, s, `INSERT INTO npc_spawns(location_npc_id,slot) SELECT id,1 FROM location_npcs WHERE code='extra_elite'`)
			}
			f := capitalAchievementEncounter(t, s, ctx, route, "control-start")
			result, err := f.cast("control-win")
			if err != nil || result.Battle.Status != combat.Won {
				t.Fatalf("control victory: %+v, %v", result, err)
			}
			view := f.view(t)
			last := view.Events[len(view.Events)-1]
			raw, err := json.Marshal(last)
			if err != nil {
				t.Fatal(err)
			}
			var payload map[string]json.RawMessage
			if err := json.Unmarshal(raw, &payload); err != nil {
				t.Fatal(err)
			}
			if last.Kind != "won" || payload["achievement"] != nil {
				t.Fatalf("control placement awarded achievement: %s", raw)
			}
			assertCapitalAchievementLedger(t, f, 0, 0)
			var plans int
			if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM battle_achievement_plans WHERE battle_id=$1`, f.battle.ID).Scan(&plans); err != nil {
				t.Fatal(err)
			}
			if plans != 0 {
				t.Fatalf("control placement received %d plans", plans)
			}
		})
	}
}
