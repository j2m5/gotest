BEGIN;
LOCK TABLE planet_invasions,invasion_victories IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS(SELECT 1 FROM planet_invasions) OR EXISTS(SELECT 1 FROM invasion_victories) THEN
        RAISE EXCEPTION 'cannot remove invasion history; restore a pre-operation backup to downgrade';
    END IF;
END $$;
DROP TRIGGER location_npcs_invasion_guard ON location_npcs;
DROP FUNCTION guard_invasion_target();
DROP TABLE invasion_victories;
DROP TABLE planet_invasions;
DROP FUNCTION validate_invasion_progress();
DROP FUNCTION validate_invasion_victory();
DROP FUNCTION guard_invasion_victory();
DROP FUNCTION guard_planet_invasion();
DROP TRIGGER battles_invasion_snapshot ON battles;
DROP FUNCTION snapshot_battle_invasion_target();
ALTER TABLE battles DROP COLUMN invasion_target_id;
COMMIT;
