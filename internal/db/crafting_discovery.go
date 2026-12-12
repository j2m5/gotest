package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"gotest/internal/crafting"
)

type craftDiscoveryPool struct {
	recipes []int
	misses  int
}

func (pool craftDiscoveryPool) next(baseBP int) *crafting.Discovery {
	if len(pool.recipes) == 0 {
		return nil
	}
	return crafting.NextDiscovery(baseBP, pool.misses)
}

// A character has one production slot. Both support skills contribute from the
// time that production skill was learned. Grade zero requests all grades for View.
func craftDiscoveries(ctx context.Context, tx pgx.Tx, id, grade int) (map[int]craftDiscoveryPool, error) {
	rows, err := tx.Query(ctx, `WITH available AS (
 SELECT r.grade, c.created_at, array_agg(r.id ORDER BY r.id) AS recipes
 FROM character_professions c JOIN craft_recipes r ON r.profession_id=c.profession_id
 WHERE c.character_id=$1 AND c.production AND c.skill>=r.min_skill AND r.source='discovery'
   AND ($2::int=0 OR r.grade=$2)
   AND `+hasCraftableOutput+`
   AND NOT EXISTS (SELECT FROM character_recipes cr WHERE cr.character_id=c.character_id AND cr.recipe_id=r.id)
 GROUP BY r.grade,c.created_at
)
SELECT a.grade,a.recipes,ARRAY(
 SELECT j.discovered_recipe_id IS NOT NULL
 FROM craft_jobs j JOIN craft_materials m ON m.id=j.material_id
 WHERE j.character_id=$1 AND j.eligible_for_discovery AND j.completed_at>=a.created_at AND m.grade=a.grade
 ORDER BY j.id DESC LIMIT $3
) FROM available a`, id, grade, crafting.DiscoveryGuarantee-1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	pools := make(map[int]craftDiscoveryPool)
	for rows.Next() {
		var g int
		var pool craftDiscoveryPool
		var recent []bool
		if err := rows.Scan(&g, &pool.recipes, &recent); err != nil {
			return nil, err
		}
		for _, found := range recent {
			if found {
				break
			}
			pool.misses++
		}
		pools[g] = pool
	}
	return pools, rows.Err()
}
