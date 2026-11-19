BEGIN;
LOCK TABLE characters,character_equipment IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM character_equipment) OR EXISTS(SELECT 1 FROM characters WHERE equipment_hp_bonus<>0) THEN
  RAISE EXCEPTION 'equipment: unequip all items before rolling back this migration';
 END IF;
END $$;
DROP TABLE character_equipment;
DROP TABLE equipment_slots;
ALTER TABLE characters DROP CONSTRAINT characters_base_hp_positive,
 DROP COLUMN equipment_revision,DROP COLUMN equipment_hp_bonus,DROP COLUMN armor_rating,DROP COLUMN force_tech_power;
COMMIT;
