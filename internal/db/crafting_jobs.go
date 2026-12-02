package db

import (
	"context"
	"errors"
	"math/rand/v2"

	"github.com/jackc/pgx/v5"
	"gotest/internal/character"
	"gotest/internal/combat"
	"gotest/internal/crafting"
)

type craftJobPlan struct {
	profession, seconds, price      int
	mission, recipe, item, material *int
	quantity, discovery             *int
	eligible                        bool
	entry                           *int64
}

func (r *CraftingRepository) Start(ctx context.Context, a character.Actor, in crafting.StartInput) (*crafting.Result, error) {
	if !in.Valid() {
		return nil, crafting.ErrInvalid
	}
	tx, err := r.transaction(ctx, a, in.CharacterID)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	var id int64
	var kind string
	var target, item, price int
	err = tx.QueryRow(ctx, `SELECT id,CASE WHEN mission_id IS NULL THEN 'craft' ELSE 'mission' END,COALESCE(mission_id,recipe_id),COALESCE(item_template_id,0),price_credits
 FROM craft_jobs WHERE character_id=$1 AND request_id=$2`, in.CharacterID, in.RequestID).Scan(&id, &kind, &target, &item, &price)
	if err == nil {
		if kind != in.Kind || target != in.TargetID || item != in.ItemTemplateID || price != in.ExpectedPrice {
			return nil, crafting.ErrChanged
		}
		return finishCraftCommand(ctx, tx, a, &crafting.Result{JobID: id, Replayed: true})
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	if err = craftWorkerAvailable(ctx, tx, in.CharacterID); err != nil {
		return nil, err
	}
	inBattle, err := characterInBattle(ctx, tx, in.CharacterID)
	if err != nil {
		return nil, err
	}
	if inBattle {
		return nil, combat.ErrInBattle
	}
	var plan *craftJobPlan
	if in.Kind == "mission" {
		plan, err = r.planMission(ctx, tx, in)
	} else {
		plan, err = planCraft(ctx, tx, in)
	}
	if err != nil {
		return nil, err
	}
	err = tx.QueryRow(ctx, `WITH timer AS MATERIALIZED (SELECT clock_timestamp() AS began)
 INSERT INTO craft_jobs(character_id,request_id,profession_id,mission_id,recipe_id,item_template_id,material_id,quantity,eligible_for_discovery,discovered_recipe_id,
 wallet_entry_id,price_credits,started_at,finishes_at)
 SELECT $1,$2,$3,$4,$5,$6,$7,$8,$9,$10,$11,$12,began,began+make_interval(secs=>$13) FROM timer RETURNING id`,
		in.CharacterID, in.RequestID, plan.profession, plan.mission, plan.recipe, plan.item, plan.material, plan.quantity, plan.eligible, plan.discovery, plan.entry, plan.price, plan.seconds).Scan(&id)
	if err != nil {
		return nil, err
	}
	return finishCraftCommand(ctx, tx, a, &crafting.Result{JobID: id})
}

func (r *CraftingRepository) planMission(ctx context.Context, tx pgx.Tx, in crafting.StartInput) (*craftJobPlan, error) {
	p := &craftJobPlan{mission: &in.TargetID}
	var name string
	var material, minYield, maxYield, grade, chance int
	err := tx.QueryRow(ctx, `SELECT m.name,s.profession_id,s.id,m.grade,m.price_credits,m.duration_seconds,m.min_yield,m.max_yield,m.discovery_bp
 FROM craft_missions m JOIN craft_materials s ON s.id=m.material_id JOIN character_professions c ON c.profession_id=s.profession_id
 WHERE m.id=$2 AND c.character_id=$1 AND c.skill>=m.min_skill FOR SHARE OF m,s`, in.CharacterID, in.TargetID).
		Scan(&name, &p.profession, &material, &grade, &p.price, &p.seconds, &minYield, &maxYield, &chance)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, crafting.ErrUnavailable
	}
	if err != nil {
		return nil, err
	}
	if p.price != in.ExpectedPrice {
		return nil, crafting.ErrChanged
	}
	entry, err := r.pay(ctx, tx, in.CharacterID, p.price, "craft_mission", in.RequestID, "Ресурсная миссия — "+name)
	if err != nil {
		return nil, err
	}
	p.entry = &entry
	p.material = &material
	quantity := minYield + rand.IntN(maxYield-minYield+1)
	p.quantity = &quantity
	rows, err := tx.Query(ctx, `SELECT r.id FROM craft_recipes r JOIN character_professions c ON c.profession_id=r.profession_id
 WHERE c.character_id=$1 AND r.grade=$2 AND r.source='discovery' AND NOT EXISTS
 (SELECT FROM character_recipes cr WHERE cr.character_id=$1 AND cr.recipe_id=r.id) ORDER BY r.id`, in.CharacterID, grade)
	if err != nil {
		return nil, err
	}
	candidates, err := pgx.CollectRows(rows, pgx.RowTo[int])
	if err != nil {
		return nil, err
	}
	p.eligible = len(candidates) > 0
	if p.eligible && crafting.Discovered(chance, rand.IntN(10000)) {
		candidate := candidates[rand.IntN(len(candidates))]
		p.discovery = &candidate
	}
	return p, nil
}

func planCraft(ctx context.Context, tx pgx.Tx, in crafting.StartInput) (*craftJobPlan, error) {
	p := &craftJobPlan{recipe: &in.TargetID, item: &in.ItemTemplateID}
	err := tx.QueryRow(ctx, `SELECT r.profession_id,r.duration_seconds FROM craft_recipes r
 JOIN character_recipes cr ON cr.recipe_id=r.id AND cr.character_id=$1
 JOIN character_professions cp ON cp.character_id=cr.character_id AND cp.profession_id=r.profession_id
 JOIN craft_recipe_outputs o ON o.recipe_id=r.id AND o.item_template_id=$3
 WHERE r.id=$2 AND cp.skill>=r.min_skill FOR SHARE OF r`, in.CharacterID, in.TargetID, in.ItemTemplateID).Scan(&p.profession, &p.seconds)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, crafting.ErrUnavailable
	}
	if err != nil {
		return nil, err
	}
	var needed, paid int
	err = tx.QueryRow(ctx, `WITH cost AS MATERIALIZED (SELECT material_id,quantity FROM craft_recipe_ingredients WHERE recipe_id=$2 FOR SHARE),
 paid AS (UPDATE character_materials c SET quantity=c.quantity-cost.quantity FROM cost WHERE c.character_id=$1 AND c.material_id=cost.material_id AND c.quantity>=cost.quantity RETURNING c.material_id)
 SELECT (SELECT count(*) FROM cost),(SELECT count(*) FROM paid)`, in.CharacterID, in.TargetID).Scan(&needed, &paid)
	if err != nil {
		return nil, err
	}
	if needed == 0 {
		return nil, crafting.ErrUnavailable
	}
	if needed != paid {
		return nil, crafting.ErrMaterials
	}
	return p, nil
}

// The character row is already locked by every caller, including the offline worker.
func settleCraftJob(ctx context.Context, tx pgx.Tx, characterID int) (bool, error) {
	var id int64
	var profession int
	var material, quantity, template, discovery *int
	err := tx.QueryRow(ctx, `SELECT id,profession_id,material_id,quantity,item_template_id,discovered_recipe_id FROM craft_jobs
 WHERE character_id=$1 AND completed_at IS NULL AND finishes_at<=clock_timestamp() FOR UPDATE`, characterID).
		Scan(&id, &profession, &material, &quantity, &template, &discovery)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	var itemID *int64
	if template != nil {
		var owned int64
		err = tx.QueryRow(ctx, `INSERT INTO character_items(character_id,item_template_id) VALUES($1,$2) RETURNING id`, characterID, *template).Scan(&owned)
		itemID = &owned
	} else {
		_, err = tx.Exec(ctx, `INSERT INTO character_materials(character_id,material_id,quantity) VALUES($1,$2,$3)
 ON CONFLICT(character_id,material_id) DO UPDATE SET quantity=character_materials.quantity+EXCLUDED.quantity`, characterID, material, quantity)
	}
	if err != nil {
		return false, err
	}
	if discovery != nil {
		_, err = tx.Exec(ctx, `INSERT INTO character_recipes(character_id,recipe_id,profession_id) SELECT $1,id,profession_id FROM craft_recipes WHERE id=$2
 ON CONFLICT(character_id,recipe_id) DO NOTHING`, characterID, *discovery)
		if err != nil {
			return false, err
		}
	}
	if _, err = tx.Exec(ctx, `UPDATE character_professions SET skill=(least(skill::bigint+1,2147483647))::integer WHERE character_id=$1 AND profession_id=$2`, characterID, profession); err != nil {
		return false, err
	}
	_, err = tx.Exec(ctx, `UPDATE craft_jobs SET completed_at=clock_timestamp(),item_id=$2 WHERE id=$1`, id, itemID)
	return err == nil, err
}

func craftWorkerAvailable(ctx context.Context, tx pgx.Tx, id int) error {
	// Use one database timestamp to decide whether the same open job is busy or due.
	var busy bool
	err := tx.QueryRow(ctx, `SELECT COALESCE((SELECT finishes_at>clock_timestamp() FROM craft_jobs WHERE character_id=$1 AND completed_at IS NULL),false)`, id).Scan(&busy)
	if err != nil {
		return err
	}
	if busy {
		return crafting.ErrBusy
	}
	_, err = settleCraftJob(ctx, tx, id)
	return err
}

// Historical combat fixtures can resume encounters on the schema that issued them.
func craftCombatAvailable(ctx context.Context, tx pgx.Tx, id int) error {
	var installed bool
	if err := tx.QueryRow(ctx, `SELECT to_regclass('craft_jobs') IS NOT NULL`).Scan(&installed); err != nil || !installed {
		return err
	}
	return craftWorkerAvailable(ctx, tx, id)
}

func (r *CraftingRepository) DeliverOne(ctx context.Context) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer rollbackCharacterTx(tx)
	var id int
	err = tx.QueryRow(ctx, `SELECT c.id FROM craft_jobs j JOIN characters c ON c.id=j.character_id WHERE j.completed_at IS NULL AND j.finishes_at<=clock_timestamp()
 ORDER BY j.finishes_at,c.id LIMIT 1 FOR UPDATE OF c SKIP LOCKED`).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}
	delivered, err := settleCraftJob(ctx, tx, id)
	if err != nil {
		return false, err
	}
	return delivered, tx.Commit(ctx)
}
