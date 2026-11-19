package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/loot"
)

type LootRepository struct{ pool *pgxpool.Pool }

func NewLootRepository(pool *pgxpool.Pool) *LootRepository { return &LootRepository{pool: pool} }

// ForNPC returns eligible definitions in one database snapshot, without rolling
// or granting rewards. classID must come from the server's character/encounter.
func (r *LootRepository) ForNPC(ctx context.Context, locationNPCID, classID int) (*loot.Table, error) {
	return lootForNPC(ctx, r.pool, locationNPCID, classID, nil)
}

type lootQueryer interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}

// A battle supplies its snapshotted NPC level and uses its own transaction.
func lootForNPC(ctx context.Context, q lootQueryer, locationNPCID, classID int, npcLevel *int) (*loot.Table, error) {
	rows, err := q.Query(ctx, `SELECT l.id,l.code,l.name,b.location_npc_id,b.drop_chance_bp,e.weight,`+itemColumns+`
 FROM npc_loot_tables b JOIN location_npcs n ON n.id=b.location_npc_id
 JOIN loot_tables l ON l.id=b.loot_table_id JOIN loot_table_entries e ON e.loot_table_id=l.id
 JOIN item_templates t ON t.id=e.item_template_id
 WHERE b.location_npc_id=$1 AND t.class_id=$2 AND t.required_level<=COALESCE($3::integer,n.level) AND b.drop_chance_bp>0
 ORDER BY t.code`, locationNPCID, classID, npcLevel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var result *loot.Table
	for rows.Next() {
		var table loot.Table
		var entry loot.Entry
		dest := append([]any{&table.ID, &table.Code, &table.Name, &table.LocationNPCID, &table.DropChanceBP, &entry.Weight}, itemScanDestinations(&entry.Item)...)
		if err := rows.Scan(dest...); err != nil {
			return nil, err
		}
		if result == nil {
			result = &table
		}
		result.Entries = append(result.Entries, entry)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
