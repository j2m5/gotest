package db

import (
	"context"
	"errors"
	"strconv"

	"github.com/jackc/pgx/v5"
	"gotest/internal/combat"
	"gotest/internal/progression"
	"gotest/internal/wallet"
)

// Only eligible new encounters get a row. The title and amount belong to
// that encounter even if the placement or the achievement is edited later.
func planBattleAchievement(ctx context.Context, tx pgx.Tx, b *combat.Battle) error {
	_, err := tx.Exec(ctx, `INSERT INTO battle_achievement_plans (battle_id, achievement_id, code, name, cartel_coins)
 SELECT $1, a.id, a.code, a.name, a.cartel_coins
 FROM npc_spawns s
 JOIN location_npcs n ON n.id=s.location_npc_id
 JOIN achievements a ON a.id=n.victory_achievement_id
 WHERE s.id=$2`, b.ID, b.NPC.SpawnID)
	return err
}

// The unique account claim decides which victory earns the bonus, including
// when two characters on the same account win at the same time.
func claimBattleAchievement(ctx context.Context, tx pgx.Tx, b *combat.Battle) (*combat.AchievementReward, error) {
	var reward combat.AchievementReward
	err := tx.QueryRow(ctx, `WITH claimed AS (
   INSERT INTO user_achievements (user_id, achievement_id, battle_id, created_at)
   SELECT c.user_id, p.achievement_id, p.battle_id, $2
   FROM battle_achievement_plans p
   JOIN battles b ON b.id=p.battle_id
   JOIN characters c ON c.id=b.character_id
   WHERE p.battle_id=$1
   ON CONFLICT (user_id, achievement_id) DO NOTHING
   RETURNING battle_id
 )
 SELECT p.code, p.name, p.cartel_coins
 FROM claimed JOIN battle_achievement_plans p USING (battle_id)`, b.ID, b.EndedAt).
		Scan(&reward.Code, &reward.Name, &reward.CartelCoins)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &reward, nil
}

func (r *CombatRepository) awardVictory(ctx context.Context, tx pgx.Tx, f *combat.Frame) (combat.Event, error) {
	b := &f.Battle
	key := "pve:" + strconv.FormatInt(b.ID, 10)
	xp, err := NewProgressionRepository(r.pool).GrantInTx(ctx, tx, progression.Reward{
		CharacterID: b.CharacterID, Key: key, Experience: f.Rules.Experience,
	})
	if err != nil {
		return combat.Event{}, err
	}
	wallets := NewWalletRepository(r.pool)
	_, err = wallets.ApplyInTx(ctx, tx, wallet.Operation{
		CharacterID: b.CharacterID, Currency: wallet.Credits, Amount: f.Rules.Credits,
		Source: "pve", Key: key, Description: "Победа над " + b.NPC.Name,
	})
	if err != nil {
		return combat.Event{}, err
	}
	loot, err := awardBattleLoot(ctx, tx, b)
	if err != nil {
		return combat.Event{}, err
	}
	achievement, err := claimBattleAchievement(ctx, tx, b)
	if err != nil {
		return combat.Event{}, err
	}
	if achievement != nil {
		_, err = wallets.ApplyInTx(ctx, tx, wallet.Operation{
			CharacterID: b.CharacterID, Currency: wallet.CartelCoins, Amount: achievement.CartelCoins,
			Source: "achievement", Key: key, Description: "Достижение «" + achievement.Name + "»",
		})
		if err != nil {
			return combat.Event{}, err
		}
	}
	if b.OutpostRoundID == 0 {
		if err := creditMajorOrderVictory(ctx, tx, b); err != nil {
			return combat.Event{}, err
		}
		if err := creditInvasionVictory(ctx, tx, b); err != nil {
			return combat.Event{}, err
		}
	}
	return combat.Event{
		Kind: "won", Actor: "system", OccurredAt: *b.EndedAt, Experience: xp.Change.Granted,
		Credits: f.Rules.Credits, Loot: loot, Achievement: achievement,
	}, nil
}
