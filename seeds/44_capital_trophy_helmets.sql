WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Шлем боевого наставника',       'battle-instructor-headgear',           '16141097966095390618'),
        ('sith_inquisitor', 'Шлем боевого разума',           'cerebral-battle-headgear',             '16140985139280575493'),
        ('imperial_agent',  'Противоосколочный шлем',        'flak-helmet-4',                        '16141171471125013069'),
        ('bounty_hunter',   'Взрывозащитный шлем',           'blastguard-helmet-4',                  '16141141989776850225'),
        ('jedi_knight',     'Шлем сокрушителя MK-2',         'decorated-pummelers-headgear-mk-2',    '16141177783790310326'),
        ('jedi_consular',   'Головной убор дуэлянта MK-2',   'decorated-duelists-headgear-mk-2',     '16140961469582559246'),
        ('smuggler',        'Головной убор наводчика MK-2',  'decorated-targeters-headgear-mk-2',    '16140922502657328964'),
        ('trooper',         'Шлем бластерного стрелка MK-2', 'decorated-boltblasters-helmet-mk-2',   '16141160756825812440')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            mastery, endurance, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_helmet_25', a.name, c.id, 'head', 25, 'prototype',
       'images/items/' || c.code || '_trophy_helmet_25.png', 4, 3, 6,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_strong_helmets_25', 'Трофейные шлемы столичных дроидов')
ON CONFLICT (code) DO NOTHING;

WITH helmets AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_helmet_25'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, h.id, 30 FROM helmets h CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, h.id, 1 FROM helmets h CROSS JOIN loot_tables lt WHERE lt.code = 'capital_strong_helmets_25'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 3500
FROM (VALUES
    ('coruscant', 'abandoned_factories', 'rogue_sentry'),
    ('dromund_kaas', 'forgotten_ruins', 'guardian_droid')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_strong_helmets_25'
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 28
ON CONFLICT (location_npc_id) DO NOTHING;
