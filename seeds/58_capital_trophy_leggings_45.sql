WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Тяжёлые экзоскелетные поножи',                       'heavy-exoskeletal-greaves',                 '16141026315218864258'),
        ('sith_inquisitor', 'Нижняя роба из зейдской ткани',                      'zeyd-cloth-lower-robe',                     '16140920083775449274'),
        ('imperial_agent',  'Штурмовые поножи из циридия',                        'ciridium-onslaught-leggings',               '16140924032753242757'),
        ('bounty_hunter',   'Взрывозащитные поножи MKII',                         'blastguard-greaves-mkii-2',                 '16141149246562109804'),
        ('jedi_knight',     'Кристаллические поножи сокрушителя MK-2',            'crystalline-pummelers-greaves-mk-2',        '16141169295249081427'),
        ('jedi_consular',   'Кристаллическая нижняя роба владыки Силы MK-2',      'crystalline-force-lords-lower-robe-mk-2',   '16141023636772841252'),
        ('smuggler',        'Кристаллические поножи наводчика MK-2',              'crystalline-targeters-leggings-mk-2',       '16141155376574355787'),
        ('trooper',         'Кристаллические набедренники бластерного стрелка MK-2', 'crystalline-boltblasters-legplates-mk-2', '16140964866243551836')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            endurance, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_legs_45', a.name, c.id, 'legs', 45, 'prototype',
       'images/items/' || c.code || '_trophy_legs_45.png', 12, 24,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_trophy_legs_45', 'Трофейные поножи из Глубин нижнего города и Запечатанного святилища')
ON CONFLICT (code) DO NOTHING;

WITH leggings AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_legs_45'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, g.id, 65 FROM leggings g CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, g.id, 1 FROM leggings g CROSS JOIN loot_tables lt WHERE lt.code = 'capital_trophy_legs_45'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 1500
FROM (VALUES
    ('coruscant', 'deep_underlevels', 'tunnel_beast'),
    ('dromund_kaas', 'sealed_sanctum', 'guardian_droid')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_trophy_legs_45'
WHERE n.code = 'normal' AND n.rank = 'normal' AND n.level = 46
ON CONFLICT (location_npc_id) DO NOTHING;
