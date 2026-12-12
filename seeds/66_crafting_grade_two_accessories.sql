-- Grade 2 accessories keep the same support professions as their grade 1 counterparts.
WITH materials(code, name, profession, reference) AS (VALUES
    ('augmentation_chip', 'Чип усиления', 'slicing', 'Augmentation%20Chip'),
    ('genetic_anomaly', 'Генетическая аномалия', 'bioanalysis', 'Genetic%20Anomaly'),
    ('molecular_programmer', 'Молекулярный программатор', 'diplomacy', 'Molecular%20Programmer'))
INSERT INTO craft_materials(code, name, profession_id, grade, source_url)
SELECT m.code, m.name, p.id, 2, 'https://swtorista.com/materials/#:~:text=' || m.reference
FROM materials m JOIN craft_professions p ON p.code=m.profession
ON CONFLICT (code) DO NOTHING;

WITH missions(material, name) AS (VALUES
    ('augmentation_chip', 'Заброшенный узел связи'),
    ('genetic_anomaly', 'Следы жизни в ледяной пещере'),
    ('molecular_programmer', 'Обмен с орбитальной клиникой'))
INSERT INTO craft_missions(code, name, material_id, grade, min_skill, price_credits, duration_seconds, min_yield, max_yield, discovery_bp)
SELECT 'collect_' || m.code, j.name, m.id, 2, 2, 15, 90, 2, 4, 500
FROM missions j JOIN craft_materials m ON m.code=j.material
ON CONFLICT (code) DO NOTHING;

WITH families(profession, name) AS (VALUES
    ('cybertech', 'Тактический ретранслятор'), ('biochem', 'Синаптический имплант')),
variants(source, mark, price, seconds) AS (VALUES
    ('trainer', ' МК-I', 15, 180), ('discovery', ' МК-II', 0, 210))
INSERT INTO craft_recipes(code, name, profession_id, source, grade, min_skill, price_credits, duration_seconds)
SELECT p.code || '_grade2_' || v.source, f.name || v.mark, p.id, v.source, 2, 2, v.price, v.seconds
FROM families f JOIN craft_professions p ON p.code=f.profession CROSS JOIN variants v
ON CONFLICT (code) DO NOTHING;

WITH ingredients(profession, material, base_quantity, rare_quantity) AS (VALUES
    ('cybertech', 'bronzium', 3, 6), ('cybertech', 'augmentation_chip', 2, 4), ('cybertech', 'power_tube', 1, 1),
    ('biochem', 'genetic_anomaly', 3, 6), ('biochem', 'molecular_programmer', 2, 4), ('biochem', 'alien_blood', 1, 1))
INSERT INTO craft_recipe_ingredients(recipe_id, material_id, quantity)
SELECT r.id, m.id, CASE r.source WHEN 'trainer' THEN i.base_quantity ELSE i.rare_quantity END
FROM ingredients i JOIN craft_materials m ON m.code=i.material
JOIN craft_recipes r ON r.code IN (i.profession || '_grade2_trainer', i.profession || '_grade2_discovery')
ON CONFLICT (recipe_id, material_id) DO NOTHING;

-- Match the existing appearance for each profession and quality. Each craft produces one item.
WITH models(class_code, callsign) AS (VALUES
    ('sith_warrior', 'Натиск'), ('sith_inquisitor', 'Молния'),
    ('jedi_knight', 'Оплот'), ('jedi_consular', 'Равновесие'),
    ('bounty_hunter', 'Следопыт'), ('imperial_agent', 'Тень'),
    ('trooper', 'Авангард'), ('smuggler', 'Вольный курс')),
variants(profession, source, title, mark, slot, quality, mastery, endurance, power) AS (VALUES
    ('cybertech', 'trainer',   'Тактический ретранслятор', 'МК-I',  'ear',     'prototype', 3, 0, 4),
    ('cybertech', 'discovery', 'Тактический ретранслятор', 'МК-II', 'ear',     'artifact',  4, 0, 4),
    ('biochem',   'trainer',   'Синаптический имплант',    'МК-I',  'implant', 'prototype', 4, 3, 0),
    ('biochem',   'discovery', 'Синаптический имплант',    'МК-II', 'implant', 'artifact',  4, 4, 0))
INSERT INTO item_templates(code, name, description, class_id, slot, required_level, quality, icon,
                           mastery, endurance, power, source_url, source_id)
SELECT 'craft_' || r.code || '_' || c.code, v.title || ' «' || m.callsign || '» ' || v.mark,
       'Изготовлено по ремесленной схеме второго грейда.', c.id, v.slot, 20, v.quality, model.icon,
       v.mastery, v.endurance, v.power, model.source_url, model.source_id
FROM models m JOIN classes c ON c.code=m.class_code
CROSS JOIN variants v
JOIN craft_recipes r ON r.code=v.profession || '_grade2_' || v.source
JOIN item_templates model ON model.code='craft_' || v.profession || '_' || v.source || '_' || c.code
ON CONFLICT (code) DO NOTHING;

INSERT INTO craft_recipe_outputs(recipe_id, item_template_id)
SELECT r.id, t.id FROM craft_recipes r CROSS JOIN classes c
JOIN item_templates t ON t.class_id=c.id
WHERE r.code IN ('cybertech_grade2_trainer', 'cybertech_grade2_discovery', 'biochem_grade2_trainer', 'biochem_grade2_discovery')
  AND t.code='craft_' || r.code || '_' || c.code
ON CONFLICT (recipe_id, item_template_id) DO NOTHING;
