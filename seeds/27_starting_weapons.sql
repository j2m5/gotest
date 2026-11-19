-- Real early-game equipment appearances; fixed weak stats are our own balance.
-- No merchant prices, buyback records or loot-table entries are created.
WITH seed(class_code,code,name,source_slug,source_id) AS (
VALUES
('sith_warrior','sith_warrior_training_blade','Учебный клинок сита','sith-training-blade','16141080979677493850'),
('sith_inquisitor','sith_inquisitor_practice_blade','Тренировочный меч избранного аколита','favored-acolytes-practice-lightsaber','16141162431080639562'),
('jedi_knight','jedi_knight_training_blade','Тайтонский тренировочный меч','tythonian-training-lightsaber','16140979207774485497'),
('jedi_consular','jedi_consular_training_blade','Учебный клинок консула','consulars-training-blade','16141090295123752854'),
('imperial_agent','imperial_agent_training_rifle','Штатная снайперская винтовка','standard-issue-sniper-rifle','16141148031538035076'),
('bounty_hunter','bounty_hunter_training_blaster','Бластер охотника','hunters-blaster','16141152696998161966'),
('smuggler','smuggler_training_blaster','Обычный бластерный пистолет','common-blaster-pistol','16141127682692919702'),
('trooper','trooper_training_rifle','Штатная бластерная винтовка','standard-issue-blaster-rifle','16140968659234566373')
)
INSERT INTO item_templates(code,name,class_id,slot,required_level,quality,icon,
                           weapon_damage,force_tech_power,is_starting_weapon,
                           source_url,source_id)
SELECT s.code,s.name,c.id,'main_hand',1,'standard','images/items/'||s.code||'.png',
       2,4,true,'https://swtor.jedipedia.net/en/itm/'||s.source_slug,s.source_id
FROM seed s JOIN classes c ON c.code=s.class_code
ON CONFLICT(code) DO NOTHING;

-- Existing characters receive their class weapon once; custom classes are skipped.
SELECT grant_starting_weapon(c.id)
FROM characters c
JOIN item_templates w ON w.class_id=c.class_id AND w.is_starting_weapon
WHERE NOT EXISTS (
    SELECT 1 FROM character_items ci WHERE ci.character_id=c.id AND ci.is_starting_grant
)
ORDER BY c.id;
