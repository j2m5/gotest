WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Наручи латника',               'bracemans-armguards-4',      '16141115813779303900'),
        ('sith_inquisitor', 'Манжеты кормчего',             'helsmans-cuffs',             '16141048325586114285'),
        ('imperial_agent',  'Наручи с лакированной сеткой', 'lacquer-mesh-wristguards-4', '16141039190946259538'),
        ('bounty_hunter',   'Наручи коммандос',             'commando-bracers-3',         '16141113195757120074'),
        ('jedi_knight',     'Штурмовые наручи',             'assault-bracers-2',          '16141011864796639596'),
        ('jedi_consular',   'Сенаторские манжеты',          'senators-cuffs',             '16141043927540562821'),
        ('smuggler',        'Боевые наручи',                'combat-bracers-3',           '16141039190945724381'),
        ('trooper',         'Пласталевые наручи',           'plasteel-vambraces-4',       '16141093404548460587')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            endurance, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_wrists_40', a.name, c.id, 'wrists', 40, 'prototype',
       'images/items/' || c.code || '_trophy_wrists_40.png', 10, 20,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_trophy_wrists_40', 'Трофейные наручи закрытых секторов и ритуальных площадок')
ON CONFLICT (code) DO NOTHING;

WITH wrists AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_wrists_40'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, w.id, 55 FROM wrists w CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, w.id, 1 FROM wrists w CROSS JOIN loot_tables lt WHERE lt.code = 'capital_trophy_wrists_40'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 1000
FROM (VALUES
    ('coruscant', 'sealed_sectors', 'tunnel_beast'),
    ('dromund_kaas', 'ritual_grounds', 'secret_cultist')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_trophy_wrists_40'
WHERE n.code = 'normal' AND n.rank = 'normal' AND n.level = 41
ON CONFLICT (location_npc_id) DO NOTHING;
