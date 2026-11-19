-- Serialize this backfill and seed 27 with character creation. A concurrent
-- recruit either joins the backfill or reads the complete new starting catalog.
LOCK TABLE characters IN SHARE ROW EXCLUSIVE MODE;

-- Explicit weapon attack types for the eight original attacks.
WITH seed(code, attack_type) AS (
VALUES
('sith_warrior_basic_attack','melee'),
('sith_inquisitor_basic_attack','melee'),
('jedi_knight_basic_attack','melee'),
('jedi_consular_basic_attack','melee'),
('imperial_agent_basic_attack','ranged'),
('bounty_hunter_basic_attack','ranged'),
('smuggler_basic_attack','ranged'),
('trooper_basic_attack','ranged')
)
INSERT INTO ability_attack_types(ability_id,attack_type)
SELECT a.id,s.attack_type FROM seed s JOIN abilities a ON a.code=s.code
ON CONFLICT(ability_id) DO NOTHING;

-- Authentic class attacks, simplified to one direct hit at level 1.
-- Damage, energy and cooldown are our game's mirrored starter balance.
WITH seed(code,name,description,icon) AS (
VALUES
('sith_warrior_force_scream','Крик Силы','Наносит цели урон Силой оглушающим криком.','force_scream.png'),
('jedi_knight_blade_storm','Шквал клинка','Посылает в цель волну Силы взмахом клинка.','blade_storm.png'),
('sith_inquisitor_shock','Шок','Поражает цель разрядом молнии Силы.','shock.png'),
('jedi_consular_project','Бросок','Силой бросает в цель обломок.','project.png'),
('imperial_agent_fragmentation_grenade','Осколочная граната','Наносит цели технический урон осколочной гранатой.','frag_grenade.png'),
('smuggler_thermal_grenade','Термальная граната','Наносит цели технический урон термальной гранатой.','thermal_grenade.png'),
('bounty_hunter_missile_blast','Ракетный выстрел','Наносит цели технический урон взрывом ракеты.','missile_blast.png'),
('trooper_explosive_round','Разрывной выстрел','Наносит цели технический урон разрывным снарядом.','explosive_round.png')
)
INSERT INTO abilities(code,name,description,icon,damage,heal,mp_cost,cooldown_ms)
SELECT code,name,description,'images/abilities/'||icon,24,0,16,6000 FROM seed
ON CONFLICT(code) DO NOTHING;

WITH seed(class_code,ability_code,attack_type) AS (
VALUES
('sith_warrior','sith_warrior_force_scream','force'),
('jedi_knight','jedi_knight_blade_storm','force'),
('sith_inquisitor','sith_inquisitor_shock','force'),
('jedi_consular','jedi_consular_project','force'),
('imperial_agent','imperial_agent_fragmentation_grenade','tech'),
('smuggler','smuggler_thermal_grenade','tech'),
('bounty_hunter','bounty_hunter_missile_blast','tech'),
('trooper','trooper_explosive_round','tech')
), types AS (
INSERT INTO ability_attack_types(ability_id,attack_type)
SELECT a.id,s.attack_type FROM seed s JOIN abilities a ON a.code=s.ability_code
ON CONFLICT(ability_id) DO NOTHING
)
INSERT INTO class_abilities(class_id,ability_id)
SELECT c.id,a.id FROM seed s JOIN classes c ON c.code=s.class_code
JOIN abilities a ON a.code=s.ability_code
ON CONFLICT(class_id,ability_id) DO NOTHING;

-- Grant only these new class attacks; preserve every existing ready_at.
INSERT INTO character_abilities(character_id,ability_id)
SELECT c.id,a.id FROM characters c
JOIN class_abilities ca ON ca.class_id=c.class_id
JOIN abilities a ON a.id=ca.ability_id
WHERE a.code IN ('sith_warrior_force_scream','jedi_knight_blade_storm',
    'sith_inquisitor_shock','jedi_consular_project',
    'imperial_agent_fragmentation_grenade','smuggler_thermal_grenade',
    'bounty_hunter_missile_blast','trooper_explosive_round')
ON CONFLICT(character_id,ability_id) DO NOTHING;
