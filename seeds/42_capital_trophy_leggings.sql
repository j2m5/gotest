WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Дюраниевые поножи',            'duranium-greaves-3',                    '16141104250553360398'),
        ('sith_inquisitor', 'Подол мантии владыки Силы',    'decorated-force-lords-lower-robe-mk-2', '16141015812693766217'),
        ('imperial_agent',  'Поножи из волоконной сетки',   'fiber-mesh-leggings',                   '16141029640283658880'),
        ('bounty_hunter',   'Взрывозащитные поножи',        'blastguard-greaves-4',                  '16141151445585515050'),
        ('jedi_knight',     'Поножи сокрушителя',           'decorated-pummelers-greaves-mk-2',      '16141123774398964263'),
        ('jedi_consular',   'Подол мантии дуэлянта',        'decorated-duelists-lower-robe-mk-2-2',  '16141083371515662877'),
        ('smuggler',        'Брюки меткого стрелка',        'decorated-targeters-leggings-mk-2',     '16141000711889690236'),
        ('trooper',         'Штурмовые набедренники',       'decorated-boltblasters-legplates-mk-2', '16140994577443376985')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            endurance, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_legs_25', a.name, c.id, 'legs', 25, 'prototype',
       'images/items/' || c.code || '_trophy_legs_25.png', 5, 10,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_trophy_legs_25', 'Трофейные поножи столичных районов')
ON CONFLICT (code) DO NOTHING;

WITH leggings AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_legs_25'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, g.id, 25 FROM leggings g CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, g.id, 1 FROM leggings g CROSS JOIN loot_tables lt WHERE lt.code = 'capital_trophy_legs_25'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 1000
FROM (VALUES
    ('coruscant', 'abandoned_factories', 'rogue_loader'),
    ('dromund_kaas', 'forgotten_ruins', 'tomb_raider')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_trophy_legs_25'
WHERE n.code = 'normal' AND n.rank = 'normal' AND n.level = 26
ON CONFLICT (location_npc_id) DO NOTHING;
