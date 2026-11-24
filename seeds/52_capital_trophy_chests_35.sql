WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Военный мундир',               'military-suit-2',        '16140978575682663698'),
        ('sith_inquisitor', 'Парчовое одеяние',             'brocart-coat-2',         '16141152977492820111'),
        ('imperial_agent',  'Кираса с лакированной сеткой', 'lacquer-mesh-cuirass-3', '16141059863146659912'),
        ('bounty_hunter',   'Пласталевая кираса',           'plasteel-cuirass-2',     '16140966576162917439'),
        ('jedi_knight',     'Штурмовая броня',              'assault-armor-4',        '16141115297610562306'),
        ('jedi_consular',   'Сенаторское одеяние',          'senators-coat-2',        '16141155176516042213'),
        ('smuggler',        'Кираса с накладками',          'banded-cuirass-2',       '16141048868030394702'),
        ('trooper',         'Боевая броня',                 'battle-armor-4',         '16140964377139661145')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            mastery, endurance, power, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_chest_35', a.name, c.id, 'chest', 35, 'prototype',
       'images/items/' || c.code || '_trophy_chest_35.png', 13, 15, 4, 46,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_strong_chests_35', 'Трофейные нагрудники подуровней и катакомб')
ON CONFLICT (code) DO NOTHING;

WITH chests AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_chest_35'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, c.id, 50 FROM chests c CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, c.id, 1 FROM chests c CROSS JOIN loot_tables lt WHERE lt.code = 'capital_strong_chests_35'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 3500
FROM (VALUES
    ('coruscant', 'power_sublevels', 'gang_enforcer'),
    ('dromund_kaas', 'ancient_catacombs', 'guardian_droid')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_strong_chests_35'
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 38
ON CONFLICT (location_npc_id) DO NOTHING;
