package db

import (
	"context"

	"github.com/jackc/pgx/v5"
	"gotest/internal/character"
	"gotest/internal/crafting"
	"gotest/internal/item"
)

// Level 50 equipment comes from endgame content. Apply the limit to the
// output, never to the crafter. Keep recipes with other eligible variants.
const craftableItems = "(SELECT * FROM item_templates WHERE required_level <= 49)"

const hasCraftableOutput = `EXISTS (SELECT FROM craft_recipe_outputs o
 JOIN ` + craftableItems + ` t ON t.id=o.item_template_id WHERE o.recipe_id=r.id)`

func craftRows[T any](ctx context.Context, tx pgx.Tx, query string, mapRow pgx.RowToFunc[T], args ...any) ([]T, error) {
	rows, err := tx.Query(ctx, query, args...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, mapRow)
}
func (r *CraftingRepository) View(ctx context.Context, a character.Actor, id int, before int64) (*crafting.View, error) {
	if before < 0 {
		return nil, crafting.ErrInvalid
	}
	tx, err := r.transaction(ctx, a, id)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	if _, err = settleCraftJob(ctx, tx, id); err != nil {
		return nil, err
	}
	v := &crafting.View{CharacterID: id, Recent: []crafting.Job{}}
	if err = tx.QueryRow(ctx, `SELECT balance,clock_timestamp() FROM wallets WHERE character_id=$1 AND currency='credits'`, id).Scan(&v.Credits, &v.ServerTime); err != nil {
		return nil, err
	}
	if v.InBattle, err = characterInBattle(ctx, tx, id); err != nil {
		return nil, err
	}
	if v.Professions, err = craftRows(ctx, tx, `SELECT p.id,p.code,p.name,p.kind,p.price_credits,COALESCE(c.skill,0)
 FROM craft_professions p LEFT JOIN character_professions c ON c.profession_id=p.id AND c.character_id=$1 ORDER BY p.id`, pgx.RowToStructByPos[crafting.Profession], id); err != nil {
		return nil, err
	}
	if v.Materials, err = craftRows(ctx, tx, `SELECT m.id,m.name,m.profession_id,m.grade,COALESCE(c.quantity,0)
 FROM craft_materials m LEFT JOIN character_materials c ON c.material_id=m.id AND c.character_id=$1 ORDER BY m.grade,m.name`, pgx.RowToStructByPos[crafting.Material], id); err != nil {
		return nil, err
	}
	if v.Recipes, err = craftRecipes(ctx, tx, id); err != nil {
		return nil, err
	}
	jobs, err := craftRows(ctx, tx, `SELECT j.id,COALESCE(m.name,r.name),j.started_at,j.finishes_at,j.completed_at,
 CASE WHEN j.completed_at IS NULL THEN '' ELSE COALESCE(t.name,a.name) END,
 CASE WHEN j.completed_at IS NULL THEN 0 ELSE COALESCE(j.quantity,1) END,
 CASE WHEN j.completed_at IS NULL THEN '' ELSE COALESCE(d.name,'') END
 FROM craft_jobs j LEFT JOIN craft_missions m ON m.id=j.mission_id LEFT JOIN craft_recipes r ON r.id=j.recipe_id
 LEFT JOIN item_templates t ON t.id=j.item_template_id LEFT JOIN craft_materials a ON a.id=j.material_id
 LEFT JOIN craft_recipes d ON d.id=j.discovered_recipe_id WHERE j.character_id=$1
 AND (j.completed_at IS NULL OR $2::bigint=0 OR j.id<$2)
 ORDER BY j.id DESC LIMIT 12`, pgx.RowToStructByPos[crafting.Job], id, before)
	if err != nil {
		return nil, err
	}
	for i := range jobs {
		if jobs[i].CompletedAt == nil {
			v.Active = &jobs[i]
		} else if len(v.Recent) < 10 {
			v.Recent = append(v.Recent, jobs[i])
		} else {
			v.NextBefore = v.Recent[len(v.Recent)-1].ID
			break
		}
	}
	if v.Missions, err = craftMissions(ctx, tx, id, v.Active == nil); err != nil {
		return nil, err
	}
	if err = tx.Commit(ctx); err != nil {
		return nil, err
	}
	return v, nil
}

func craftMissions(ctx context.Context, tx pgx.Tx, id int, idle bool) ([]crafting.Mission, error) {
	var pools map[int]craftDiscoveryPool
	if idle {
		var err error
		pools, err = craftDiscoveries(ctx, tx, id, 0)
		if err != nil {
			return nil, err
		}
	}
	return craftRows(ctx, tx, `SELECT m.id,m.name,a.profession_id,m.material_id,m.grade,m.min_skill,
 m.price_credits,m.duration_seconds,m.min_yield,m.max_yield,CASE WHEN c.skill>=m.min_skill THEN m.discovery_bp ELSE 0 END
 FROM craft_missions m JOIN craft_materials a ON a.id=m.material_id
 JOIN character_professions c ON c.profession_id=a.profession_id AND c.character_id=$1 ORDER BY m.grade,m.id`, func(row pgx.CollectableRow) (crafting.Mission, error) {
		var m crafting.Mission
		var baseBP int
		err := row.Scan(&m.ID, &m.Name, &m.ProfessionID, &m.MaterialID, &m.Grade, &m.Skill, &m.Price, &m.Seconds, &m.Min, &m.Max, &baseBP)
		m.Discovery = pools[m.Grade].next(baseBP)
		return m, err
	}, id)
}

func craftRecipes(ctx context.Context, tx pgx.Tx, id int) ([]crafting.Recipe, error) {
	recipes, err := craftRows(ctx, tx, `SELECT r.id,r.name,r.profession_id,r.source,r.grade,r.min_skill,r.price_credits,r.duration_seconds,c.recipe_id IS NOT NULL
 FROM craft_recipes r LEFT JOIN character_recipes c ON c.character_id=$1 AND c.recipe_id=r.id
 WHERE (r.source='trainer' OR c.recipe_id IS NOT NULL) AND `+hasCraftableOutput+`
 ORDER BY r.profession_id,r.grade,r.id`, func(row pgx.CollectableRow) (crafting.Recipe, error) {
		r := crafting.Recipe{Ingredients: []crafting.Ingredient{}, Outputs: []item.Template{}}
		err := row.Scan(&r.ID, &r.Name, &r.ProfessionID, &r.Source, &r.Grade, &r.Skill, &r.Price, &r.Seconds, &r.Learned)
		return r, err
	}, id)
	if err != nil {
		return nil, err
	}
	ids := make([]int, 0, len(recipes))
	byID := make(map[int]*crafting.Recipe, len(recipes))
	for i := range recipes {
		ids = append(ids, recipes[i].ID)
		byID[recipes[i].ID] = &recipes[i]
	}
	ingredients, err := tx.Query(ctx, `SELECT recipe_id,material_id,quantity FROM craft_recipe_ingredients WHERE recipe_id=ANY($1) ORDER BY recipe_id,material_id`, ids)
	if err != nil {
		return nil, err
	}
	var owner int
	var ingredient crafting.Ingredient
	_, err = pgx.ForEachRow(ingredients, []any{&owner, &ingredient.MaterialID, &ingredient.Quantity}, func() error {
		byID[owner].Ingredients = append(byID[owner].Ingredients, ingredient)
		return nil
	})
	if err != nil {
		return nil, err
	}
	outputs, err := tx.Query(ctx, `SELECT o.recipe_id,`+itemColumns+` FROM craft_recipe_outputs o JOIN `+craftableItems+` t ON t.id=o.item_template_id
 WHERE o.recipe_id=ANY($1) ORDER BY o.recipe_id,t.class_id`, ids)
	if err != nil {
		return nil, err
	}
	var model item.Template
	_, err = pgx.ForEachRow(outputs, append([]any{&owner}, itemScanDestinations(&model)...), func() error {
		byID[owner].Outputs = append(byID[owner].Outputs, model)
		return nil
	})
	return recipes, err
}
