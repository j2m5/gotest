package db_test

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gotest/internal/combat"
	"gotest/internal/db"
	"gotest/internal/world"
)

func TestInvasionMigrationDoesNotIssueCampaigns(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	var count int
	if err := s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM planet_invasions)+(SELECT count(*) FROM invasion_victories)`).Scan(&count); err != nil {
		t.Fatal(err)
	}
	if count != 0 {
		t.Fatalf("migration issued campaign history: %d", count)
	}
}

type invasionFixture struct {
	s                                      *testStorage
	ctx                                    context.Context
	id, location, attackSpawn, defendSpawn int
}

func newInvasionFixture(t *testing.T, goal int, deadline time.Duration) invasionFixture {
	t.Helper()
	s, ctx := characterTestStorage(t, true)
	f := invasionFixture{s: s, ctx: ctx, location: locationAt(t, ctx, s, "manaan", 1)}
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=2) WHERE code='manaan';
 INSERT INTO npc_templates(code,name,kind) VALUES ('invasion_test_defender','Defender','humanoid'),('invasion_test_attacker','Attacker','humanoid')`)
	for i, code := range []string{"invasion_test_defender", "invasion_test_attacker"} {
		var spawn int
		if err := s.pool.QueryRow(ctx, `WITH n AS (INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT $1,id,code,$3,1,'normal' FROM npc_templates WHERE code=$2 RETURNING id)
 INSERT INTO npc_spawns(location_npc_id,slot) SELECT id,1 FROM n RETURNING id`, f.location, code, 100+i).Scan(&spawn); err != nil {
			t.Fatal(err)
		}
		if i == 0 {
			f.attackSpawn = spawn
		} else {
			f.defendSpawn = spawn
		}
	}
	if err := s.pool.QueryRow(ctx, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,required_progress,starts_at,ends_at)
 SELECT 'test_invasion','Test invasion',l.planet_id,l.id,a.faction_id,d.faction_id,sa.location_npc_id,sd.location_npc_id,$4,clock_timestamp()-interval '1 minute',clock_timestamp()+$5::interval
 FROM locations l CROSS JOIN characters a CROSS JOIN characters d CROSS JOIN npc_spawns sa CROSS JOIN npc_spawns sd
 WHERE l.id=$1 AND a.id=1 AND d.id=2 AND sa.id=$2 AND sd.id=$3 RETURNING id`, f.location, f.attackSpawn, f.defendSpawn, goal, deadline.String()).Scan(&f.id); err != nil {
		t.Fatal(err)
	}
	return f
}

func (f invasionFixture) start(t *testing.T, characterID, spawn int, key string) executionFixture {
	t.Helper()
	mustExec(t, f.ctx, f.s, `UPDATE characters SET location_id=$2 WHERE id=$1`, characterID, f.location)
	var user int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT user_id FROM characters WHERE id=$1`, characterID).Scan(&user); err != nil {
		t.Fatal(err)
	}
	a := repositoryActor(t, f.ctx, f.s, user, key)
	if _, err := db.NewCharacterRepository(f.s.pool).SetActive(f.ctx, a, &characterID); err != nil {
		t.Fatal(err)
	}
	mustExec(t, f.ctx, f.s, `INSERT INTO character_abilities(character_id,ability_id) SELECT $1,a.ability_id FROM characters c JOIN class_abilities a ON a.class_id=c.class_id WHERE c.id=$1 ON CONFLICT DO NOTHING`, characterID)
	g := executionFixture{s: f.s, ctx: f.ctx, actor: a, r: seededCombatRepository(f.s.pool, ordinaryCombatSeed), in: combat.StartInput{CharacterID: characterID, LocationID: f.location, NPCSpawnID: spawn, Key: key}}
	g.abilityID = basicAbilityID(t, f.ctx, f.s, characterID)
	mustExec(t, f.ctx, f.s, `UPDATE abilities SET damage=10000 WHERE id=$1`, g.abilityID)
	started, err := g.r.Start(f.ctx, a, g.in)
	if err != nil {
		t.Fatal(err)
	}
	g.battle = started.Battle
	return g
}

func (f invasionFixture) outcome(t *testing.T, receipts, progress int, captured bool) {
	t.Helper()
	var n, p int
	var c, owner bool
	err := f.s.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM invasion_victories WHERE invasion_id=i.id),i.progress,i.captured_at IS NOT NULL,p.controlling_faction_id=CASE WHEN i.captured_at IS NULL THEN i.defender_faction_id ELSE i.attacker_faction_id END FROM planet_invasions i JOIN planets p ON p.id=i.planet_id WHERE i.id=$1`, f.id).Scan(&n, &p, &c, &owner)
	if err != nil || n != receipts || p != progress || c != captured || !owner {
		t.Fatalf("invasion receipts/progress/captured/owner=%d/%d/%v/%v want %d/%d/%v/true: %v", n, p, c, owner, receipts, progress, captured, err)
	}
}

func TestInvasionTugCaptureAndDurableReplay(t *testing.T) {
	f := newInvasionFixture(t, 1, time.Hour)
	g := f.start(t, 1, f.attackSpawn, "invasion-capture")
	winMajorOrderEncounter(t, g, "capture-win")
	f.outcome(t, 1, 1, true)
	worlds := db.NewWorldRepository(f.s.pool)
	nav, err := worlds.Navigation(f.ctx, g.actor, 1)
	if err != nil || nav.Invasion == nil || nav.Invasion.Status != "captured" || nav.Invasion.Progress != 1 || nav.ReturnRequired {
		t.Fatalf("attacker capture navigation: %+v %v", nav, err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE characters SET location_id=$1 WHERE id=3`, f.location)
	defenderActor := repositoryActor(t, f.ctx, f.s, 2, "captured-defender")
	defenderID := 3
	if _, err := db.NewCharacterRepository(f.s.pool).SetActive(f.ctx, defenderActor, &defenderID); err != nil {
		t.Fatal(err)
	}
	nav, err = worlds.Navigation(f.ctx, defenderActor, 3)
	if err != nil || nav.Invasion == nil || nav.Invasion.Status != "captured" || !nav.ReturnRequired {
		t.Fatalf("defender capture navigation: %+v %v", nav, err)
	}
	returned, err := worlds.Travel(f.ctx, defenderActor, world.TravelInput{CharacterID: 3, FromLocationID: f.location, PlanetID: nav.Position.Planet.ID})
	if err != nil || !returned.ReturnedHome || returned.Position.Planet.Code != "coruscant" {
		t.Fatalf("defender home reconciliation: %+v %v", returned, err)
	}
	g.r = db.NewCombatRepository(f.s.pool)
	r, err := g.cast("capture-win")
	if err != nil || !r.Replayed {
		t.Fatalf("replay: %+v %v", r, err)
	}
	f.outcome(t, 1, 1, true)
	for _, q := range []string{`UPDATE planet_invasions SET progress=0 WHERE id=$1`, `UPDATE planet_invasions SET captured_at=NULL WHERE id=$1`, `DELETE FROM invasion_victories WHERE invasion_id=$1`} {
		_, err := f.s.pool.Exec(f.ctx, q, f.id)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "23514" {
			t.Fatalf("history mutation allowed: %s: %v", q, err)
		}
	}
}

func TestInvasionDefenseAtZeroDoesNotBank(t *testing.T) {
	f := newInvasionFixture(t, 2, time.Hour)
	d := f.start(t, 2, f.defendSpawn, "defend-zero")
	winMajorOrderEncounter(t, d, "defend-win")
	f.outcome(t, 1, 0, false)
	a := f.start(t, 1, f.attackSpawn, "attack-after-zero")
	winMajorOrderEncounter(t, a, "attack-win")
	f.outcome(t, 2, 1, false)
	var faction, sequence, progress int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT faction_id,sequence,progress_after FROM invasion_victories WHERE battle_id=$1`, d.battle.ID).Scan(&faction, &sequence, &progress); err != nil {
		t.Fatal(err)
	}
	var defenderFaction int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT defender_faction_id FROM planet_invasions WHERE id=$1`, f.id).Scan(&defenderFaction); err != nil {
		t.Fatal(err)
	}
	if faction != defenderFaction || sequence != 1 || progress != 0 {
		t.Fatalf("defender ledger was not trusted: %d/%d/%d", faction, sequence, progress)
	}
}

func TestInvasionLateWinKeepsNormalRewards(t *testing.T) {
	f := newInvasionFixture(t, 1, 500*time.Millisecond)
	g := f.start(t, 1, f.attackSpawn, "late-invasion")
	mustExec(t, f.ctx, f.s, `SELECT pg_sleep(GREATEST(0,EXTRACT(EPOCH FROM ends_at-clock_timestamp())+0.01)) FROM planet_invasions WHERE id=$1`, f.id)
	winMajorOrderEncounter(t, g, "late-win")
	f.outcome(t, 0, 0, false)
}

func TestInvasionConcurrentAttackAndDefenseSerialize(t *testing.T) {
	f := newInvasionFixture(t, 3, time.Hour)
	a := f.start(t, 1, f.attackSpawn, "concurrent-attack")
	d := f.start(t, 3, f.defendSpawn, "concurrent-defense")
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, g := range []executionFixture{a, d} {
		wg.Add(1)
		go func(g executionFixture) { defer wg.Done(); _, err := g.cast("concurrent-win"); errs <- err }(g)
	}
	wg.Wait()
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	var progress int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT progress FROM planet_invasions WHERE id=$1`, f.id).Scan(&progress); err != nil {
		t.Fatal(err)
	}
	if progress != 0 && progress != 1 {
		t.Fatalf("lost serialized tug result: %d", progress)
	}
	f.outcome(t, 2, progress, false)
}

func TestInvasionTermsAndTargetIdentityAreImmutable(t *testing.T) {
	f := newInvasionFixture(t, 2, time.Hour)
	for _, q := range []string{`UPDATE planet_invasions SET required_progress=3 WHERE id=$1`, `UPDATE planet_invasions SET ends_at=ends_at+interval '1 hour' WHERE id=$1`, `UPDATE planet_invasions SET progress=1 WHERE id=$1`, `DELETE FROM planet_invasions WHERE id=$1`, `UPDATE location_npcs SET npc_template_id=(SELECT min(id) FROM npc_templates) WHERE id=(SELECT attacker_target_id FROM planet_invasions WHERE id=$1)`} {
		_, err := f.s.pool.Exec(f.ctx, q, f.id)
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "23514" {
			t.Fatalf("invalid invasion mutation allowed: %s: %v", q, err)
		}
	}
	var snapshot *int
	g := f.start(t, 1, f.attackSpawn, "snapshot-invasion")
	if err := f.s.pool.QueryRow(f.ctx, `SELECT invasion_target_id FROM battles WHERE id=$1`, g.battle.ID).Scan(&snapshot); err != nil || snapshot == nil {
		t.Fatalf("missing trusted target snapshot: %v", err)
	}
	_, err := f.s.pool.Exec(f.ctx, `UPDATE battles SET invasion_target_id=NULL WHERE id=$1`, g.battle.ID)
	var pg *pgconn.PgError
	if !errors.As(err, &pg) || pg.Code != "23514" {
		t.Fatalf("battle identity mutated: %v", err)
	}
}

func TestInvasionOrdinaryNPCDoesNotCount(t *testing.T) {
	f := newInvasionFixture(t, 2, time.Hour)
	var spawn int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT s.id FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id WHERE n.location_id=$1 AND n.code !~ '^invasion_' ORDER BY s.id LIMIT 1`, f.location).Scan(&spawn); err != nil {
		t.Fatal(err)
	}
	g := f.start(t, 1, spawn, "ordinary-invasion")
	winMajorOrderEncounter(t, g, "ordinary-win")
	f.outcome(t, 0, 0, false)
}

func TestInvasionChangedOwnerDoesNotCountAndRewardsStillApply(t *testing.T) {
	f := newInvasionFixture(t, 1, time.Hour)
	g := f.start(t, 1, f.attackSpawn, "owner-changed")
	mustExec(t, f.ctx, f.s, `UPDATE planets SET controlling_faction_id=(SELECT attacker_faction_id FROM planet_invasions WHERE id=$1) WHERE id=(SELECT planet_id FROM planet_invasions WHERE id=$1)`, f.id)
	winMajorOrderEncounter(t, g, "owner-changed-win")
	var n, p int
	var captured bool
	if err := f.s.pool.QueryRow(f.ctx, `SELECT (SELECT count(*) FROM invasion_victories WHERE invasion_id=i.id),progress,captured_at IS NOT NULL FROM planet_invasions i WHERE id=$1`, f.id).Scan(&n, &p, &captured); err != nil {
		t.Fatal(err)
	}
	if n != 0 || p != 0 || captured {
		t.Fatalf("unrelated occupation granted capture: %d/%d/%v", n, p, captured)
	}
}

func TestInvasionFailureAfterCreditRollsBackAndRetryCaptures(t *testing.T) {
	f := newInvasionFixture(t, 1, time.Hour)
	g := f.start(t, 1, f.attackSpawn, "rollback-invasion")
	mustExec(t, f.ctx, f.s, `CREATE FUNCTION reject_test_invasion_command() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'injected persistence failure'; END $$;
 CREATE TRIGGER reject_test_invasion_command BEFORE INSERT ON battle_commands FOR EACH ROW EXECUTE FUNCTION reject_test_invasion_command()`)
	if _, err := g.cast("retry-capture"); err == nil {
		t.Fatal("injected persistence failure did not happen")
	}
	f.outcome(t, 0, 0, false)
	if g.view(t).Battle.Status != combat.Active {
		t.Fatal("failed command committed victory")
	}
	mustExec(t, f.ctx, f.s, `DROP TRIGGER reject_test_invasion_command ON battle_commands; DROP FUNCTION reject_test_invasion_command()`)
	winMajorOrderEncounter(t, g, "retry-capture")
	f.outcome(t, 1, 1, true)
}

func TestInvasionSpawnDriftCannotReassignStartedEncounter(t *testing.T) {
	f := newInvasionFixture(t, 1, time.Hour)
	g := f.start(t, 1, f.attackSpawn, "drift-invasion")
	mustExec(t, f.ctx, f.s, `UPDATE npc_spawns SET location_npc_id=(SELECT id FROM location_npcs WHERE location_id=$2 AND code !~ '^invasion_' ORDER BY id LIMIT 1),slot=100 WHERE id=$1`, f.attackSpawn, f.location)
	winMajorOrderEncounter(t, g, "drift-win")
	f.outcome(t, 1, 1, true)
}

func TestInvasionConcurrentFinalAttacksCannotOvercapture(t *testing.T) {
	f := newInvasionFixture(t, 1, time.Hour)
	mustExec(t, f.ctx, f.s, `UPDATE characters SET class_id=c.id,faction_id=c.faction_id FROM classes c WHERE characters.id=3 AND c.code='sith_warrior'`)
	var spawn int
	if err := f.s.pool.QueryRow(f.ctx, `INSERT INTO npc_spawns(location_npc_id,slot) SELECT location_npc_id,2 FROM npc_spawns WHERE id=$1 RETURNING id`, f.attackSpawn).Scan(&spawn); err != nil {
		t.Fatal(err)
	}
	a := f.start(t, 1, f.attackSpawn, "final-attack-one")
	b := f.start(t, 3, spawn, "final-attack-two")
	var wg sync.WaitGroup
	errs := make(chan error, 2)
	for _, g := range []executionFixture{a, b} {
		wg.Add(1)
		go func(g executionFixture) {
			defer wg.Done()
			r, err := g.cast("final-win")
			if err == nil && r.Battle.Status != combat.Won {
				err = errors.New("final attack did not win")
			}
			errs <- err
		}(g)
	}
	wg.Wait()
	for range 2 {
		if err := <-errs; err != nil {
			t.Fatal(err)
		}
	}
	f.outcome(t, 1, 1, true)
	// Both contenders still receive the ordinary rewards, including the battle
	// which waited behind capture and no longer qualified for invasion progress.
	winMajorOrderEncounter(t, a, "final-win")
	winMajorOrderEncounter(t, b, "final-win")
}

func TestInvasionLegacyBattleCannotBecomeMissionCredit(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, outpostMigration)
	location := locationAt(t, ctx, s, "manaan", 1)
	issueVictoryOrder(t, s, ctx, "historical_entry", 1, location, 99, time.Now().Add(-time.Minute), time.Now().Add(time.Hour))
	g := majorOrderEncounter(t, s, ctx, 1, location, 0, "legacy-before-invasion")
	// Downgrade is safe before any campaign exists. The real executable battle
	// remains in storage and becomes a historical encounter at the next upgrade.
	executeMigration(t, ctx, s, "20261125000100_planet_invasions.down.sql")
	mustExec(t, ctx, s, `UPDATE location_npcs SET code='invasion_historical_enemy' WHERE id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1)`, g.in.NPCSpawnID)
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=2) WHERE code='manaan'`)
	executeMigration(t, ctx, s, "20261125000100_planet_invasions.up.sql")
	var target int
	if err := s.pool.QueryRow(ctx, `INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT location_id,npc_template_id,'invasion_new_enemy',100,level,rank FROM location_npcs WHERE id=(SELECT location_npc_id FROM npc_spawns WHERE id=$1) RETURNING id`, g.in.NPCSpawnID).Scan(&target); err != nil {
		t.Fatal(err)
	}
	var id int
	if err := s.pool.QueryRow(ctx, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,required_progress,starts_at,ends_at)
 SELECT 'legacy_campaign','Legacy test',l.planet_id,l.id,a.faction_id,d.faction_id,sp.location_npc_id,$3,1,clock_timestamp()-interval '1 minute',clock_timestamp()+interval '1 hour'
 FROM locations l CROSS JOIN characters a CROSS JOIN characters d CROSS JOIN npc_spawns sp WHERE l.id=$1 AND sp.id=$2 AND a.id=1 AND d.id=2 RETURNING id`, location, g.in.NPCSpawnID, target).Scan(&id); err != nil {
		t.Fatal(err)
	}
	var snapshot *int
	if err := s.pool.QueryRow(ctx, `SELECT invasion_target_id FROM battles WHERE id=$1`, g.battle.ID).Scan(&snapshot); err != nil || snapshot != nil {
		t.Fatalf("legacy battle was backfilled: %v %v", snapshot, err)
	}
	winMajorOrderEncounter(t, g, "legacy-normal-win")
	invasionFixture{s: s, ctx: ctx, id: id}.outcome(t, 0, 0, false)
}

func TestInvasionLaterCampaignPreservesOldCaptureReceipt(t *testing.T) {
	f := newInvasionFixture(t, 1, time.Hour)
	g := f.start(t, 1, f.attackSpawn, "old-campaign")
	winMajorOrderEncounter(t, g, "old-capture")
	var next int
	if err := f.s.pool.QueryRow(f.ctx, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,required_progress,starts_at,ends_at)
 SELECT 'later_campaign','Next campaign',planet_id,location_id,defender_faction_id,attacker_faction_id,defender_target_id,attacker_target_id,2,clock_timestamp(),clock_timestamp()+interval '1 hour'
 FROM planet_invasions WHERE id=$1 RETURNING id`, f.id).Scan(&next); err != nil {
		t.Fatal(err)
	}
	f.outcome(t, 1, 1, true)
	invasionFixture{s: f.s, ctx: f.ctx, id: next}.outcome(t, 0, 0, false)
	if _, err := g.cast("old-capture"); err != nil {
		t.Fatal(err)
	}
	f.outcome(t, 1, 1, true)
}
