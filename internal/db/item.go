package db

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/item"
)

type ItemRepository struct{ pool *pgxpool.Pool }

func NewItemRepository(pool *pgxpool.Pool) *ItemRepository { return &ItemRepository{pool: pool} }

const itemColumns = `t.id,t.code,t.name,t.description,t.class_id,t.slot,t.required_level,t.quality,t.icon,
 t.mastery,t.endurance,t.power,t.force_tech_power,t.accuracy,t.alacrity,t.critical,t.defense,t.shield,t.absorption,t.armor_rating,
 t.source_url,t.source_id,t.weapon_damage`

func itemScanDestinations(t *item.Template) []any {
	return []any{&t.ID, &t.Code, &t.Name, &t.Description, &t.ClassID, &t.Slot, &t.RequiredLevel, &t.Quality, &t.Icon,
		&t.Stats.Mastery, &t.Stats.Endurance, &t.Stats.Power, &t.Stats.ForceTechPower, &t.Stats.Accuracy,
		&t.Stats.Alacrity, &t.Stats.Critical, &t.Stats.Defense, &t.Stats.Shield, &t.Stats.Absorption, &t.Stats.ArmorRating,
		&t.SourceURL, &t.SourceID, &t.WeaponDamage}
}

// CatalogForClass reads definitions without changing character stats or inventory.
// Callers supply a server-resolved class; this method is not an ownership check.
func (r *ItemRepository) CatalogForClass(ctx context.Context, classID, maxLevel int) ([]item.Template, error) {
	rows, err := r.pool.Query(ctx, `SELECT `+itemColumns+` FROM item_templates t
 WHERE t.class_id=$1 AND t.required_level<=$2 ORDER BY t.required_level,t.code`, classID, maxLevel)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []item.Template{}
	for rows.Next() {
		var template item.Template
		if err := rows.Scan(itemScanDestinations(&template)...); err != nil {
			return nil, err
		}
		result = append(result, template)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}
	return result, nil
}
