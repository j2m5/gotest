BEGIN;
LOCK TABLE battle_executions IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM battle_executions WHERE rules->>'version'='3') THEN
  RAISE EXCEPTION 'secondary combat: cannot discard seeds of Version3 encounters';
 END IF;
END $$;

CREATE OR REPLACE FUNCTION guard_battle_execution_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF ROW(NEW.battle_id,NEW.rules,NEW.expires_at,NEW.created_at)
    IS DISTINCT FROM ROW(OLD.battle_id,OLD.rules,OLD.expires_at,OLD.created_at)
    OR NEW.pattern_step<OLD.pattern_step OR NEW.event_sequence<OLD.event_sequence
    OR (OLD.next_action_at IS NULL AND NEW IS DISTINCT FROM OLD) THEN
  RAISE EXCEPTION 'combat snapshot and finished execution are immutable' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END;
$$;
ALTER TABLE battle_executions DROP CONSTRAINT battle_executions_roll_seed_check,DROP COLUMN roll_seed;
COMMIT;
