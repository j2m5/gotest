package db

import (
	"context"
	"errors"
	"regexp"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/ability"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/outpost"
	"gotest/internal/world"
)

type OutpostRepository struct{ pool *pgxpool.Pool }

var outpostRequestKey = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9:._/-]{0,127}$`)

func NewOutpostRepository(pool *pgxpool.Pool) *OutpostRepository {
	return &OutpostRepository{pool: pool}
}

func (r *OutpostRepository) List(ctx context.Context, actor character.Actor, characterID, planetID int) (*outpost.Catalog, error) {
	tx, err := gameReadTransaction(ctx, r.pool, actor, characterID)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	faction, location, err := worldCharacter(ctx, tx, actor, characterID, false)
	if err != nil {
		return nil, err
	}
	var currentPlanet int
	if err = tx.QueryRow(ctx, `SELECT planet_id FROM locations WHERE id=$1`, location).Scan(&currentPlanet); err != nil {
		return nil, err
	}
	if currentPlanet != planetID {
		return nil, world.ErrWrongPlanet
	}
	planet, err := worldPlanet(ctx, tx, planetID)
	if err != nil {
		return nil, err
	}
	access, err := worldAccessAt(ctx, tx, faction, *planet, nil)
	if err != nil {
		return nil, err
	}
	active, err := characterInBattle(ctx, tx, characterID)
	if err != nil {
		return nil, err
	}
	c, err := scanCharacter(tx.QueryRow(ctx, `SELECT `+characterColumns+` FROM characters WHERE id=$1`, characterID))
	if err != nil {
		return nil, err
	}
	rows, err := tx.Query(ctx, `SELECT o.id,o.location_id,o.name,o.difficulty,o.max_hp,o.guard_count,o.capture_experience,o.capture_credits,
 f.hp,f.guards_left,COALESCE(f.assault_key,''),owner.id,owner.code,owner.name,
 COALESCE($2 IN (f.attacker_faction_id,f.defender_faction_id),false)
 FROM outposts o JOIN outpost_fronts f ON f.outpost_id=o.id LEFT JOIN factions owner ON owner.id=f.owner_faction_id
 WHERE f.planet_id=$1 ORDER BY o.location_id,o.id`, planetID, faction)
	if err != nil {
		return nil, err
	}
	result := &outpost.Catalog{PlanetID: planetID, Outposts: []outpost.Outpost{}}
	for rows.Next() {
		var target outpost.Outpost
		var ownerID *int
		var code, name *string
		var participant bool
		if err = rows.Scan(&target.ID, &target.LocationID, &target.Name, &target.Difficulty, &target.MaxHP, &target.GuardCount, &target.CaptureExperience, &target.CaptureCredits,
			&target.HP, &target.GuardsLeft, &target.AssaultKey, &ownerID, &code, &name, &participant); err != nil {
			rows.Close()
			return nil, err
		}
		if ownerID != nil {
			target.Owner = &world.Faction{ID: *ownerID, Code: *code, Name: *name}
		}
		target.CanAttack = participant && access.CanTravel && !active && c.HPCurrent > 0 && c.MPCurrent >= 5 && target.LocationID == location && target.AssaultKey != "" && (ownerID == nil || *ownerID != faction)
		result.Outposts = append(result.Outposts, target)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}

// ensureOutpostRound is shared with guard encounters. The caller holds the
// character, planet and outpost locks and has revalidated the active operation.
func ensureOutpostRound(ctx context.Context, tx pgx.Tx, outpostID int, assaultKey string) (int64, error) {
	var id int64
	err := tx.QueryRow(ctx, `INSERT INTO outpost_rounds(outpost_id,operation_key,round_number,owner_faction_id,hp)
 SELECT outpost_id,operation_key,round_number,owner_faction_id,hp FROM outpost_fronts WHERE outpost_id=$1 AND operation_key IS NOT NULL AND assault_key=$2
 ON CONFLICT(outpost_id,operation_key,round_number) DO UPDATE SET outpost_id=EXCLUDED.outpost_id RETURNING id`, outpostID, assaultKey).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return 0, outpost.ErrUnavailable
	}
	return id, err
}

func (r *OutpostRepository) Strike(ctx context.Context, actor character.Actor, in outpost.StrikeInput) (*outpost.StrikeResult, error) {
	if in.CharacterID <= 0 || int64(in.CharacterID) > 1<<31-1 || in.OutpostID <= 0 || int64(in.OutpostID) > 1<<31-1 || !outpostRequestKey.MatchString(in.Key) || strings.TrimSpace(in.AssaultKey) == "" || len(in.AssaultKey) > 128 {
		return nil, outpost.ErrInvalidInput
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	if err = authenticateGameActor(ctx, tx, actor, true); err != nil {
		return nil, err
	}
	faction, location, err := worldCharacter(ctx, tx, actor, in.CharacterID, true)
	if err != nil {
		return nil, err
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	result := &outpost.StrikeResult{}
	var previousOutpost int
	var previousAssault string
	err = tx.QueryRow(ctx, `SELECT s.damage,s.return_damage,s.hp_after,r.outpost_id,r.operation_key||'/'||r.round_number
 FROM outpost_strikes s JOIN outpost_rounds r ON r.id=s.round_id WHERE s.character_id=$1 AND s.request_key=$2`, in.CharacterID, in.Key).
		Scan(&result.Damage, &result.ReturnDamage, &result.HP, &previousOutpost, &previousAssault)
	if err == nil {
		if previousOutpost != in.OutpostID || previousAssault != in.AssaultKey {
			return nil, outpost.ErrInvalidInput
		}
		result.Replayed = true
		result.Captured = result.HP == 0
		return commitOutpostStrike(ctx, tx, in.CharacterID, result)
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err = craftCombatAvailable(ctx, tx, in.CharacterID); err != nil {
		return nil, err
	}
	var targetLocation, planetID int
	err = tx.QueryRow(ctx, `SELECT o.location_id,l.planet_id FROM outposts o JOIN locations l ON l.id=o.location_id WHERE o.id=$1`, in.OutpostID).Scan(&targetLocation, &planetID)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, outpost.ErrUnavailable
	}
	if err != nil {
		return nil, err
	}
	if location != targetLocation {
		return nil, world.ErrPositionChanged
	}
	if _, err = tx.Exec(ctx, `SELECT id FROM planets WHERE id=$1 FOR NO KEY UPDATE`, planetID); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `SELECT id FROM outposts WHERE id=$1 FOR UPDATE`, in.OutpostID); err != nil {
		return nil, err
	}
	var assault string
	var owner *int
	var hp, guards int
	var participant bool
	err = tx.QueryRow(ctx, `SELECT location_id,COALESCE(assault_key,''),owner_faction_id,hp,guards_left,COALESCE($2 IN(attacker_faction_id,defender_faction_id),false) FROM outpost_fronts WHERE outpost_id=$1`, in.OutpostID, faction).Scan(&targetLocation, &assault, &owner, &hp, &guards, &participant)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, outpost.ErrUnavailable
	}
	if err != nil {
		return nil, err
	}
	if location != targetLocation {
		return nil, world.ErrPositionChanged
	}
	if !participant || assault == "" || assault != in.AssaultKey || owner != nil && *owner == faction || hp <= 0 {
		return nil, outpost.ErrUnavailable
	}
	planet, err := worldPlanet(ctx, tx, planetID)
	if err != nil {
		return nil, err
	}
	access, err := worldAccessAt(ctx, tx, faction, *planet, nil)
	if err != nil {
		return nil, err
	}
	if !access.CanTravel {
		return nil, outpost.ErrUnavailable
	}
	active, err := characterInBattle(ctx, tx, in.CharacterID)
	if err != nil {
		return nil, err
	}
	if active {
		return nil, combat.ErrInBattle
	}
	resources, err := lockCharacterResources(ctx, tx, in.CharacterID)
	if err != nil {
		return nil, err
	}
	stats, err := characterAttributes(ctx, tx, in.CharacterID)
	if err != nil {
		return nil, err
	}
	var at time.Time
	var ready *time.Time
	if err = tx.QueryRow(ctx, `SELECT clock_timestamp(),global_cooldown_ready_at FROM characters WHERE id=$1`, in.CharacterID).Scan(&at, &ready); err != nil {
		return nil, err
	}
	currentHP, _ := character.RecoverResourceWithRemainder(resources.Health.Current, resources.Health.Maximum, resources.Health.Remainder, resources.Health.UpdatedAt, at, character.HealthRecoveryPeriod)
	if currentHP <= 0 {
		return nil, combat.ErrDefeated
	}
	if ready != nil && ready.After(at) {
		return nil, outpost.ErrCooldown
	}
	result.Damage = min(hp, 10+stats.Total.Power/5+stats.Total.Mastery/10+stats.WeaponDamage)
	result.ReturnDamage = min(currentHP, 3*guards)
	result.HP = hp - result.Damage
	result.Captured = result.HP == 0
	next, err := character.ChangeResources(resources, character.ResourceChange{HP: -result.ReturnDamage, MP: -5}, at)
	if err != nil {
		return nil, err
	}
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	roundID, err := ensureOutpostRound(ctx, tx, in.OutpostID, in.AssaultKey)
	if err != nil {
		return nil, err
	}
	if err = saveCharacterResources(ctx, tx, in.CharacterID, next); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `UPDATE characters SET global_cooldown_ready_at=$2 WHERE id=$1`, in.CharacterID, at.Add(time.Duration(ability.GlobalCooldownMS(stats.Secondary.AlacrityPercent))*time.Millisecond)); err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO outpost_strikes(character_id,request_key,round_id,damage,return_damage,hp_after,created_at) VALUES($1,$2,$3,$4,$5,$6,$7)`, in.CharacterID, in.Key, roundID, result.Damage, result.ReturnDamage, result.HP, at); err != nil {
		return nil, err
	}
	if result.Captured {
		err = finishOutpostCapture(ctx, tx, roundID, faction)
		if err == nil {
			err = r.deliverOutpostReward(ctx, tx, roundID, in.CharacterID)
		}
	} else {
		_, err = tx.Exec(ctx, `UPDATE outpost_rounds SET hp=$2 WHERE id=$1`, roundID, result.HP)
	}
	if err != nil {
		return nil, err
	}
	return commitOutpostStrike(ctx, tx, in.CharacterID, result)
}

func commitOutpostStrike(ctx context.Context, tx pgx.Tx, characterID int, result *outpost.StrikeResult) (*outpost.StrikeResult, error) {
	var err error
	result.Character, err = scanCharacter(tx.QueryRow(ctx, `SELECT `+characterColumns+` FROM characters WHERE id=$1`, characterID))
	if err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
