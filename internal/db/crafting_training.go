package db

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"gotest/internal/character"
	"gotest/internal/crafting"
	"gotest/internal/wallet"
)

type CraftingRepository struct{ pool *pgxpool.Pool }

func NewCraftingRepository(pool *pgxpool.Pool) *CraftingRepository {
	return &CraftingRepository{pool: pool}
}

var _ crafting.Repository = (*CraftingRepository)(nil)

func (r *CraftingRepository) transaction(ctx context.Context, a character.Actor, id int) (pgx.Tx, error) {
	if err := crafting.ValidateActor(ctx, a, id); err != nil {
		return nil, err
	}
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	if err = authenticateGameActor(ctx, tx, a, true); err == nil {
		_, _, err = worldCharacter(ctx, tx, a, id, true)
	}
	if err == nil {
		err = authenticateGameActor(ctx, tx, a, false)
	}
	if err != nil {
		rollbackCharacterTx(tx)
		return nil, err
	}
	return tx, nil
}
func finishCraftCommand(ctx context.Context, tx pgx.Tx, a character.Actor, res *crafting.Result) (*crafting.Result, error) {
	if err := authenticateGameActor(ctx, tx, a, false); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return res, nil
}
func (r *CraftingRepository) pay(ctx context.Context, tx pgx.Tx, id, price int, source, key, description string) (int64, error) {
	result, err := NewWalletRepository(r.pool).ApplyInTx(ctx, tx, wallet.Operation{CharacterID: id, Currency: wallet.Credits, Amount: -int64(price), Source: source, Key: key, Description: description})
	if err != nil {
		return 0, err
	}
	if result.Replayed {
		return 0, crafting.ErrChanged
	}
	return result.ID, nil
}

func (r *CraftingRepository) Train(ctx context.Context, a character.Actor, in crafting.TrainInput) (*crafting.Result, error) {
	if !in.Valid() {
		return nil, crafting.ErrInvalid
	}
	tx, err := r.transaction(ctx, a, in.CharacterID)
	if err != nil {
		return nil, err
	}
	defer rollbackCharacterTx(tx)
	var oldKind string
	var oldTarget, price int
	err = tx.QueryRow(ctx, `SELECT CASE WHEN profession_id IS NULL THEN 'recipe' ELSE 'profession' END,
 COALESCE(profession_id,recipe_id),price_credits FROM craft_training_receipts WHERE character_id=$1 AND request_id=$2`, in.CharacterID, in.RequestID).Scan(&oldKind, &oldTarget, &price)
	if err == nil {
		if oldKind != in.Kind || oldTarget != in.TargetID || price != in.ExpectedPrice {
			return nil, crafting.ErrChanged
		}
		return finishCraftCommand(ctx, tx, a, &crafting.Result{Replayed: true})
	}
	if !errors.Is(err, pgx.ErrNoRows) {
		return nil, err
	}
	var professionID, recipeID *int
	var name string
	if in.Kind == "profession" {
		var production, known bool
		err = tx.QueryRow(ctx, `SELECT p.name,p.production,p.price_credits,EXISTS(SELECT FROM character_professions WHERE character_id=$1 AND profession_id=p.id)
 FROM craft_professions p WHERE p.id=$2 FOR SHARE OF p`, in.CharacterID, in.TargetID).Scan(&name, &production, &price, &known)
		if errors.Is(err, pgx.ErrNoRows) || err == nil && known {
			return nil, crafting.ErrUnavailable
		}
		if err != nil {
			return nil, err
		}
		var slot int
		err = tx.QueryRow(ctx, `SELECT n FROM generate_series(1,3) n WHERE (n=1)=$2 AND NOT EXISTS(SELECT FROM character_professions WHERE character_id=$1 AND slot=n) ORDER BY n LIMIT 1`, in.CharacterID, production).Scan(&slot)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, crafting.ErrSlots
		}
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO character_professions(character_id,profession_id,slot) VALUES($1,$2,$3)`, in.CharacterID, in.TargetID, slot)
		professionID = &in.TargetID
	} else {
		var owner int
		err = tx.QueryRow(ctx, `SELECT r.name,r.price_credits,r.profession_id FROM craft_recipes r
 JOIN character_professions p ON p.profession_id=r.profession_id AND p.character_id=$1 AND p.skill>=r.min_skill
 WHERE r.id=$2 AND r.source='trainer' AND `+hasCraftableOutput+`
 AND NOT EXISTS(SELECT FROM character_recipes WHERE character_id=$1 AND recipe_id=r.id) FOR SHARE OF r`, in.CharacterID, in.TargetID).Scan(&name, &price, &owner)
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, crafting.ErrUnavailable
		}
		if err != nil {
			return nil, err
		}
		_, err = tx.Exec(ctx, `INSERT INTO character_recipes(character_id,recipe_id,profession_id) VALUES($1,$2,$3)`, in.CharacterID, in.TargetID, owner)
		recipeID = &in.TargetID
	}
	if err != nil {
		return nil, err
	}
	if price != in.ExpectedPrice {
		return nil, crafting.ErrChanged
	}

	entry, err := r.pay(ctx, tx, in.CharacterID, price, "craft_training", in.RequestID, "Обучение — "+name)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO craft_training_receipts(character_id,request_id,profession_id,recipe_id,wallet_entry_id,price_credits) VALUES($1,$2,$3,$4,$5,$6)`, in.CharacterID, in.RequestID, professionID, recipeID, entry, price)
	if err != nil {
		return nil, err
	}
	return finishCraftCommand(ctx, tx, a, &crafting.Result{})
}
