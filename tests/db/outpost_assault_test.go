package db_test

import (
	"context"
	"errors"
	"sync"
	"testing"

	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/outpost"
	"gotest/internal/world"
)

func assaultFixture(t *testing.T) (*testStorage, context.Context, character.Actor, int, int) {
	t.Helper()
	return assaultFixtureUntil(t, "1 hour")
}

func assaultFixtureUntil(t *testing.T, ends string) (*testStorage, context.Context, character.Actor, int, int) {
	t.Helper()
	s, ctx, _, actor, _ := travelFixture(t)
	planet := planetID(t, ctx, s, "manaan")
	var location, id int
	if err := s.pool.QueryRow(ctx, `SELECT min(id) FROM locations WHERE planet_id=$1`, planet).Scan(&location); err != nil {
		t.Fatal(err)
	}
	insertAccessOrder(t, ctx, s, "assault_order", planet, location, "-1 hour", ends)
	mustExec(t, ctx, s, `UPDATE characters SET location_id=$1 WHERE id=1`, location)
	if err := s.pool.QueryRow(ctx, `INSERT INTO outposts(location_id,code,name,difficulty,max_hp,guard_count,capture_experience,capture_credits) VALUES($1,'test_assault','Test assault','easy',60,2,15,5) RETURNING id`, location).Scan(&id); err != nil {
		t.Fatal(err)
	}
	return s, ctx, actor, planet, id
}

func assaultInput(t *testing.T, ctx context.Context, s *testStorage, actor character.Actor, planet, id int, key string) outpost.StrikeInput {
	t.Helper()
	catalog, err := db.NewOutpostRepository(s.pool).List(ctx, actor, 1, planet)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range catalog.Outposts {
		if target.ID == id {
			return outpost.StrikeInput{CharacterID: 1, OutpostID: id, AssaultKey: target.AssaultKey, Key: key}
		}
	}
	t.Fatal("missing outpost")
	return outpost.StrikeInput{}
}

func TestOutpostStrikeSpendsResourcesAndReplays(t *testing.T) {
	s, ctx, actor, planet, id := assaultFixture(t)
	r := db.NewOutpostRepository(s.pool)
	in := assaultInput(t, ctx, s, actor, planet, id, "first-hit")
	first, err := r.Strike(ctx, actor, in)
	if err != nil || first.Damage <= 0 || first.ReturnDamage <= 0 || first.HP != 60-first.Damage || first.Character == nil || first.Character.MPCurrent != first.Character.MP-5 {
		t.Fatalf("strike: %+v %v", first, err)
	}
	replayed, err := r.Strike(ctx, actor, in)
	if err != nil || !replayed.Replayed || replayed.Damage != first.Damage || replayed.HP != first.HP || replayed.Character.MPCurrent != first.Character.MPCurrent {
		t.Fatalf("replay: %+v %v", replayed, err)
	}
	in.Key = "too-fast"
	if _, err = r.Strike(ctx, actor, in); !errors.Is(err, outpost.ErrCooldown) {
		t.Fatalf("cooldown: %v", err)
	}
	in.Key = "first-hit"
	in.AssaultKey += "-different"
	if _, err = r.Strike(ctx, actor, in); !errors.Is(err, outpost.ErrInvalidInput) {
		t.Fatalf("changed replay: %v", err)
	}
	var count int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM outpost_strikes`).Scan(&count); err != nil || count != 1 {
		t.Fatalf("receipts: %d %v", count, err)
	}
}

func TestOutpostStrikeRejectsUnavailableActorAndTarget(t *testing.T) {
	for _, kind := range []string{"selection", "location", "expired", "friendly", "energy", "defeated", "battle"} {
		t.Run(kind, func(t *testing.T) {
			ends := "1 hour"
			if kind == "expired" {
				ends = "1 second"
			}
			s, ctx, actor, planet, id := assaultFixtureUntil(t, ends)
			in := assaultInput(t, ctx, s, actor, planet, id, "rejected")
			var want error
			switch kind {
			case "selection":
				mustExec(t, ctx, s, `UPDATE users SET character_id=2 WHERE id=1`)
				want = character.ErrSelectionChanged
			case "location":
				mustExec(t, ctx, s, `UPDATE characters SET location_id=(SELECT max(id) FROM locations WHERE planet_id=$1) WHERE id=1`, planet)
				want = world.ErrPositionChanged
			case "expired":
				mustExec(t, ctx, s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM major_orders WHERE code='assault_order'`)
				want = outpost.ErrUnavailable
			case "friendly":
				mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=1) WHERE id=$1`, planet)
				want = outpost.ErrUnavailable
			case "energy":
				mustExec(t, ctx, s, `UPDATE characters SET mp_current=0,mp_updated_at=clock_timestamp() WHERE id=1`)
				want = character.ErrInsufficientEnergy
			case "defeated":
				mustExec(t, ctx, s, `UPDATE characters SET hp_current=0,hp_updated_at=clock_timestamp() WHERE id=1`)
				want = combat.ErrDefeated
			case "battle":
				var location, spawn int
				if err := s.pool.QueryRow(ctx, `SELECT n.location_id,s.id FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE n.location_id=(SELECT location_id FROM characters WHERE id=1) ORDER BY s.id LIMIT 1`).Scan(&location, &spawn); err != nil {
					t.Fatal(err)
				}
				startBattle(t, ctx, s, actor, combat.StartInput{CharacterID: 1, LocationID: location, NPCSpawnID: spawn, Key: "busy"})
				want = combat.ErrInBattle
			}
			if _, err := db.NewOutpostRepository(s.pool).Strike(ctx, actor, in); !errors.Is(err, want) {
				t.Fatalf("rejection: %v want %v", err, want)
			}
			var count int
			if err := s.pool.QueryRow(ctx, `SELECT count(*) FROM outpost_strikes`).Scan(&count); err != nil || count != 0 {
				t.Fatalf("rejected strike wrote receipt: %d %v", count, err)
			}
		})
	}
}

func TestOutpostCaptureReplayAndStaleRound(t *testing.T) {
	s, ctx, actor, planet, id := assaultFixture(t)
	r := db.NewOutpostRepository(s.pool)
	in := assaultInput(t, ctx, s, actor, planet, id, "capture")
	mustExec(t, ctx, s, `UPDATE outposts SET max_hp=1 WHERE id=$1`, id)
	result, err := r.Strike(ctx, actor, in)
	if err != nil || !result.Captured || result.HP != 0 || result.Damage != 1 {
		t.Fatalf("capture: %+v %v", result, err)
	}
	replay, err := r.Strike(ctx, actor, in)
	if err != nil || !replay.Replayed || !replay.Captured {
		t.Fatalf("capture replay: %+v %v", replay, err)
	}
	in.Key = "stale-round"
	if _, err = r.Strike(ctx, actor, in); !errors.Is(err, outpost.ErrUnavailable) {
		t.Fatalf("stale round: %v", err)
	}
	catalog, err := r.List(ctx, actor, 1, planet)
	if err != nil {
		t.Fatal(err)
	}
	for _, target := range catalog.Outposts {
		if target.ID == id && (target.Owner == nil || target.Owner.ID != result.Character.FactionID || target.CanAttack || target.AssaultKey == in.AssaultKey) {
			t.Fatalf("captured catalog: %+v", target)
		}
	}
	var receipts int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM outpost_rewards WHERE character_id=1`).Scan(&receipts); err != nil || receipts != 1 {
		t.Fatalf("capture awards: %d %v", receipts, err)
	}
}

func TestOutpostConcurrentDuplicateIsOneStrike(t *testing.T) {
	s, ctx, actor, planet, id := assaultFixture(t)
	in := assaultInput(t, ctx, s, actor, planet, id, "same-concurrent-command")
	r := db.NewOutpostRepository(s.pool)
	var results [2]*outpost.StrikeResult
	var errs [2]error
	var wg sync.WaitGroup
	for i := range results {
		wg.Add(1)
		go func() { defer wg.Done(); results[i], errs[i] = r.Strike(ctx, actor, in) }()
	}
	wg.Wait()
	if errs[0] != nil || errs[1] != nil {
		t.Fatalf("concurrent strikes: %v", errs)
	}
	if results[0].Replayed == results[1].Replayed || results[0].HP != results[1].HP {
		t.Fatalf("concurrent receipts: %+v %+v", results[0], results[1])
	}
	var receipts, energy int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM outpost_strikes),mp-mp_current FROM characters WHERE id=1`).Scan(&receipts, &energy); err != nil || receipts != 1 || energy != 5 {
		t.Fatalf("duplicate effects: %d %d %v", receipts, energy, err)
	}
}

func TestOutpostTwoAttackersFinishTheSameRound(t *testing.T) {
	s, ctx, first, planet, id := assaultFixture(t)
	repo := db.NewOutpostRepository(s.pool)
	in := assaultInput(t, ctx, s, first, planet, id, "first-hit")
	var allyID int
	if err := s.pool.QueryRow(ctx, `INSERT INTO characters(user_id,faction_id,class_id,name,location_id)
 SELECT 2,faction_id,class_id,'Second attacker',location_id FROM characters WHERE id=$1 RETURNING id`, in.CharacterID).Scan(&allyID); err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `UPDATE users SET character_id=$1 WHERE id=2`, allyID)
	ally := repositoryActor(t, ctx, s, 2, "second-attacker")
	attackers := []struct {
		actor character.Actor
		id    int
	}{{first, in.CharacterID}, {ally, allyID}}
	for _, player := range attackers {
		in.CharacterID = player.id
		if _, err := repo.Strike(ctx, player.actor, in); err != nil {
			t.Fatal(err)
		}
	}
	mustExec(t, ctx, s, `UPDATE outpost_rounds SET hp=1 WHERE outpost_id=$1 AND captured_at IS NULL`, id)
	mustExec(t, ctx, s, `UPDATE characters SET global_cooldown_ready_at=NULL WHERE id IN ($1,$2)`, attackers[0].id, allyID)
	start := make(chan struct{})
	type outcome struct {
		characterID int
		result      *outpost.StrikeResult
		err         error
	}
	finished := make(chan outcome, len(attackers))
	for _, player := range attackers {
		command := outpost.StrikeInput{CharacterID: player.id, OutpostID: id, AssaultKey: in.AssaultKey, Key: "final-hit"}
		go func() {
			<-start
			result, err := repo.Strike(ctx, player.actor, command)
			finished <- outcome{player.id, result, err}
		}()
	}
	close(start)
	var success, rejected int
	for range attackers {
		got := <-finished
		switch {
		case got.err == nil && got.result != nil && got.result.Captured && !got.result.Replayed:
			success++
		case errors.Is(got.err, outpost.ErrUnavailable):
			rejected = got.characterID
		default:
			t.Fatalf("finishing strike: result=%+v error=%v", got.result, got.err)
		}
	}
	if more, err := repo.DeliverNextReward(ctx); err != nil || !more {
		t.Fatalf("ally reward delivery: worked=%v error=%v", more, err)
	}
	var captures, hits, rewards, spent int
	err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM outpost_rounds WHERE captured_at IS NOT NULL),
 (SELECT count(*) FROM outpost_strikes),(SELECT count(*) FROM outpost_rewards WHERE delivered_at IS NOT NULL),
 (SELECT mp-mp_current FROM characters WHERE id=$1)`, rejected).Scan(&captures, &hits, &rewards, &spent)
	if err != nil || success != 1 || captures != 1 || hits != 3 || rewards != 2 || spent != 5 {
		t.Fatalf("winning responses=%d captures=%d hits=%d delivered=%d rejected actor spent=%d error=%v", success, captures, hits, rewards, spent, err)
	}
}

func TestOutpostCatalogRequiresPresenceAndReturnsPeacefulOwner(t *testing.T) {
	s, ctx, actor, planet, id := assaultFixtureUntil(t, "1 second")
	r := db.NewOutpostRepository(s.pool)
	if _, err := r.List(ctx, actor, 1, planetID(t, ctx, s, "coruscant")); !errors.Is(err, world.ErrWrongPlanet) {
		t.Fatalf("remote catalog: %v", err)
	}
	catalog, err := r.List(ctx, actor, 1, planet)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Outposts) != 1 || catalog.Outposts[0].ID != id || !catalog.Outposts[0].CanAttack || catalog.Outposts[0].AssaultKey == "" {
		t.Fatalf("active catalog: %+v", catalog)
	}
	mustExec(t, ctx, s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM major_orders WHERE code='assault_order'`)
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=1) WHERE id=$1`, planet)
	catalog, err = r.List(ctx, actor, 1, planet)
	if err != nil {
		t.Fatal(err)
	}
	if len(catalog.Outposts) != 1 || catalog.Outposts[0].Owner == nil || catalog.Outposts[0].CanAttack || catalog.Outposts[0].AssaultKey != "" || catalog.Outposts[0].HP != 60 {
		t.Fatalf("peaceful catalog: %+v", catalog)
	}
}

func TestOutpostReplaySurvivesOperationExpiryButRejectsOtherTarget(t *testing.T) {
	s, ctx, actor, planet, id := assaultFixtureUntil(t, "1 second")
	r := db.NewOutpostRepository(s.pool)
	in := assaultInput(t, ctx, s, actor, planet, id, "original")
	first, err := r.Strike(ctx, actor, in)
	if err != nil {
		t.Fatal(err)
	}
	mustExec(t, ctx, s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM major_orders WHERE code='assault_order'`)
	replay, err := r.Strike(ctx, actor, in)
	if err != nil || !replay.Replayed || replay.HP != first.HP {
		t.Fatalf("expired replay: %+v %v", replay, err)
	}
	in.OutpostID++
	if _, err = r.Strike(ctx, actor, in); !errors.Is(err, outpost.ErrInvalidInput) {
		t.Fatalf("different target replay: %v", err)
	}
}

func TestOutpostRejectsMalformedRequestKey(t *testing.T) {
	s, ctx, actor, planet, id := assaultFixture(t)
	in := assaultInput(t, ctx, s, actor, planet, id, "bad key")
	if _, err := db.NewOutpostRepository(s.pool).Strike(ctx, actor, in); !errors.Is(err, outpost.ErrInvalidInput) {
		t.Fatalf("malformed key: %v", err)
	}
}

func TestOutpostStrikeRechecksExpiryAfterWaitingForLock(t *testing.T) {
	s, ctx, actor, planet, id := assaultFixtureUntil(t, "1 second")
	in := assaultInput(t, ctx, s, actor, planet, id, "wait-for-outpost")
	blocker, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback(ctx)
	var pid int
	if err = blocker.QueryRow(ctx, `SELECT pg_backend_pid() FROM outposts WHERE id=$1 FOR UPDATE`, id).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := db.NewOutpostRepository(s.pool).Strike(ctx, actor, in); done <- err }()
	awaitResetUserLock(t, ctx, s, pid, done)
	mustExec(t, ctx, s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.02) FROM major_orders WHERE code='assault_order'`)
	if err = blocker.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, outpost.ErrUnavailable) {
		t.Fatalf("expired waiting strike: %v", err)
	}
	var count int
	if err = s.pool.QueryRow(ctx, `SELECT count(*) FROM outpost_strikes`).Scan(&count); err != nil || count != 0 {
		t.Fatalf("expired strike receipt: %d %v", count, err)
	}
}

// A scheduled replacement can begin after target eligibility but before the
// round is created. A command must never migrate onto that new operation.
func TestOutpostStrikeDoesNotRetargetScheduledOperation(t *testing.T) {
	s, ctx, actor, planet, id := assaultFixture(t)
	in := assaultInput(t, ctx, s, actor, planet, id, "old-operation")
	var location int
	if err := s.pool.QueryRow(ctx, `SELECT location_id FROM outposts WHERE id=$1`, id).Scan(&location); err != nil {
		t.Fatal(err)
	}
	order := insertAccessOrder(t, ctx, s, "scheduled_replacement", planet, location, "1 second", "1 hour")
	blocker, err := s.pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer blocker.Rollback(ctx)
	if _, err = blocker.Exec(ctx, `LOCK TABLE item_templates IN ACCESS EXCLUSIVE MODE`); err != nil {
		t.Fatal(err)
	}
	var pid int
	if err = blocker.QueryRow(ctx, `SELECT pg_backend_pid()`).Scan(&pid); err != nil {
		t.Fatal(err)
	}
	done := make(chan error, 1)
	go func() { _, err := db.NewOutpostRepository(s.pool).Strike(ctx, actor, in); done <- err }()
	awaitResetUserLock(t, ctx, s, pid, done)
	if _, err = blocker.Exec(ctx, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM starts_at-clock_timestamp()))+0.02) FROM major_orders WHERE id=$1`, order); err != nil {
		t.Fatal(err)
	}
	if err = blocker.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	if err = <-done; !errors.Is(err, outpost.ErrUnavailable) {
		t.Fatalf("retargeted scheduled operation: %v", err)
	}
	var count, spent int
	if err = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM outpost_strikes),mp-mp_current FROM characters WHERE id=1`).Scan(&count, &spent); err != nil || count != 0 || spent != 0 {
		t.Fatalf("transition effects: %d %d %v", count, spent, err)
	}
}
