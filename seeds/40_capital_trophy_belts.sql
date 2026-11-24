WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Пояс оплота',             'aftermarket-bulwarks-belt-mk-2',     '16141110627589782563'),
        ('sith_inquisitor', 'Пояс владыки Силы',       'aftermarket-force-lords-belt-mk-2',  '16141115603894563933'),
        ('imperial_agent',  'Тактический пояс наводчика', 'aftermarket-targeters-belt-mk-2', '16141096030285901950'),
        ('bounty_hunter',   'Пояс бластерного стрелка', 'aftermarket-boltblasters-belt-mk-2', '16141085048564146626'),
        ('jedi_knight',     'Пояс сокрушителя',        'aftermarket-pummelers-belt-mk-2',    '16140923231039272747'),
        ('jedi_consular',   'Пояс дуэлянта',           'aftermarket-duelists-belt-mk-2',     '16140921747474185016'),
        ('smuggler',        'Пояс меткого стрелка',    'decorated-targeters-belt-mk-2',      '16141048211686839013'),
        ('trooper',         'Пояс штурмовика',         'decorated-boltblasters-belt-mk-2',   '16141088323439129704')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            endurance, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_belt_20', a.name, c.id, 'waist', 20, 'prototype',
       'images/items/' || c.code || '_trophy_belt_20.png', 5, 8,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_strong_belts_20', 'Трофейные пояса столичных районов')
ON CONFLICT (code) DO NOTHING;

WITH belts AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_belt_20'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, b.id, 20 FROM belts b CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, b.id, 1 FROM belts b CROSS JOIN loot_tables lt WHERE lt.code = 'capital_strong_belts_20'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 3500
FROM (VALUES
    ('coruscant', 'lower_markets', 'hired_sharpshooter'),
    ('dromund_kaas', 'storm_marshes', 'jungle_predator')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_strong_belts_20'
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 23
ON CONFLICT (location_npc_id) DO NOTHING;
