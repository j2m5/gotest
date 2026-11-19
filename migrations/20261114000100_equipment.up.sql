BEGIN;

ALTER TABLE characters
 ADD COLUMN force_tech_power INT NOT NULL DEFAULT 0 CHECK(force_tech_power>=0),
 ADD COLUMN armor_rating INT NOT NULL DEFAULT 0 CHECK(armor_rating>=0),
 ADD COLUMN equipment_hp_bonus INT NOT NULL DEFAULT 0 CHECK(equipment_hp_bonus>=0),
 ADD COLUMN equipment_revision BIGINT NOT NULL DEFAULT 0 CHECK(equipment_revision>=0),
 ADD CONSTRAINT characters_base_hp_positive CHECK(hp>equipment_hp_bonus);

CREATE TABLE equipment_slots (
 code VARCHAR(16) PRIMARY KEY,
 template_slot VARCHAR(16) NOT NULL,
 name VARCHAR(64) NOT NULL,
 sort_order SMALLINT NOT NULL UNIQUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
INSERT INTO equipment_slots(code,template_slot,name,sort_order) VALUES
 ('head','head','Голова',1),('chest','chest','Нагрудник',2),('wrists','wrists','Наручи',3),
 ('hands','hands','Перчатки',4),('waist','waist','Пояс',5),('legs','legs','Поножи',6),
 ('feet','feet','Сапоги',7),('main_hand','main_hand','Основная рука',8),('off_hand','off_hand','Вторая рука',9),
 ('ear','ear','Ухо',10),('implant_1','implant','Имплант 1',11),('implant_2','implant','Имплант 2',12),
 ('relic_1','relic','Реликвия 1',13),('relic_2','relic','Реликвия 2',14);
CREATE TRIGGER equipment_slots_updated_at BEFORE UPDATE ON equipment_slots
 FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

CREATE TABLE character_equipment (
 character_id INT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 slot_code VARCHAR(16) NOT NULL REFERENCES equipment_slots(code),
 item_id BIGINT NOT NULL UNIQUE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(character_id,slot_code),
 FOREIGN KEY(character_id,item_id) REFERENCES character_items(character_id,id) ON DELETE CASCADE
);
CREATE INDEX character_equipment_slot_idx ON character_equipment(slot_code);
CREATE TRIGGER character_equipment_updated_at BEFORE UPDATE ON character_equipment
 FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

COMMIT;
