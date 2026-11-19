BEGIN;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM battle_loot_rolls) THEN
        RAISE EXCEPTION 'cannot remove battle loot history; restore a pre-loot backup to downgrade';
    END IF;
END $$;
DROP TABLE battle_item_rewards;
DROP TABLE battle_loot_rolls;
DROP FUNCTION validate_battle_item_reward();
DROP FUNCTION protect_battle_loot_history();
COMMIT;
