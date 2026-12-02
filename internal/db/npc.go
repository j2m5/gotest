package db

import (
	"context"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/character"
	"gotest/internal/npc"
	"gotest/internal/world"
)

type NPCRepository struct{ pool *pgxpool.Pool }

func NewNPCRepository(pool *pgxpool.Pool) *NPCRepository { return &NPCRepository{pool: pool} }

func (r *NPCRepository) List(ctx context.Context, actor character.Actor, expected, locationID int) (*npc.List, error) {
	tx, err := r.pool.BeginTx(ctx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	if err = authenticateGameActor(ctx, tx, actor, false); err != nil {
		return nil, err
	}
	faction, current, err := worldCharacter(ctx, tx, actor, expected, false)
	if err != nil {
		return nil, err
	}
	if current != locationID {
		return nil, world.ErrPositionChanged
	}
	location, err := scanLocation(tx.QueryRow(ctx, `SELECT `+locationColumns+` FROM locations WHERE id=$1`, current))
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
	result := &npc.List{LocationID: locationID, NPCs: []npc.Instance{}}
	rows, err := tx.Query(ctx, `SELECT s.id,t.id,t.name,t.description,t.kind,n.level,n.rank,n.id,n.code,
 a.code,a.name,a.cartel_coins,ua.user_id IS NOT NULL
 FROM npc_spawns s JOIN location_npcs n ON n.id=s.location_npc_id JOIN npc_templates t ON t.id=n.npc_template_id
 LEFT JOIN achievements a ON a.id=n.victory_achievement_id
 LEFT JOIN user_achievements ua ON ua.achievement_id=a.id AND ua.user_id=$2
 WHERE n.location_id=$1 AND (s.respawn_at IS NULL OR s.respawn_at<=statement_timestamp() OR left(n.code,8)='outpost_')
 AND NOT EXISTS(SELECT 1 FROM battles b WHERE b.npc_spawn_id=s.id AND b.status='active')
 ORDER BY n.position,s.slot,s.id`, locationID, actor.UserID)
	if err != nil {
		return nil, err
	}
	invasionPlacements := map[int]int{}
	outpostSpawns := []int{}
	for rows.Next() {
		var instance npc.Instance
		var placement int
		var placementCode string
		var code, name *string
		var coins *int64
		var earned bool
		if err = rows.Scan(&instance.ID, &instance.NPCTemplateID, &instance.Name, &instance.Description, &instance.Kind, &instance.Level, &instance.Rank, &placement, &placementCode,
			&code, &name, &coins, &earned); err != nil {
			rows.Close()
			return nil, err
		}
		if code != nil {
			instance.VictoryAchievement = &npc.VictoryAchievement{Code: *code, Name: *name, CartelCoins: *coins, Earned: earned}
		}
		if strings.HasPrefix(placementCode, "invasion_") {
			invasionPlacements[instance.ID] = placement
		}
		if strings.HasPrefix(placementCode, "outpost_") {
			outpostSpawns = append(outpostSpawns, instance.ID)
		}
		result.NPCs = append(result.NPCs, instance)
	}
	rows.Close()
	if err = rows.Err(); err != nil {
		return nil, err
	}
	if len(outpostSpawns) > 0 {
		rows, err := tx.Query(ctx, `SELECT s.id,f.assault_key FROM npc_spawns s JOIN outpost_garrisons g ON g.location_npc_id=s.location_npc_id JOIN outpost_fronts f ON f.outpost_id=g.outpost_id
 WHERE s.id=ANY($1::integer[]) AND f.operation_key IS NOT NULL AND f.hp>0
 AND g.faction_id IS NOT DISTINCT FROM f.owner_faction_id AND f.owner_faction_id IS DISTINCT FROM $2::integer
 AND ($2=f.attacker_faction_id OR $2=f.defender_faction_id)
 AND NOT EXISTS(SELECT 1 FROM outpost_guard_battles gb JOIN battles b ON b.id=gb.battle_id WHERE gb.round_id=f.round_id AND gb.slot=s.slot AND b.status IN ('active','won'))`, outpostSpawns, faction)
		if err != nil {
			return nil, err
		}
		stamps := map[int]string{}
		for rows.Next() {
			var id int
			var stamp string
			if err = rows.Scan(&id, &stamp); err != nil {
				rows.Close()
				return nil, err
			}
			stamps[id] = stamp
		}
		rows.Close()
		if err = rows.Err(); err != nil {
			return nil, err
		}
		guards := map[int]bool{}
		for _, id := range outpostSpawns {
			guards[id] = true
		}
		visible := result.NPCs[:0]
		for _, instance := range result.NPCs {
			if guards[instance.ID] {
				stamp, ok := stamps[instance.ID]
				if !ok {
					continue
				}
				instance.OutpostAssaultKey = stamp
			}
			visible = append(visible, instance)
		}
		result.NPCs = visible
	}
	if len(invasionPlacements) > 0 {
		target, err := worldInvasionTargetAt(ctx, tx, faction, nil)
		if err != nil {
			return nil, err
		}
		visible := result.NPCs[:0]
		for _, instance := range result.NPCs {
			if placement, dedicated := invasionPlacements[instance.ID]; !dedicated || placement == target {
				visible = append(visible, instance)
			}
		}
		result.NPCs = visible
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return result, nil
}
