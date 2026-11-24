-- Monolithic level-15 capital weapon upgrades. Source appearances are from
-- Jedipedia; damage and Force/Tech power are our local balance.
WITH appearances(class_code,tier,name,slug,source_id) AS (
    VALUES
    ('sith_warrior','field','Световой меч приверженца тьмы','diabolists-devotee-lightsaber','16140916116144059504'),
    ('sith_warrior','trophy','Световой меч ученика тьмы','diabolists-disciple-lightsaber','16141027537431822604'),
    ('sith_inquisitor','field','Двуклинковый меч первобытной силы','primal-devotee-double-bladed-lightsaber','16141051206046006327'),
    ('sith_inquisitor','trophy','Двуклинковый меч последователя Силы','primal-disciple-double-bladed-lightsaber','16141138190139628469'),
    ('jedi_knight','field','Световой меч странствующего падавана','acolytes-lightsaber-2','16141180981069701755'),
    ('jedi_knight','trophy','Световой меч приверженца Силы','primal-devotee-lightsaber','16141156217978598151'),
    ('jedi_consular','field','Двуклинковый меч суверена','sovrans-devotee-double-bladed-lightsaber','16141062238529694345'),
    ('jedi_consular','trophy','Двуклинковый меч ученика суверена','sovrans-disciple-double-bladed-lightsaber','16140925389930198955'),
    ('imperial_agent','field','Снайперский бластер ополчения','militia-sniping-blaster-2','16141033741295424176'),
    ('imperial_agent','trophy','Снайперский бластер меткого ополченца','militia-sniping-blaster','16141012473795757188'),
    ('bounty_hunter','field','Промышленный бластер','industrial-blaster','16140924514053747301'),
    ('bounty_hunter','trophy','Заказной промышленный бластер','custom-industrial-blaster','16140980127726575304'),
    ('smuggler','field','Стандартный галактический бластер','standard-galactic-blaster','16140926713077004027'),
    ('smuggler','trophy','Заказной галактический бластер','custom-standard-galactic-blaster','16141006306337446431'),
    ('trooper','field','Заводская бластерная винтовка','factory-blaster-rifle-2','16141111907626177170'),
    ('trooper','trophy','Усиленная заводская бластерная винтовка','factory-blaster-rifle','16140995970419250544')
), balance(tier,quality,weapon_damage,force_tech_power) AS (
    VALUES ('field','premium',8,16), ('trophy','prototype',12,24)
)
INSERT INTO item_templates(code,name,class_id,slot,required_level,quality,icon,
                           weapon_damage,force_tech_power,source_url,source_id)
SELECT c.code||'_'||a.tier||'_weapon_15',a.name,c.id,'main_hand',15,b.quality,
       'images/items/'||c.code||'_'||a.tier||'_weapon_15.png',b.weapon_damage,b.force_tech_power,
       'https://swtor.jedipedia.net/en/itm/'||a.slug,a.source_id
FROM appearances a JOIN classes c ON c.code=a.class_code JOIN balance b ON b.tier=a.tier
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables(code,name)
VALUES ('capital_veteran_16','Трофеи столичных районов: броня и оружие ветерана')
ON CONFLICT (code) DO NOTHING;

-- Resolve every dependency by natural code so a partial/repeated seed is safe.
WITH weapons AS (
    SELECT t.id,t.code=c.code||'_field_weapon_15' AS for_sale
    FROM classes c JOIN item_templates t ON t.class_id=c.id
        AND t.code IN (c.code||'_field_weapon_15',c.code||'_trophy_weapon_15')
    WHERE c.code IN ('sith_warrior','sith_inquisitor','jedi_knight','jedi_consular',
                     'imperial_agent','bounty_hunter','smuggler','trooper')
), shop AS (
    SELECT id FROM merchants WHERE code='equipment'
), offers AS (
    INSERT INTO merchant_offers(merchant_id,item_template_id,price_credits)
    SELECT shop.id,w.id,75 FROM shop CROSS JOIN weapons w WHERE w.for_sale
    ON CONFLICT (merchant_id,item_template_id) DO NOTHING
)
INSERT INTO merchant_buy_prices(merchant_id,item_template_id,price_credits)
SELECT shop.id,w.id,CASE WHEN w.for_sale THEN 18 ELSE 25 END FROM shop CROSS JOIN weapons w
ON CONFLICT (merchant_id,item_template_id) DO NOTHING;

-- The single 30% roll keeps armor at 20% absolute (6/9), and gives the new
-- trophy 10% absolute (3/9). The combat system grants at most one selected item.
INSERT INTO loot_table_entries(loot_table_id,item_template_id,weight)
SELECT l.id,t.id,CASE WHEN t.code=c.code||'_trophy_weapon_15' THEN 3 ELSE 2 END
FROM loot_tables l CROSS JOIN classes c JOIN item_templates t ON t.class_id=c.id
    AND t.code IN (c.code||'_starter_chest',c.code||'_starter_hands',c.code||'_starter_feet',
                   c.code||'_trophy_weapon_15')
WHERE l.code='capital_veteran_16'
  AND c.code IN ('sith_warrior','sith_inquisitor','jedi_knight','jedi_consular',
                 'imperial_agent','bounty_hunter','smuggler','trooper')
ON CONFLICT (loot_table_id,item_template_id) DO NOTHING;

-- Upgrade only the untouched seed-23 starter binding on these two placements.
-- A custom list, a changed chance, or an edited veteran binding survives reseeds.
INSERT INTO npc_loot_tables(location_npc_id,loot_table_id,drop_chance_bp)
SELECT n.id,veteran.id,3000
FROM location_npcs n JOIN locations l ON l.id=n.location_id JOIN planets p ON p.id=l.planet_id
JOIN npc_templates template ON template.id=n.npc_template_id
CROSS JOIN loot_tables veteran
WHERE veteran.code='capital_veteran_16' AND n.code='normal' AND n.level=16 AND n.rank='normal'
  AND ((p.code='coruscant' AND l.code='workshop_quarter' AND template.code='rogue_loader')
    OR (p.code='dromund_kaas' AND l.code='quarry_trails' AND template.code='damaged_drill_droid'))
ON CONFLICT (location_npc_id) DO UPDATE
SET loot_table_id=EXCLUDED.loot_table_id,drop_chance_bp=EXCLUDED.drop_chance_bp
WHERE npc_loot_tables.loot_table_id=(SELECT id FROM loot_tables WHERE code='starter_armor_10')
  AND npc_loot_tables.drop_chance_bp=2000;
