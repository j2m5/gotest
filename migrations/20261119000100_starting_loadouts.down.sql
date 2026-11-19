BEGIN;
LOCK TABLE battle_executions, item_templates, character_items, ability_attack_types IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS (SELECT FROM battle_executions WHERE rules->>'version' = '4')
        OR EXISTS (SELECT FROM character_items WHERE is_starting_grant)
        OR EXISTS (SELECT FROM item_templates WHERE weapon_damage > 0 OR is_starting_weapon)
        OR EXISTS (SELECT FROM ability_attack_types) THEN
        RAISE EXCEPTION 'cannot discard attack types, starting weapons or version 4 encounters';
    END IF;
END $$;

ALTER TABLE battle_executions DROP CONSTRAINT battle_executions_roll_seed_check,
    ADD CONSTRAINT battle_executions_roll_seed_check CHECK (
        (rules->>'version' = '3' AND roll_seed IS NOT NULL AND octet_length(roll_seed) = 32)
        OR (rules->>'version' IS DISTINCT FROM '3' AND roll_seed IS NULL));
DROP FUNCTION grant_starting_weapon(INT);
ALTER TABLE character_items DROP COLUMN is_starting_grant;
ALTER TABLE item_templates DROP COLUMN is_starting_weapon, DROP COLUMN weapon_damage;
DROP TABLE ability_attack_types;
COMMIT;
