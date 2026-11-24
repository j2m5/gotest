WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Боевой шлем',                                      'combat-headgear-2',                          '16140992283401613793'),
        ('sith_inquisitor', 'Головной убор из зейдской ткани',                   'zeyd-cloth-cap',                             '16140914516648795159'),
        ('imperial_agent',  'Штурмовой шлем из циридия',                        'ciridium-onslaught-headgear',                '16141116304696846289'),
        ('bounty_hunter',   'Взрывозащитный шлем MKII',                         'blastguard-helmet-mkii-2',                   '16140994655217400155'),
        ('jedi_knight',     'Кристаллический шлем сокрушителя MK-2',             'crystalline-pummelers-headgear-mk-2',        '16141082577712222386'),
        ('jedi_consular',   'Кристаллический головной убор владыки Силы MK-2',   'crystalline-force-lords-headgear-mk-2',      '16140912739199945949'),
        ('smuggler',        'Кристаллический головной убор наводчика MK-2',      'crystalline-targeters-headgear-mk-2',        '16141077177926484481'),
        ('trooper',         'Кристаллический шлем бластерного стрелка MK-2',     'crystalline-boltblasters-helmet-mk-2',       '16141157127675231645')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            mastery, endurance, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_helmet_45', a.name, c.id, 'head', 45, 'prototype',
       'images/items/' || c.code || '_trophy_helmet_45.png', 7, 5, 10,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_strong_helmets_45', 'Трофейные шлемы Главаря банды и Адепта тайного культа')
ON CONFLICT (code) DO NOTHING;

WITH helmets AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_helmet_45'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, h.id, 70 FROM helmets h CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, h.id, 1 FROM helmets h CROSS JOIN loot_tables lt WHERE lt.code = 'capital_strong_helmets_45'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 3500
FROM (VALUES
    ('coruscant', 'deep_underlevels', 'gang_leader'),
    ('dromund_kaas', 'sealed_sanctum', 'secret_cultist')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_strong_helmets_45'
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 48
ON CONFLICT (location_npc_id) DO NOTHING;
