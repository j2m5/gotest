package db_test

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"gotest/internal/db"
	"gotest/internal/outpost"
)

const influenceMigration = "20261129000100_invasion_outpost_influence"

func TestInvasionInfluenceStorageLateCatalogFreezesWeights(t *testing.T) {
	f := newInvasionFixture(t, 27, time.Hour)
	installManaanOutposts(t, f.ctx, f.s)
	var total, weight int
	if err := f.s.pool.QueryRow(f.ctx, `SELECT count(*),sum(weight) FROM invasion_outpost_objectives WHERE invasion_id=$1`, f.id).Scan(&total, &weight); err != nil {
		t.Fatal(err)
	}
	if total != 5 || weight != 9 {
		t.Fatalf("catalog snapshot = %d/%d, want 5/9", total, weight)
	}
	mustExec(t, f.ctx, f.s, `UPDATE outposts SET difficulty='hard'`)
	if err := f.s.pool.QueryRow(f.ctx, `SELECT sum(weight) FROM invasion_outpost_objectives WHERE invasion_id=$1`, f.id).Scan(&weight); err != nil || weight != 9 {
		t.Fatalf("weights changed: %d %v", weight, err)
	}
	if _, err := f.s.pool.Exec(f.ctx, `UPDATE invasion_outpost_objectives SET weight=3 WHERE invasion_id=$1`, f.id); err == nil {
		t.Fatal("objective snapshot accepted mutation")
	}
}

func TestInvasionInfluenceStorageZeroObjectives(t *testing.T) {
	f := newInvasionFixture(t, 1, time.Hour)
	var combat, held, total int
	var bonus, score float64
	var reached bool
	if err := f.s.pool.QueryRow(f.ctx, `SELECT combat_progress,outpost_progress,progress,outposts_held,outposts_total,goal_reached FROM invasion_scores WHERE invasion_id=$1`, f.id).Scan(&combat, &bonus, &score, &held, &total, &reached); err != nil {
		t.Fatal(err)
	}
	if combat != 0 || bonus != 0 || score != 0 || held != 0 || total != 0 || reached {
		t.Fatalf("empty objectives score = %d/%v/%v/%d/%d", combat, bonus, score, held, total)
	}
	winMajorOrderEncounter(t, f.start(t, 1, f.attackSpawn, "influence-zero"), "influence-zero-win")
	f.outcome(t, 1, 1, true)
	if err := f.s.pool.QueryRow(f.ctx, `SELECT goal_reached FROM invasion_scores WHERE invasion_id=$1`, f.id).Scan(&reached); err != nil || !reached {
		t.Fatalf("captured goal_reached=%v: %v", reached, err)
	}
}

func TestInvasionInfluenceStorageMigrationRoundTrip(t *testing.T) {
	s, ctx := characterTestStorageBefore(t, influenceMigration)
	for _, direction := range []string{"up", "down", "up"} {
		executeMigration(t, ctx, s, influenceMigration+"."+direction+".sql")
	}
}

func TestInvasionInfluenceDowngradePreservesCampaignHistory(t *testing.T) {
	t.Run("combat-only records survive downgrade and upgrade", func(t *testing.T) {
		f := newInvasionFixture(t, 1, time.Hour)
		winMajorOrderEncounter(t, f.start(t, 1, f.attackSpawn, "combat-only"), "win")
		for _, direction := range []string{"down", "up"} {
			executeMigration(t, f.ctx, f.s, influenceMigration+"."+direction+".sql")
			f.outcome(t, 1, 1, true)
		}
	})
	t.Run("a weighted campaign retains its recorded objectives", func(t *testing.T) {
		f := influenceFixture(t, time.Hour)
		influenceCapture(t, f, 1, "platform_control", "keep-objectives")
		conn, err := f.s.pool.Acquire(f.ctx)
		if err != nil {
			t.Fatal(err)
		}
		defer conn.Release()
		_, err = conn.Exec(f.ctx, migrationSQL(t, influenceMigration+".down.sql"))
		var pg *pgconn.PgError
		if !errors.As(err, &pg) || pg.Code != "23514" {
			t.Fatalf("downgrade did not protect the campaign: %v", err)
		}
		if _, err := conn.Exec(f.ctx, `ROLLBACK`); err != nil {
			t.Fatal(err)
		}
		influenceScore(t, f, 1, 0, 1, 5, 4.0/9, "active")
	})
}

// This fixture deliberately starts before the influence migration, allowing a
// live upgrade to be tested against genuine persisted combat/capture receipts.
func influenceLegacyFixture(t *testing.T, goal int, duration time.Duration) invasionFixture {
	t.Helper()
	s, ctx := characterTestStorageBefore(t, influenceMigration)
	f := invasionFixture{s: s, ctx: ctx, location: locationAt(t, ctx, s, "manaan", 1)}
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT faction_id FROM characters WHERE id=2) WHERE code='manaan'`)
	for n := range 2 {
		var spawn int
		if err := s.pool.QueryRow(ctx, `WITH placement AS (
 INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
 SELECT $1,min(id),$2,$3,1,'normal' FROM npc_templates RETURNING id)
 INSERT INTO npc_spawns(location_npc_id,slot) SELECT id,1 FROM placement RETURNING id`, f.location, fmt.Sprintf("invasion_storage_%d", n), 100+n).Scan(&spawn); err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			f.attackSpawn = spawn
		} else {
			f.defendSpawn = spawn
		}
	}
	if err := s.pool.QueryRow(ctx, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,required_progress,starts_at,ends_at)
 SELECT 'storage_invasion','Storage invasion',l.planet_id,l.id,a.faction_id,d.faction_id,sa.location_npc_id,sd.location_npc_id,$4,clock_timestamp()-interval '1 minute',clock_timestamp()+$5::interval
 FROM locations l CROSS JOIN characters a CROSS JOIN characters d CROSS JOIN npc_spawns sa CROSS JOIN npc_spawns sd
 WHERE l.id=$1 AND a.id=1 AND d.id=2 AND sa.id=$2 AND sd.id=$3 RETURNING id`, f.location, f.attackSpawn, f.defendSpawn, goal, duration.String()).Scan(&f.id); err != nil {
		t.Fatal(err)
	}
	return f
}

func influenceStorageCapture(t *testing.T, f invasionFixture, target, characterID int, key string) {
	t.Helper()
	mustExec(t, f.ctx, f.s, `UPDATE users SET character_id=$1 WHERE id=1`, characterID)
	mustExec(t, f.ctx, f.s, `UPDATE characters SET location_id=(SELECT location_id FROM outposts WHERE id=$2),global_cooldown_ready_at=NULL,mp_current=mp,hp_current=hp WHERE id=$1`, characterID, target)
	actor := repositoryActor(t, f.ctx, f.s, 1, key)
	var assault string
	if err := f.s.pool.QueryRow(f.ctx, `SELECT assault_key FROM outpost_fronts WHERE outpost_id=$1`, target).Scan(&assault); err != nil {
		t.Fatal(err)
	}
	result, err := db.NewOutpostRepository(f.s.pool).Strike(f.ctx, actor, outpost.StrikeInput{CharacterID: characterID, OutpostID: target, AssaultKey: assault, Key: key})
	if err != nil || !result.Captured {
		t.Fatalf("capture: %+v %v", result, err)
	}
}

func TestInvasionInfluenceStorageLiveUpgradeSettlesDurableHoldings(t *testing.T) {
	f := influenceLegacyFixture(t, 3, time.Hour)
	var target int
	if err := f.s.pool.QueryRow(f.ctx, `INSERT INTO outposts(location_id,code,name,difficulty,max_hp,guard_count,capture_experience,capture_credits)
 VALUES($1,'storage_post','Storage post','hard',1,1,1,1) RETURNING id`, f.location).Scan(&target); err != nil {
		t.Fatal(err)
	}
	influenceStorageCapture(t, f, target, 1, "legacy-hold")
	for n := 0; n < 2; n++ {
		mustExec(t, f.ctx, f.s, `UPDATE characters SET global_cooldown_ready_at=NULL WHERE id=1; UPDATE character_abilities SET ready_at=NULL WHERE character_id=1; UPDATE npc_spawns SET respawn_at=NULL`)
		key := fmt.Sprintf("legacy-battle-%d", n)
		winMajorOrderEncounter(t, f.start(t, 1, f.attackSpawn, key), key+"-win")
	}
	f.outcome(t, 2, 2, false)
	executeMigration(t, f.ctx, f.s, influenceMigration+".up.sql")
	f.outcome(t, 2, 2, true)
	var score, bonus float64
	if err := f.s.pool.QueryRow(f.ctx, `SELECT progress,outpost_progress FROM invasion_scores WHERE invasion_id=$1`, f.id).Scan(&score, &bonus); err != nil || score != 3 || bonus != 1 {
		t.Fatalf("upgraded score %v/%v: %v", score, bonus, err)
	}
}

func TestInvasionInfluenceStorageLegacyExpiredDoesNotGainBonus(t *testing.T) {
	f := influenceLegacyFixture(t, 3, 2*time.Second)
	var target int
	if err := f.s.pool.QueryRow(f.ctx, `INSERT INTO outposts(location_id,code,name,difficulty,max_hp,guard_count,capture_experience,capture_credits)
 VALUES($1,'expired_post','Expired post','hard',1,1,1,1) RETURNING id`, f.location).Scan(&target); err != nil {
		t.Fatal(err)
	}
	influenceStorageCapture(t, f, target, 1, "legacy-expired-hold")
	mustExec(t, f.ctx, f.s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.01) FROM planet_invasions WHERE id=$1`, f.id)
	executeMigration(t, f.ctx, f.s, influenceMigration+".up.sql")
	var total int
	var score float64
	if err := f.s.pool.QueryRow(f.ctx, `SELECT outposts_total,progress FROM invasion_scores WHERE invasion_id=$1`, f.id).Scan(&total, &score); err != nil || total != 0 || score != 0 {
		t.Fatalf("history changed: %d/%v %v", total, score, err)
	}
}

func TestInvasionInfluenceStorageScheduledResetPreservesArchivedScore(t *testing.T) {
	f := newInvasionFixture(t, 27, 3*time.Second)
	target := installManaanOutposts(t, f.ctx, f.s)
	mustExec(t, f.ctx, f.s, `UPDATE outposts SET max_hp=1 WHERE id=$1`, target)
	influenceStorageCapture(t, f, target, 1, "archive-weight")
	var next int
	if err := f.s.pool.QueryRow(f.ctx, `INSERT INTO planet_invasions(code,title,planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,required_progress,starts_at,ends_at)
 SELECT 'storage_scheduled','Scheduled',planet_id,location_id,attacker_faction_id,defender_faction_id,attacker_target_id,defender_target_id,27,ends_at,ends_at+interval '1 hour'
 FROM planet_invasions WHERE id=$1 RETURNING id`, f.id).Scan(&next); err != nil {
		t.Fatal(err)
	}
	mustExec(t, f.ctx, f.s, `UPDATE outposts SET difficulty='hard'`)
	mustExec(t, f.ctx, f.s, `SELECT pg_sleep(GREATEST(0,extract(epoch FROM ends_at-clock_timestamp()))+0.01) FROM planet_invasions WHERE id=$1`, f.id)
	for _, tc := range []struct {
		id, held int
		score    float64
	}{{f.id, 1, 1}, {next, 0, 0}} {
		var held, total, weight int
		var score float64
		if err := f.s.pool.QueryRow(f.ctx, `SELECT outposts_held,outposts_total,progress,(SELECT sum(weight) FROM invasion_outpost_objectives WHERE invasion_id=s.invasion_id)
 FROM invasion_scores s WHERE invasion_id=$1`, tc.id).Scan(&held, &total, &score, &weight); err != nil || held != tc.held || total != 5 || score != tc.score || weight != 9 {
			t.Fatalf("archived/scheduled %d score = %d/%d/%v/%d: %v", tc.id, held, total, score, weight, err)
		}
	}
	if _, err := f.s.pool.Exec(f.ctx, `UPDATE outpost_rounds SET captured_by_faction_id=owner_faction_id WHERE operation_key='invasion:'||$1::integer AND captured_at IS NOT NULL`, f.id); err == nil {
		t.Fatal("archived capture changed")
	}
}

func TestInvasionInfluenceStorageRejectsInventedCapture(t *testing.T) {
	f := newInvasionFixture(t, 3, time.Hour)
	target := installManaanOutposts(t, f.ctx, f.s)
	var round int64
	if err := f.s.pool.QueryRow(f.ctx, `INSERT INTO outpost_rounds(outpost_id,operation_key,round_number,owner_faction_id,hp)
 SELECT outpost_id,operation_key,round_number,owner_faction_id,hp FROM outpost_fronts WHERE outpost_id=$1 RETURNING id`, target).Scan(&round); err != nil {
		t.Fatal(err)
	}
	if _, err := f.s.pool.Exec(f.ctx, `UPDATE outpost_rounds SET hp=0,captured_at=clock_timestamp(),captured_by_faction_id=(SELECT attacker_faction_id FROM planet_invasions WHERE id=$2) WHERE id=$1`, round, f.id); err == nil {
		t.Fatal("capture without final-strike evidence accepted")
	}
	if _, err := f.s.pool.Exec(f.ctx, `UPDATE planet_invasions SET captured_at=clock_timestamp() WHERE id=$1`, f.id); err == nil {
		t.Fatal("capture without weighted score accepted")
	}
}
