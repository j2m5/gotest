WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Военные сапоги',               'military-footgear-3',      '16141119317552570763'),
        ('sith_inquisitor', 'Парчовые сапоги',              'brocart-footwear',         '16140907945179889090'),
        ('imperial_agent',  'Сапоги с лакированной сеткой', 'lacquer-mesh-longboots-2', '16140996582968275329'),
        ('bounty_hunter',   'Пласталевые сапоги',           'plasteel-treads',          '16140912252278729163'),
        ('jedi_knight',     'Штурмовые сапоги',             'assault-boots-4',          '16141100592565072017'),
        ('jedi_consular',   'Сенаторские туфли',            'senators-shoes',           '16140905746156633636'),
        ('smuggler',        'Сапоги с накладками',          'banded-longboots-2',       '16141003180038045651'),
        ('trooper',         'Боевые сапоги',                'battle-treads',            '16140914451301985569')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            mastery, endurance, power, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_boots_35', a.name, c.id, 'feet', 35, 'prototype',
       'images/items/' || c.code || '_trophy_boots_35.png', 8, 10, 3, 26,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_trophy_boots_35', 'Трофейные сапоги подуровней и катакомб')
ON CONFLICT (code) DO NOTHING;

WITH boots AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_boots_35'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, b.id, 45 FROM boots b CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, b.id, 1 FROM boots b CROSS JOIN loot_tables lt WHERE lt.code = 'capital_trophy_boots_35'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 1000
FROM (VALUES
    ('coruscant', 'power_sublevels', 'rogue_sentry'),
    ('dromund_kaas', 'ancient_catacombs', 'tomb_raider')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_trophy_boots_35'
WHERE n.code = 'normal' AND n.rank = 'normal' AND n.level = 36
ON CONFLICT (location_npc_id) DO NOTHING;
