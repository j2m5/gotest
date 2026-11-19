package db

import (
	"context"
	"github.com/jackc/pgx/v5"
	"gotest/internal/attributes"
	"gotest/internal/item"
)

func attributeDestinations(v *item.Stats) []any {
	return []any{&v.Mastery, &v.Endurance, &v.Power, &v.ForceTechPower, &v.Accuracy, &v.Alacrity, &v.Critical, &v.Defense, &v.Shield, &v.Absorption, &v.ArmorRating}
}

// The naked resource baseline stays independent of the currently worn set.
// All ratings are rebuilt from authoritative item links, never incremented.
func characterAttributes(ctx context.Context, tx pgx.Tx, id int) (attributes.Summary, error) {
	var base, gear item.Stats
	var baseHP, weaponDamage int
	destinations := append(attributeDestinations(&base), attributeDestinations(&gear)...)
	destinations = append(destinations, &baseHP, &weaponDamage)
	err := tx.QueryRow(ctx, `SELECT c.mastery,c.endurance,c.power,c.force_tech_power,c.accuracy,c.alacrity,c.critical,c.defense,c.shield,c.absorption,c.armor_rating,
 COALESCE(sum(t.mastery),0),COALESCE(sum(t.endurance),0),COALESCE(sum(t.power),0),COALESCE(sum(t.force_tech_power),0),
 COALESCE(sum(t.accuracy),0),COALESCE(sum(t.alacrity),0),COALESCE(sum(t.critical),0),COALESCE(sum(t.defense),0),
 COALESCE(sum(t.shield),0),COALESCE(sum(t.absorption),0),COALESCE(sum(t.armor_rating),0),c.hp-c.equipment_hp_bonus,
 COALESCE(max(t.weapon_damage) FILTER (WHERE e.slot_code='main_hand'),0)
 FROM characters c LEFT JOIN character_equipment e ON e.character_id=c.id
 LEFT JOIN character_items i ON i.id=e.item_id LEFT JOIN item_templates t ON t.id=i.item_template_id
 WHERE c.id=$1 GROUP BY c.id`, id).Scan(destinations...)
	if err != nil {
		return attributes.Summary{}, err
	}
	result, err := attributes.Calculate(base, gear, baseHP)
	if err != nil {
		return attributes.Summary{}, err
	}
	result.WeaponDamage = weaponDamage
	return result, nil
}
