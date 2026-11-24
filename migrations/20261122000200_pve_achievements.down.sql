BEGIN;
LOCK TABLE battle_achievement_plans, user_achievements IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM battle_achievement_plans) OR EXISTS (SELECT 1 FROM user_achievements) THEN
        RAISE EXCEPTION 'cannot remove achievement history; restore a pre-achievement backup to downgrade';
    END IF;
END $$;
DROP TABLE user_achievements;
DROP TABLE battle_achievement_plans;
ALTER TABLE location_npcs DROP COLUMN victory_achievement_id;
DROP TABLE achievements;
DROP FUNCTION guard_achievement_code_update();
DROP FUNCTION protect_user_achievement();
DROP FUNCTION validate_user_achievement();
COMMIT;
