package db_test

import (
	"path/filepath"
	"testing"
	"time"

	"gotest/internal/seed"
)

func TestManaanInvasionIssuance(t *testing.T) {
	s, ctx := characterTestStorage(t, true)
	issuer := filepath.Join("..", "..", "operations", "republic-manaan")
	count := func(query string) int {
		t.Helper()
		var n int
		if err := s.pool.QueryRow(ctx, query).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	const invasionCount = `SELECT count(*) FROM planet_invasions`
	const targetCount = `SELECT count(*) FROM location_npcs WHERE starts_with(code, 'invasion_')`
	if count(invasionCount) != 0 || count(targetCount) != 0 {
		t.Fatal("ordinary catalog seeds started an invasion or deployed its troops")
	}
	if _, err := seed.Run(ctx, s.pool, issuer); err == nil {
		t.Fatal("invasion issued on neutral Manaan")
	}
	if count(invasionCount) != 0 || count(targetCount) != 0 {
		t.Fatal("rejected issuance left operational data")
	}
	mustExec(t, ctx, s, `UPDATE planets SET controlling_faction_id=(SELECT id FROM factions WHERE code='sith_empire') WHERE code='manaan'`)
	results := make(chan error, 2)
	for range 2 {
		go func() {
			_, err := seed.Run(ctx, s.pool, issuer)
			results <- err
		}()
	}
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	var attack, defense, planet, location, garrison, landing string
	var goal, progress, slots int
	var start, end time.Time
	err := s.pool.QueryRow(ctx, `SELECT a.code,d.code,p.code,l.code,at.name,dt.name,i.required_progress,i.progress,i.starts_at,i.ends_at,
		(SELECT count(*) FROM npc_spawns WHERE location_npc_id IN (atp.id,dtp.id))
		FROM planet_invasions i JOIN factions a ON a.id=i.attacker_faction_id JOIN factions d ON d.id=i.defender_faction_id
		JOIN planets p ON p.id=i.planet_id AND p.controlling_faction_id=d.id JOIN locations l ON l.id=i.location_id
		JOIN location_npcs atp ON atp.id=i.attacker_target_id AND atp.location_id=l.id AND atp.rank='normal' AND atp.level=1
		JOIN location_npcs dtp ON dtp.id=i.defender_target_id AND dtp.location_id=l.id AND dtp.rank='normal' AND dtp.level=1
		JOIN npc_templates at ON at.id=atp.npc_template_id JOIN npc_templates dt ON dt.id=dtp.npc_template_id
		WHERE i.code='republic_manaan_counteroffensive' AND i.captured_at IS NULL AND p.core_faction_id IS NULL`).
		Scan(&attack, &defense, &planet, &location, &garrison, &landing, &goal, &progress, &start, &end, &slots)
	if err != nil {
		t.Fatal(err)
	}
	if attack != "galactic_republic" || defense != "sith_empire" || planet != "manaan" || location != "outer_platform_landing" ||
		garrison != "Боец имперского гарнизона" || landing != "Республиканский десантник" ||
		goal != 12 || progress != 0 || end.Sub(start) != 7*24*time.Hour || slots != 4 {
		t.Fatalf("unexpected invasion: %s/%s %s/%s %s/%s %d/%d %s, %d spawns", attack, defense, planet, location, garrison, landing, progress, goal, end.Sub(start), slots)
	}
	if _, err := seed.Run(ctx, s.pool, issuer); err != nil {
		t.Fatal(err)
	}
	var same bool
	if err := s.pool.QueryRow(ctx, `SELECT count(*)=1 AND bool_and(starts_at=$1 AND ends_at=$2) FROM planet_invasions`, start, end).Scan(&same); err != nil || !same || count(targetCount) != 2 {
		t.Fatalf("reissuance changed schedule or deployments: %v", err)
	}
}
