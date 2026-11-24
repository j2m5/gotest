WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior',     'Наручи послушника',     'initiates-offense-armguards', '16140997313348677534'),
        ('sith_inquisitor',  'Повязки аколита',       'acolytes-offense-bracers-2',  '16141105709112190351'),
        ('imperial_agent',   'Манжеты оперативника',  'scouts-offense-bracers',      '16140999551104834723'),
        ('bounty_hunter',    'Наручи наёмника',       'trainees-offense-bracers',    '16140990585825344209'),
        ('jedi_knight',      'Наручи падавана',       'initiates-offense-armguards', '16140997313348677534'),
        ('jedi_consular',    'Повязки ученика Силы',  'acolytes-offense-bracers-2',  '16141105709112190351'),
        ('smuggler',         'Манжеты авантюриста',   'scouts-offense-bracers',      '16140999551104834723'),
        ('trooper',          'Наручи новобранца',     'trainees-offense-bracers',    '16140990585825344209')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            endurance, armor_rating, source_url, source_id)
SELECT c.code || '_trophy_wrists_15', a.name, c.id, 'wrists', 15, 'prototype',
       'images/items/' || c.code || '_trophy_wrists_15.png', 6, 12,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_strong_wrists_15', 'Трофейные наручи столичных районов')
ON CONFLICT (code) DO NOTHING;

WITH wrists AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_wrists_15'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, w.id, 12 FROM wrists w CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT l.id, w.id, 1 FROM wrists w CROSS JOIN loot_tables l WHERE l.code = 'capital_strong_wrists_15'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, w.id, 3500
FROM (VALUES
    ('coruscant', 'workshop_quarter', 'gang_enforcer'),
    ('dromund_kaas', 'quarry_trails', 'imperial_deserter')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN location_npcs n ON n.location_id = l.id
JOIN npc_templates t ON t.id = n.npc_template_id AND t.code = target.template_code
JOIN loot_tables w ON w.code = 'capital_strong_wrists_15'
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 18
-- Replace the stock 35% armor binding; preserve customized lists and chances.
ON CONFLICT (location_npc_id) DO UPDATE SET loot_table_id = EXCLUDED.loot_table_id
WHERE npc_loot_tables.loot_table_id = (SELECT id FROM loot_tables WHERE code = 'starter_armor_10')
  AND npc_loot_tables.drop_chance_bp = 3500;
