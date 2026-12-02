BEGIN;
LOCK TABLE outposts,battles IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM outposts) OR EXISTS (SELECT 1 FROM battles WHERE status IN ('surrendered','operation_ended')) THEN
        RAISE EXCEPTION 'cannot remove populated outposts or their history';
    END IF;
END $$;
DROP VIEW outpost_fronts;
DROP TABLE outpost_rewards, outpost_participants, outpost_guard_battles, outpost_strikes, outpost_rounds, outpost_garrisons, outposts;
DROP FUNCTION register_outpost_participant();
DROP FUNCTION validate_outpost_garrison();
ALTER TABLE battles DROP CONSTRAINT battles_status_check, DROP CONSTRAINT battles_released_health_check;
ALTER TABLE battles ADD CONSTRAINT battles_status_check CHECK (status IN ('active','retreated','defeated','won','expired')),
    ADD CONSTRAINT battles_released_health_check CHECK (status='active' OR (status='won' AND npc_hp_current=0)
        OR (status IN ('retreated','defeated','expired') AND npc_hp_current=npc_hp));
COMMIT;
