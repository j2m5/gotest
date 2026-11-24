WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Перчатки стремительного правосудия', 'agile-judgment-gloves',       '16141148029372952487'),
        ('sith_inquisitor', 'Обмотки окутывающей Силы',           'enshrouding-force-handwraps', '16140923772986931698'),
        ('imperial_agent',  'Перчатки с накладками',              'banded-handgear-4',           '16141175114701659416'),
        ('bounty_hunter',   'Взрывозащитные рукавицы',            'blastguard-gauntlets',        '16141028579662950743'),
        ('jedi_knight',     'Рукавицы неистового натиска',        'rampage-assault-handgear',    '16141012109819588017'),
        ('jedi_consular',   'Обмотки ясной защиты',               'lucid-defense-handwraps',     '16141109689900938368'),
        ('smuggler',        'Перчатки рейнджера сектора',         'sector-rangers-handgear-2',   '16141034377213103612'),
        ('trooper',         'Боевые рукавицы',                    'battle-gauntlets-2',          '16141032977709435531')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            mastery, endurance, power, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_gloves_30', a.name, c.id, 'hands', 30, 'prototype',
       'images/items/' || c.code || '_trophy_gloves_30.png', 8, 9, 3, 24,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_strong_gloves_30', 'Трофейные перчатки стрелка и дезертира')
ON CONFLICT (code) DO NOTHING;

WITH gloves AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_gloves_30'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, g.id, 40 FROM gloves g CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, g.id, 1 FROM gloves g CROSS JOIN loot_tables lt WHERE lt.code = 'capital_strong_gloves_30'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 3500
FROM (VALUES
    ('coruscant', 'transit_tunnels', 'hired_sharpshooter'),
    ('dromund_kaas', 'shadow_gorges', 'imperial_deserter')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_strong_gloves_30'
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 33
ON CONFLICT (location_npc_id) DO NOTHING;
