WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Пояс латника',               'bracemans-belt',       '16140903807259167184'),
        ('sith_inquisitor', 'Кушак Норриса',              'norris-sash',          '16140941093604767615'),
        ('imperial_agent',  'Пояс с лакированной сеткой', 'lacquer-mesh-belt-4',  '16141054166853766553'),
        ('bounty_hunter',   'Пояс коммандос',             'commando-girdle-2',    '16141102103418201504'),
        ('jedi_knight',     'Штурмовой пояс',             'assault-belt',         '16141001904565830748'),
        ('jedi_consular',   'Кушак из зейдской ткани',    'zeyd-cloth-sash',      '16140936695557304687'),
        ('smuggler',        'Боевой пояс',                'combat-belt-3',        '16141036574667234626'),
        ('trooper',         'Пласталевый пояс',           'plasteel-girdle-3',    '16141117496581615789')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            endurance, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_belt_40', a.name, c.id, 'waist', 40, 'prototype',
       'images/items/' || c.code || '_trophy_belt_40.png', 10, 20,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_strong_belts_40', 'Трофейные пояса дроидов из Закрытых секторов и с Ритуальных площадок')
ON CONFLICT (code) DO NOTHING;

WITH belts AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_belt_40'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, b.id, 60 FROM belts b CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, b.id, 1 FROM belts b CROSS JOIN loot_tables lt WHERE lt.code = 'capital_strong_belts_40'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 3500
FROM (VALUES
    ('coruscant', 'sealed_sectors', 'rogue_sentry'),
    ('dromund_kaas', 'ritual_grounds', 'guardian_droid')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_strong_belts_40'
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 43
ON CONFLICT (location_npc_id) DO NOTHING;
