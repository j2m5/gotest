package db_test

import (
	"errors"
	"fmt"
	"math"
	"sync"
	"testing"
	"time"

	"gotest/internal/character"
	"gotest/internal/db"
	"gotest/internal/outpost"
)

// These scenarios change fixture health/cooldowns, but earn every point and
// change every owner through the same repository operations as a player.
func influenceFixture(t *testing.T, duration time.Duration) invasionFixture {
	t.Helper()
	f := newInvasionFixture(t, 12, duration)
	installManaanOutposts(t, f.ctx, f.s)
	mustExec(t, f.ctx, f.s, `UPDATE outposts SET max_hp=1`)
	return f
}

func influenceActor(t *testing.T, f invasionFixture, char int, key string) character.Actor {
	t.Helper()
	var user int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT user_id FROM characters WHERE id=$1`, char).Scan(&user); err != nil {
		t.Fatal(err)
	}
	a := repositoryActor(t, f.ctx, f.s, user, fmt.Sprintf("%s-%d", key, time.Now().UnixNano()))
	if _, err := db.NewCharacterRepository(f.s.pool).SetActive(f.ctx, a, &char); err != nil {
		t.Fatal(err)
	}
	return a
}

func influenceInput(t *testing.T, f invasionFixture, char int, code, key string) (character.Actor, outpost.StrikeInput) {
	t.Helper()
	var id, location, planet int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT o.id,o.location_id,l.planet_id FROM outposts o JOIN locations l ON l.id=o.location_id WHERE o.code=$1`, "manaan_"+code).Scan(&id, &location, &planet); err != nil {
		t.Fatal(err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE characters SET location_id=$2,global_cooldown_ready_at=NULL,hp_current=hp,mp_current=mp WHERE id=$1`, char, location)
	a := influenceActor(t, f, char, key)
	catalog, err := db.NewOutpostRepository(f.s.pool).List(f.ctx, a, char, planet)
	if err != nil {
		t.Fatal(err)
	}
	for _, post := range catalog.Outposts {
		if post.ID == id {
			return a, outpost.StrikeInput{CharacterID: char, OutpostID: id, AssaultKey: post.AssaultKey, Key: key}
		}
	}
	t.Fatal("missing invasion outpost")
	return a, outpost.StrikeInput{}
}

func influenceCapture(t *testing.T, f invasionFixture, char int, code, key string) {
	t.Helper()
	a, in := influenceInput(t, f, char, code, key)
	r, err := db.NewOutpostRepository(f.s.pool).Strike(f.ctx, a, in)
	if err != nil || !r.Captured {
		t.Fatalf("capture %s by character %d: %+v %v", code, char, r, err)
	}
}

func influenceWin(t *testing.T, f invasionFixture, char int, key string) executionFixture {
	t.Helper()
	spawn := f.attackSpawn
	if char == 3 {
		spawn = f.defendSpawn
	}
	mustExec(t, f.ctx, f.s, `UPDATE characters SET global_cooldown_ready_at=NULL,hp_current=hp,mp_current=mp WHERE id=$1`, char)
	mustExec(t, f.ctx, f.s, `UPDATE character_abilities SET ready_at=NULL WHERE character_id=$1`, char)
	mustExec(t, f.ctx, f.s, `UPDATE npc_spawns SET respawn_at=NULL WHERE id=$1`, spawn)
	g := f.start(t, char, spawn, key)
	winMajorOrderEncounter(t, g, key+"-win")
	return g
}

func influenceScore(t *testing.T, f invasionFixture, char, combat, held, total int, bonus float64, status string) {
	t.Helper()
	a := influenceActor(t, f, char, fmt.Sprintf("score-%d-%d-%d-%g", char, combat, held, bonus))
	nav, err := db.NewWorldRepository(f.s.pool).Navigation(f.ctx, a, char)
	if err != nil || nav.Invasion == nil {
		t.Fatalf("invasion navigation: %+v %v", nav, err)
	}
	score := nav.Invasion
	want := min(12, float64(combat)+bonus)
	if score.Status != status || score.CombatProgress != combat || score.OutpostsHeld != held || score.OutpostsTotal != total ||
		score.RequiredProgress != 12 || math.Abs(score.Progress-want) > 1e-9 || math.Abs(score.OutpostProgress-bonus) > 1e-9 {
		t.Fatalf("invasion %+v, want status=%s score=%g combat=%d bonus=%g holding=%d/%d", score, status, want, combat, bonus, held, total)
	}
}

var influencePosts = []string{"platform_control", "pier_watch", "kolto_customs", "berth_patrol", "pump_station"}

func TestInvasionInfluenceFlowWeightedHoldsAndDefenderRetake(t *testing.T) {
	f := influenceFixture(t, time.Hour)
	influenceWin(t, f, 3, "defense-at-zero")
	influenceScore(t, f, 3, 0, 0, 5, 0, "active")
	weights := []int{1, 1, 2, 2, 3}
	total := 0
	for i, post := range influencePosts {
		influenceCapture(t, f, 1, post, "take-"+post)
		total += weights[i]
		influenceScore(t, f, 1, 0, i+1, 5, 4*float64(total)/9, "active")
	}
	// Character 3 belongs to the other account and defends the planet. Taking
	// back a medium post removes 8/9; repeated captures do not bank influence.
	influenceCapture(t, f, 3, "kolto_customs", "retake-customs")
	influenceScore(t, f, 3, 0, 4, 5, 28.0/9, "active")
	influenceCapture(t, f, 1, "kolto_customs", "recapture-customs")
	influenceScore(t, f, 1, 0, 5, 5, 4, "active")
	influenceWin(t, f, 1, "attack-point")
	influenceScore(t, f, 1, 1, 5, 5, 4, "active")
	influenceWin(t, f, 3, "defend-point")
	influenceWin(t, f, 3, "defend-floor")
	influenceScore(t, f, 3, 0, 5, 5, 4, "active")
}

func TestInvasionInfluenceFlowTenObjectivesShareOneThird(t *testing.T) {
	f := newInvasionFixture(t, 12, time.Hour)
	mustExec(t, f.ctx, f.s, `INSERT INTO outposts(location_id,code,name,difficulty,max_hp,guard_count,capture_experience,capture_credits)
 SELECT l.id,'manaan_ten_'||l.position,'Outpost '||l.position,
 CASE WHEN l.position<=3 THEN 'easy' WHEN l.position<=7 THEN 'medium' ELSE 'hard' END,1,1,1,1
 FROM locations l JOIN planets p ON p.id=l.planet_id WHERE p.code='manaan'`)
	influenceCapture(t, f, 1, "ten_10", "ten-hard")
	influenceScore(t, f, 1, 0, 1, 10, 0.6, "active")
	for n := 1; n < 10; n++ {
		name := fmt.Sprintf("ten_%d", n)
		influenceCapture(t, f, 1, name, name)
	}
	influenceScore(t, f, 1, 0, 10, 10, 4, "active")
}

func TestInvasionInfluenceFlowFinalFortAndReplay(t *testing.T) {
	f := influenceFixture(t, time.Hour)
	for n := range 11 {
		influenceWin(t, f, 1, fmt.Sprintf("fort-point-%d", n))
	}
	influenceCapture(t, f, 1, "platform_control", "first-easy")
	influenceScore(t, f, 1, 11, 1, 5, 4.0/9, "active")
	// 11 + 8/9 remains below 12, even though a rounded UI would say 12.
	influenceCapture(t, f, 1, "pier_watch", "second-easy")
	influenceScore(t, f, 1, 11, 2, 5, 8.0/9, "active")
	a, in := influenceInput(t, f, 1, "pump_station", "winning-hard")
	repo := db.NewOutpostRepository(f.s.pool)
	hit, err := repo.Strike(f.ctx, a, in)
	if err != nil || !hit.Captured {
		t.Fatalf("deciding fort: %+v %v", hit, err)
	}
	influenceScore(t, f, 1, 11, 3, 5, 20.0/9, "captured")
	var captured bool
	if err := f.s.pool.QueryRow(f.ctx, `SELECT captured_at IS NOT NULL FROM planet_invasions WHERE id=$1`, f.id).Scan(&captured); err != nil || !captured {
		t.Fatalf("fort did not decide invasion: %v %v", captured, err)
	}
	replay, err := repo.Strike(f.ctx, a, in)
	if err != nil || !replay.Replayed {
		t.Fatalf("deciding strike replay: %+v %v", replay, err)
	}
	in.Key = "after-terminal"
	if _, err := repo.Strike(f.ctx, a, in); !errors.Is(err, outpost.ErrUnavailable) {
		t.Fatalf("terminal stale strike: %v", err)
	}
	var rounds, receipts int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM outpost_rounds WHERE captured_at IS NOT NULL),(SELECT count(*) FROM outpost_rewards)`).Scan(&rounds, &receipts); err != nil || rounds != 3 || receipts != 3 {
		t.Fatalf("duplicate capture/reward: %d/%d %v", rounds, receipts, err)
	}
}

func TestInvasionInfluenceFlowFinalPVE(t *testing.T) {
	f := influenceFixture(t, time.Hour)
	for _, post := range influencePosts {
		influenceCapture(t, f, 1, post, "pve-take-"+post)
	}
	for n := range 7 {
		influenceWin(t, f, 1, fmt.Sprintf("pve-point-%d", n))
	}
	influenceScore(t, f, 1, 7, 5, 5, 4, "active")
	g := influenceWin(t, f, 1, "deciding-pve")
	var progress, receipts int
	var captured bool
	if err := f.s.pool.QueryRow(f.ctx, `SELECT progress,captured_at IS NOT NULL,(SELECT count(*) FROM invasion_victories WHERE invasion_id=$1) FROM planet_invasions WHERE id=$1`, f.id).Scan(&progress, &captured, &receipts); err != nil || progress != 8 || !captured || receipts != 8 {
		t.Fatalf("combined PvE settlement: %d/%v/%d %v", progress, captured, receipts, err)
	}
	if replay, err := g.cast("deciding-pve-win"); err != nil || !replay.Replayed {
		t.Fatalf("terminal PvE replay: %+v %v", replay, err)
	}
}

func TestInvasionInfluenceFlowExpiredFort(t *testing.T) {
	f := influenceFixture(t, 2*time.Second)
	influenceCapture(t, f, 1, "platform_control", "before-expiry")
	a, in := influenceInput(t, f, 1, "pump_station", "expired-fort")
	mustExec(t, f.ctx, f.s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.03) FROM planet_invasions WHERE id=$1`, f.id)
	if _, err := db.NewOutpostRepository(f.s.pool).Strike(f.ctx, a, in); !errors.Is(err, outpost.ErrUnavailable) {
		t.Fatalf("expired fort changed war: %v", err)
	}
	influenceScore(t, f, 3, 0, 1, 5, 4.0/9, "repelled")
	var captured bool
	var rounds int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT captured_at IS NOT NULL,(SELECT count(*) FROM outpost_rounds WHERE captured_at IS NOT NULL) FROM planet_invasions WHERE id=$1`, f.id).Scan(&captured, &rounds); err != nil || captured || rounds != 1 {
		t.Fatalf("expired settlement: %v/%d %v", captured, rounds, err)
	}
}

func TestInvasionInfluenceFlowFinalPVERacesFort(t *testing.T) {
	f := influenceFixture(t, time.Hour)
	for n := range 11 {
		influenceWin(t, f, 1, fmt.Sprintf("race-point-%d", n))
	}
	influenceCapture(t, f, 1, "platform_control", "race-first-fort")
	// Give the independent second account an attacking character, so the two
	// deciding actions can execute concurrently without sharing a character lock.
	mustExec(t, f.ctx, f.s, `UPDATE characters SET class_id=c.class_id,faction_id=c.faction_id FROM characters c WHERE characters.id=3 AND c.id=1`)
	a, in := influenceInput(t, f, 3, "pump_station", "race-final-fort")
	mustExec(t, f.ctx, f.s, `UPDATE characters SET global_cooldown_ready_at=NULL,mp_current=mp WHERE id=1`)
	mustExec(t, f.ctx, f.s, `UPDATE character_abilities SET ready_at=NULL WHERE character_id=1`)
	mustExec(t, f.ctx, f.s, `UPDATE npc_spawns SET respawn_at=NULL WHERE id=$1`, f.attackSpawn)
	g := f.start(t, 1, f.attackSpawn, "race-final-pve")
	start := make(chan struct{})
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	wg.Add(2)
	go func() {
		defer wg.Done()
		<-start
		_, err := g.cast("race-final-win")
		errs <- err
	}()
	go func() {
		defer wg.Done()
		<-start
		_, err := db.NewOutpostRepository(f.s.pool).Strike(f.ctx, a, in)
		if errors.Is(err, outpost.ErrUnavailable) {
			err = nil // PvE won first and correctly closed the fort.
		}
		errs <- err
	}()
	close(start)
	wg.Wait()
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	var captured, owner bool
	var rounds, rewards, victories, credits int
	err := f.s.pool.QueryRow(f.ctx, `SELECT i.captured_at IS NOT NULL,p.controlling_faction_id=i.attacker_faction_id,
 (SELECT count(*) FROM outpost_rounds WHERE captured_at IS NOT NULL),(SELECT count(*) FROM outpost_rewards),
 (SELECT count(*) FROM invasion_victories WHERE invasion_id=i.id),(SELECT count(*) FROM wallet_entries WHERE source='pve')
 FROM planet_invasions i JOIN planets p ON p.id=i.planet_id WHERE i.id=$1`, f.id).Scan(&captured, &owner, &rounds, &rewards, &victories, &credits)
	if err != nil || !captured || !owner || rounds < 1 || rounds > 2 || rewards != rounds || victories < 11 || victories > 12 || credits != 12 {
		t.Fatalf("raced settlement captured/owner/rounds/rewards/victories/credits=%v/%v/%d/%d/%d/%d: %v", captured, owner, rounds, rewards, victories, credits, err)
	}
	winMajorOrderEncounter(t, g, "race-final-win")
	if _, err := g.cast("race-final-win"); err != nil {
		t.Fatal(err)
	}
}
