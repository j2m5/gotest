-- Level-seven merchant armor. The eight classes share a stat budget and use
-- their own appearance from the referenced SWTOR item.
WITH appearances(class_code, name, source_slug, source_id) AS (
    VALUES
        ('sith_warrior',    'Жилет ситха-налётчика',       'sith-assailants-vest',       '16141167593244854327'),
        ('sith_inquisitor', 'Одеяние тёмного адепта',      'adepts-robe',                '16141178467994755809'),
        ('imperial_agent',  'Куртка клана Фаатры',         'faathra-clan-jacket',        '16141049766269697007'),
        ('bounty_hunter',   'Нагрудник охотника с Нал-Хатты', 'huttese-hunters-chestplate', '16140960623061967126'),
        ('jedi_knight',     'Жилет храмового стража',      'temple-watchmans-vest',      '16141140105454167730'),
        ('jedi_consular',   'Роба адепта Силы',            'adepts-robe',                '16141178467994755809'),
        ('smuggler',        'Куртка караванщика',          'caravaner-jacket',           '16140966140263491110'),
        ('trooper',         'Броня гарнизонного стража',   'fort-guards-body-armor',     '16140910319419343323')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            mastery, endurance, power, armor_rating, source_url, source_id)
SELECT c.code || '_field_chest', a.name, c.id, 'chest', 7, 'premium',
       'images/items/' || c.code || '_field_chest.png', 4, 8, 1, 24,
       'https://swtor.jedipedia.net/en/itm/' || a.source_slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

WITH chests AS (
    SELECT m.id AS merchant_id, t.id AS item_template_id
    FROM merchants m CROSS JOIN classes c
    JOIN item_templates t ON t.code = c.code || '_field_chest'
    WHERE m.code = 'equipment'
      AND c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), offers AS (
    INSERT INTO merchant_offers (merchant_id, item_template_id, price_credits)
    SELECT merchant_id, item_template_id, 20 FROM chests
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
SELECT merchant_id, item_template_id, 5 FROM chests
ON CONFLICT (merchant_id, item_template_id) DO NOTHING;
