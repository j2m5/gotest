BEGIN;

CREATE TABLE ability_attack_types (
    ability_id INT PRIMARY KEY REFERENCES abilities(id) ON DELETE CASCADE,
    attack_type VARCHAR(6) NOT NULL CHECK (attack_type IN ('melee','ranged','force','tech'))
);

ALTER TABLE item_templates
    ADD COLUMN weapon_damage INT NOT NULL DEFAULT 0 CHECK (weapon_damage >= 0 AND (weapon_damage = 0 OR slot = 'main_hand')),
    ADD COLUMN is_starting_weapon BOOLEAN NOT NULL DEFAULT false,
    ADD CONSTRAINT item_templates_starting_weapon_check
        CHECK (NOT is_starting_weapon OR (slot = 'main_hand' AND required_level = 1 AND endurance = 0));
CREATE UNIQUE INDEX item_templates_starting_weapon_by_class ON item_templates(class_id) WHERE is_starting_weapon;

ALTER TABLE character_items ADD COLUMN is_starting_grant BOOLEAN NOT NULL DEFAULT false;
CREATE UNIQUE INDEX character_items_one_starting_grant ON character_items(character_id) WHERE is_starting_grant;

-- Lock in the same order as an equipment change or a combat start. Only a newly
-- issued instance may be auto-equipped, so reseeding respects a player's choice.
CREATE FUNCTION grant_starting_weapon(target_id INT) RETURNS void LANGUAGE plpgsql AS $$
DECLARE
    target_class INT;
    granted_id BIGINT;
BEGIN
    SELECT class_id INTO STRICT target_class FROM characters WHERE id = target_id FOR UPDATE;
    INSERT INTO character_items (character_id,item_template_id,is_starting_grant)
    SELECT target_id,id,true FROM item_templates WHERE class_id = target_class AND is_starting_weapon
    ON CONFLICT (character_id) WHERE is_starting_grant DO NOTHING RETURNING id INTO granted_id;
    IF granted_id IS NULL OR EXISTS (SELECT FROM battles WHERE character_id = target_id AND status = 'active') THEN
        RETURN;
    END IF;

    INSERT INTO character_equipment (character_id,slot_code,item_id) VALUES (target_id,'main_hand',granted_id)
    ON CONFLICT (character_id,slot_code) DO NOTHING;
    IF FOUND THEN
        UPDATE characters SET equipment_revision = equipment_revision + 1 WHERE id = target_id;
    END IF;
END;
$$;

ALTER TABLE battle_executions DROP CONSTRAINT battle_executions_roll_seed_check,
    ADD CONSTRAINT battle_executions_roll_seed_check CHECK (
        (rules->>'version' IN ('3','4') AND roll_seed IS NOT NULL AND octet_length(roll_seed) = 32)
        OR (rules->>'version' IN ('1','2') AND roll_seed IS NULL));

COMMIT;
