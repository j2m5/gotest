-- First class weapon upgrades. Appearances come from Jedipedia; stats are local.
WITH appearances(class_code,tier,name,slug,source_id) AS (
    VALUES
    ('sith_warrior','field','Походный световой меч воина','warriors-lightsaber','16141116633598498553'),
    ('sith_warrior','trophy','Трофейный световой меч воина','warriors-lightsaber','16141116633598498553'),
    ('sith_inquisitor','field','Походный световой меч аколита','acolytes-lightsaber','16141132188078597300'),
    ('sith_inquisitor','trophy','Трофейный световой меч аколита','acolytes-lightsaber','16141132188078597300'),
    ('jedi_knight','field','Походный световой меч посвящённого','initiates-lightsaber','16141182080581329934'),
    ('jedi_knight','trophy','Трофейный световой меч посвящённого','initiates-lightsaber','16141182080581329934'),
    ('jedi_consular','field','Походный световой меч консула','consulars-lightsaber','16140928828678822918'),
    ('jedi_consular','trophy','Трофейный световой меч консула','consulars-lightsaber','16140928828678822918'),
    ('imperial_agent','field','Спортивная снайперская винтовка','sport-snipe-2','16141040338365188166'),
    ('imperial_agent','trophy','Реквизированная снайперская винтовка наводчика MK-2','requisitioned-targeters-sniper-rifle-mk-2','16141170761151670142'),
    ('bounty_hunter','field','Прицельный бластер','target-blaster-2','16140928912100376003'),
    ('bounty_hunter','trophy','Бластерный пистолет L-14','l-14-blaster-pistol','16140921334383140079'),
    ('smuggler','field','Бластерный пистолет M-41','m-41-blaster-pistol-2','16140931111123628633'),
    ('smuggler','trophy','Заказной лёгкий боевой бластер','custom-light-combat-blaster','16141181370033083599'),
    ('trooper','field','Лёгкая бластерная винтовка','light-blaster-rifle-2','16141131698834938003'),
    ('trooper','trophy','Прочная бластерная винтовка','durable-blaster-rifle','16141002567489020706')
), balance(tier,quality,weapon_damage,force_tech_power) AS (
    VALUES ('field','premium',4,8), ('trophy','prototype',6,12)
)
INSERT INTO item_templates(code,name,class_id,slot,required_level,quality,icon,
                           weapon_damage,force_tech_power,source_url,source_id)
SELECT c.code||'_'||a.tier||'_weapon',a.name,c.id,'main_hand',5,b.quality,
       'images/items/'||c.code||'_'||a.tier||'_weapon.png',b.weapon_damage,b.force_tech_power,
       'https://swtor.jedipedia.net/en/itm/'||a.slug,a.source_id
FROM appearances a JOIN classes c ON c.code=a.class_code JOIN balance b ON b.tier=a.tier
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables(code,name) VALUES ('field_weapons_5','Классовое оружие 5-го уровня')
ON CONFLICT (code) DO NOTHING;

-- Resolve all templates by stable code, including those already present on a reseed.
WITH weapons AS (
    SELECT t.id,t.code=c.code||'_field_weapon' AS for_sale
    FROM classes c JOIN item_templates t ON t.class_id=c.id
        AND t.code IN (c.code||'_field_weapon',c.code||'_trophy_weapon')
    WHERE c.code IN ('sith_warrior','sith_inquisitor','jedi_knight','jedi_consular',
                     'imperial_agent','bounty_hunter','smuggler','trooper')
), shop AS (
    SELECT id FROM merchants WHERE code='equipment'
), offers AS (
    INSERT INTO merchant_offers(merchant_id,item_template_id,price_credits)
    SELECT shop.id,w.id,25 FROM shop CROSS JOIN weapons w WHERE w.for_sale
    ON CONFLICT (merchant_id,item_template_id) DO NOTHING
), prices AS (
    INSERT INTO merchant_buy_prices(merchant_id,item_template_id,price_credits)
    SELECT shop.id,w.id,CASE WHEN w.for_sale THEN 6 ELSE 9 END FROM shop CROSS JOIN weapons w
    ON CONFLICT (merchant_id,item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries(loot_table_id,item_template_id,weight)
SELECT l.id,w.id,1 FROM loot_tables l CROSS JOIN weapons w WHERE l.code='field_weapons_5' AND NOT w.for_sale
ON CONFLICT (loot_table_id,item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables(location_npc_id,loot_table_id,drop_chance_bp)
SELECT n.id,l.id,CASE n.rank WHEN 'normal' THEN 1000 WHEN 'strong' THEN 2000 WHEN 'elite' THEN 3000 END
FROM location_npcs n CROSS JOIN loot_tables l
WHERE l.code='field_weapons_5' AND n.level BETWEEN 5 AND 9
ON CONFLICT (location_npc_id) DO NOTHING;
