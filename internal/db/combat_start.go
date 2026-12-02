package db

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/world"
)

// StartInTx reserves a shared NPC in the caller's READ COMMITTED transaction.
// The caller supplies trusted server stats and controls the transaction.
func (r *CombatRepository) StartInTx(ctx context.Context, tx pgx.Tx, actor character.Actor, in combat.StartInput, stats combat.NPCStats) (*combat.Change, error) {
	return r.startCombatInTx(ctx, tx, actor, in, stats, nil)
}

// A new executable encounter returns its resolved rules through rules. A replay
// uses the original encounter and never consults the current placement balance.
func (r *CombatRepository) startCombatInTx(ctx context.Context, tx pgx.Tx, actor character.Actor, in combat.StartInput, stats combat.NPCStats, rules *combat.Rules) (*combat.Change, error) {
	if err := combat.ValidateStart(in, stats); err != nil {
		return nil, err
	}
	if err := authenticateGameActor(ctx, tx, actor, true); err != nil {
		return nil, err
	}
	faction, locationID, err := worldCharacter(ctx, tx, actor, in.CharacterID, true)
	if err != nil {
		return nil, err
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	previous, err := scanBattle(tx.QueryRow(ctx, `SELECT `+battleColumns+` FROM battles WHERE character_id=$1 AND start_key=$2`, in.CharacterID, in.Key))
	if err == nil {
		if previous.LocationID != in.LocationID || previous.NPC.SpawnID != in.NPCSpawnID {
			return nil, combat.ErrConflict
		}
		guard, err := isOutpostSpawn(ctx, tx, previous.NPC.SpawnID)
		if err != nil {
			return nil, err
		}
		if guard {
			var stamp string
			if err := tx.QueryRow(ctx, `SELECT r.operation_key||'/'||r.round_number FROM outpost_guard_battles g JOIN outpost_rounds r ON r.id=g.round_id WHERE g.battle_id=$1`, previous.ID).Scan(&stamp); err != nil && !errors.Is(err, pgx.ErrNoRows) {
				return nil, err
			}
			if stamp != in.OutpostAssaultKey {
				return nil, combat.ErrConflict
			}
		}
		return &combat.Change{Battle: previous, Replayed: true}, nil
	}
	if !errors.Is(err, combat.ErrNotFound) {
		return nil, err
	}
	if err = craftCombatAvailable(ctx, tx, in.CharacterID); err != nil {
		return nil, err
	}
	active, err := characterInBattle(ctx, tx, in.CharacterID)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, combat.ErrInBattle
	}
	if locationID != in.LocationID {
		return nil, world.ErrPositionChanged
	}
	location, err := scanLocation(tx.QueryRow(ctx, `SELECT `+locationColumns+` FROM locations WHERE id=$1 FOR SHARE`, locationID))
	if err != nil {
		return nil, err
	}
	planet, err := worldPlanet(ctx, tx, location.PlanetID)
	if err != nil {
		return nil, err
	}
	access, err := worldAccessAt(ctx, tx, faction, *planet, nil)
	if err != nil {
		return nil, err
	}
	if !access.CanTravel {
		return nil, world.ErrAccessDenied
	}
	var npc combat.Opponent
	var placement int
	var placementCode string
	err = tx.QueryRow(ctx, `SELECT n.id,t.id,t.name,n.level,n.rank,n.code FROM npc_spawns s
 JOIN location_npcs n ON n.id=s.location_npc_id JOIN npc_templates t ON t.id=n.npc_template_id
 WHERE s.id=$1 AND n.location_id=$2 FOR SHARE OF n,t`, in.NPCSpawnID, locationID).Scan(&placement, &npc.TemplateID, &npc.Name, &npc.Level, &npc.Rank, &placementCode)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, combat.ErrNPCUnavailable
	}
	if err != nil {
		return nil, err
	}
	outpostID, err := lockOutpostForSpawn(ctx, tx, in.NPCSpawnID, placementCode)
	if err != nil {
		return nil, err
	}
	if outpostID != 0 {
		available, err := outpostSpawnAvailable(ctx, tx, in.NPCSpawnID, faction, in.OutpostAssaultKey)
		if err != nil {
			return nil, err
		}
		if !available {
			return nil, combat.ErrNPCUnavailable
		}
	}
	var lockedPlacement int
	err = tx.QueryRow(ctx, `SELECT location_npc_id FROM npc_spawns WHERE id=$1 FOR UPDATE`, in.NPCSpawnID).Scan(&lockedPlacement)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, combat.ErrNPCUnavailable
	}
	if err != nil {
		return nil, err
	}
	if lockedPlacement != placement {
		return nil, combat.ErrNPCUnavailable
	}
	// The statement after the lock sees the latest occupation and server time.
	var at time.Time
	var respawn *time.Time
	err = tx.QueryRow(ctx, `SELECT clock_timestamp(),respawn_at,
 EXISTS(SELECT 1 FROM battles WHERE npc_spawn_id=$1 AND status='active') FROM npc_spawns WHERE id=$1`, in.NPCSpawnID).Scan(&at, &respawn, &active)
	if err != nil {
		return nil, err
	}
	if active || outpostID == 0 && respawn != nil && at.Before(*respawn) {
		return nil, combat.ErrNPCUnavailable
	}
	if rules != nil {
		*rules, err = combat.RulesFor(npc.Level, npc.Rank)
		if err != nil {
			return nil, err
		}
		if err = applyPlacementCombatRules(ctx, tx, placement, rules); err != nil {
			return nil, err
		}
		stats.HP = rules.HP
	}
	resources, err := lockCharacterResources(ctx, tx, in.CharacterID)
	if err != nil {
		return nil, err
	}
	hp, _ := character.RecoverResourceWithRemainder(resources.Health.Current, resources.Health.Maximum, resources.Health.Remainder, resources.Health.UpdatedAt, at, character.HealthRecoveryPeriod)
	if hp <= 0 {
		return nil, combat.ErrDefeated
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	// Reserve the spawn/resources before sharing the planet, matching victory's
	// ownership update order and avoiding a spawn/planet deadlock. Recheck both
	// ownership and the actual start time after every potentially blocking lock.
	if _, err = tx.Exec(ctx, `SELECT id FROM planets WHERE id=$1 FOR SHARE`, location.PlanetID); err != nil {
		return nil, err
	}
	planet, err = worldPlanet(ctx, tx, location.PlanetID)
	if err != nil {
		return nil, err
	}
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp()`).Scan(&at); err != nil {
		return nil, err
	}
	access, err = worldAccessAt(ctx, tx, faction, *planet, &at)
	if err != nil {
		return nil, err
	}
	if !access.CanTravel {
		return nil, world.ErrAccessDenied
	}
	if strings.HasPrefix(placementCode, "invasion_") {
		target, err := worldInvasionTargetAt(ctx, tx, faction, &at)
		if err != nil {
			return nil, err
		}
		if placement != target {
			return nil, combat.ErrNPCUnavailable
		}
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	b, err := scanBattle(tx.QueryRow(ctx, `INSERT INTO battles(character_id,npc_spawn_id,location_id,start_key,
 npc_template_id,npc_name,npc_level,npc_rank,npc_hp,npc_hp_current,created_at)
 VALUES($1,$2,$3,$4,$5,$6,$7,$8,$9,$9,$10) RETURNING `+battleColumns,
		in.CharacterID, in.NPCSpawnID, locationID, in.Key, npc.TemplateID, npc.Name, npc.Level, npc.Rank, stats.HP, at))
	if err != nil {
		return nil, err
	}
	if outpostID != 0 {
		if err = bindOutpostGuard(ctx, tx, outpostID, b, in.OutpostAssaultKey); err != nil {
			return nil, err
		}
	}
	return &combat.Change{Battle: b}, nil
}

// Read health, experience and the entire attack cycle from the same catalog snapshot.
func applyPlacementCombatRules(ctx context.Context, tx pgx.Tx, placement int, rules *combat.Rules) error {
	rows, err := tx.Query(ctx, `SELECT COALESCE(h.max_hp, $2::integer), COALESCE(n.experience_reward, $3::integer),
 COALESCE(s.attack_code, ''), COALESCE(s.delay_ms, 0)
 FROM location_npcs n
 LEFT JOIN location_npc_health h ON h.location_npc_id=n.id
 LEFT JOIN location_npc_attack_steps s ON s.location_npc_id=n.id
 WHERE n.id=$1 ORDER BY s.position`, placement, rules.HP, rules.Experience)
	if err != nil {
		return err
	}
	var pattern []combat.Step
	var code string
	var delayMS int64
	tag, err := pgx.ForEachRow(rows, []any{&rules.HP, &rules.Experience, &code, &delayMS}, func() error {
		if code == "" {
			return nil
		}
		for _, step := range rules.Pattern {
			if step.Code == code {
				step.DelayMS = delayMS
				pattern = append(pattern, step)
				return nil
			}
		}
		return combat.ErrInvalidRules
	})
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return pgx.ErrNoRows
	}
	if len(pattern) > 0 {
		rules.Pattern = pattern
	}
	return rules.Validate()
}
