BEGIN;

ALTER TABLE battle_executions ADD COLUMN roll_seed BYTEA,
 ADD CONSTRAINT battle_executions_roll_seed_check CHECK (
  (rules->>'version'='3' AND roll_seed IS NOT NULL AND octet_length(roll_seed)=32)
  OR (rules->>'version' IS DISTINCT FROM '3' AND roll_seed IS NULL));

CREATE OR REPLACE FUNCTION guard_battle_execution_update() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
 IF ROW(NEW.battle_id,NEW.rules,NEW.expires_at,NEW.created_at,NEW.roll_seed)
    IS DISTINCT FROM ROW(OLD.battle_id,OLD.rules,OLD.expires_at,OLD.created_at,OLD.roll_seed)
    OR NEW.pattern_step<OLD.pattern_step OR NEW.event_sequence<OLD.event_sequence
    OR (OLD.next_action_at IS NULL AND NEW IS DISTINCT FROM OLD) THEN
  RAISE EXCEPTION 'combat snapshot and finished execution are immutable' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END;
$$;

COMMIT;
