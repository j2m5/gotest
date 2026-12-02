BEGIN;
LOCK TABLE major_orders, major_order_victories IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM major_orders) OR EXISTS (SELECT 1 FROM major_order_victories) THEN
        RAISE EXCEPTION 'cannot remove major order history; restore a pre-operation backup to downgrade';
    END IF;
END $$;
DROP TABLE major_order_victories;
DROP TABLE major_orders;
DROP FUNCTION validate_major_order_completion();
DROP FUNCTION validate_major_order_victory();
DROP FUNCTION guard_major_order();
ALTER TABLE locations DROP CONSTRAINT locations_id_planet_key;
DROP TRIGGER battles_faction_snapshot ON battles;
DROP FUNCTION snapshot_battle_faction();
ALTER TABLE battles DROP COLUMN faction_id;
COMMIT;
