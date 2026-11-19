-- Monolithic level-10 armor: class-specific appearances, equal slot budgets.
-- Jedipedia supplies the references/icons; these numbers are our provisional balance.
WITH appearances(class_code,slot,name,source_slug,source_id) AS (
VALUES
('sith_warrior','chest','Броня послушника','initiates-offense-chestguard','16141089354571480434'),
('sith_warrior','hands','Перчатки послушника','initiates-offense-handgear','16141111051702731823'),
('sith_warrior','feet','Сапоги послушника','initiates-offense-boots','16140944953067927540'),
('sith_inquisitor','chest','Одеяние аколита','acolytes-offense-vestments','16141067129754675527'),
('sith_inquisitor','hands','Перчатки аколита','acolytes-offense-gloves','16141027533304064135'),
('sith_inquisitor','feet','Сапоги аколита','acolytes-offense-boots','16141005851624630891'),
('imperial_agent','chest','Куртка оперативника','scouts-offense-jacket','16141010892517743476'),
('imperial_agent','hands','Перчатки оперативника','scouts-offense-gloves','16141125866595798822'),
('imperial_agent','feet','Сапоги оперативника','scouts-offense-boots','16140971347087208863'),
('bounty_hunter','chest','Броня наёмника','trainees-offense-body-armor','16140927213101100308'),
('bounty_hunter','hands','Перчатки наёмника','trainees-offense-gauntlets','16141067908350699768'),
('bounty_hunter','feet','Сапоги наёмника','trainees-offense-boots','16140978519347235307'),
('jedi_knight','chest','Кираса падавана','initiates-offense-chestguard','16141089354571480434'),
('jedi_knight','hands','Перчатки падавана','initiates-offense-handgear','16141111051702731823'),
('jedi_knight','feet','Сапоги падавана','initiates-offense-boots','16140944953067927540'),
('jedi_consular','chest','Одеяние ученика-консула','acolytes-offense-vestments','16141067129754675527'),
('jedi_consular','hands','Перчатки ученика-консула','acolytes-offense-gloves','16141027533304064135'),
('jedi_consular','feet','Сапоги ученика-консула','acolytes-offense-boots','16141005851624630891'),
('smuggler','chest','Куртка вольного стрелка','scouts-offense-jacket','16141010892517743476'),
('smuggler','hands','Перчатки вольного стрелка','scouts-offense-gloves','16141125866595798822'),
('smuggler','feet','Сапоги вольного стрелка','scouts-offense-boots','16140971347087208863'),
('trooper','chest','Броня республиканского новобранца','trainees-offense-body-armor','16140927213101100308'),
('trooper','hands','Перчатки республиканского новобранца','trainees-offense-gauntlets','16141067908350699768'),
('trooper','feet','Сапоги республиканского новобранца','trainees-offense-boots','16140978519347235307')
), budget(slot,mastery,endurance,power,armor_rating) AS (
VALUES ('chest',10,12,3,40),('hands',6,7,2,20),('feet',6,7,2,20)
)
INSERT INTO item_templates(code,name,class_id,slot,required_level,quality,icon,
                           mastery,endurance,power,armor_rating,source_url,source_id)
SELECT a.class_code||'_starter_'||a.slot,a.name,(SELECT id FROM classes WHERE code=a.class_code),
       a.slot,10,'prototype','images/items/'||a.class_code||'_starter_'||a.slot||'.png',
       b.mastery,b.endurance,b.power,b.armor_rating,
       'https://swtor.jedipedia.net/en/itm/'||a.source_slug,a.source_id
FROM appearances a JOIN budget b ON b.slot=a.slot
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables(code,name)
VALUES ('starter_armor_10','Стартовая броня: уровень 10')
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_table_entries(loot_table_id,item_template_id,weight)
SELECT (SELECT id FROM loot_tables WHERE code='starter_armor_10'),t.id,1
FROM classes c CROSS JOIN (VALUES ('chest'),('hands'),('feet')) slots(slot)
JOIN item_templates t ON t.code=c.code||'_starter_'||slots.slot
WHERE c.code IN ('sith_warrior','sith_inquisitor','imperial_agent','bounty_hunter',
                 'jedi_knight','jedi_consular','smuggler','trooper')
ON CONFLICT (loot_table_id,item_template_id) DO NOTHING;

-- Placement-level assignment avoids level-1 enemies dropping level-10 gear.
-- The chance belongs to the whole list, not to each class/slot variant.
INSERT INTO npc_loot_tables(location_npc_id,loot_table_id,drop_chance_bp)
SELECT n.id,(SELECT id FROM loot_tables WHERE code='starter_armor_10'),
       CASE n.rank WHEN 'normal' THEN 2000 WHEN 'strong' THEN 3500 WHEN 'elite' THEN 5000 END
FROM location_npcs n WHERE n.level BETWEEN 10 AND 19
ON CONFLICT (location_npc_id) DO NOTHING;
