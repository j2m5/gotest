-- Grade 2 weapon-making uses one gemstone or alloy kept from grade 1.
WITH materials(code, name, profession, slug) AS (VALUES
    ('nextor', 'Кристалл некстор', 'archaeology', 'nextor-crystal'),
    ('marilite', 'Марилит', 'treasure_hunting', 'marilite'),
    ('bronzium', 'Бронзиум', 'scavenging', 'bronzium'),
    ('plastifiber', 'Пластиволокно', 'investigation', 'plastifiber'))
INSERT INTO craft_materials(code, name, profession_id, grade, source_url)
SELECT m.code, m.name, p.id, 2, 'https://swtor.jedipedia.net/en/itm/' || m.slug
FROM materials m JOIN craft_professions p ON p.code=m.profession
ON CONFLICT (code) DO NOTHING;

WITH missions(material, name) AS (VALUES
    ('nextor', 'Кристаллы затопленной штольни'),
    ('marilite', 'Драгоценности с затонувшего транспорта'),
    ('bronzium', 'Разбор обшивки грузового челнока'),
    ('plastifiber', 'След пропавшего полимера'))
INSERT INTO craft_missions(code, name, material_id, grade, min_skill, price_credits, duration_seconds, min_yield, max_yield, discovery_bp)
SELECT 'collect_' || m.code, j.name, m.id, 2, 2, 15, 90, 2, 4, 500
FROM missions j JOIN craft_materials m ON m.code=j.material
ON CONFLICT (code) DO NOTHING;

WITH families(profession, name) AS (VALUES
    ('artifice', 'Тактический световой меч'), ('armstech', 'Тактическое стрелковое оружие')),
variants(source, mark, price, seconds) AS (VALUES
    ('trainer', ' МК-I', 15, 150), ('discovery', ' МК-II', 0, 180))
INSERT INTO craft_recipes(code, name, profession_id, source, grade, min_skill, price_credits, duration_seconds)
SELECT p.code || '_grade2_' || v.source, f.name || v.mark, p.id, v.source, 2, 2, v.price, v.seconds
FROM families f JOIN craft_professions p ON p.code=f.profession CROSS JOIN variants v
ON CONFLICT (code) DO NOTHING;

WITH ingredients(profession, material, base_quantity, rare_quantity) AS (VALUES
    ('artifice', 'nextor', 3, 6), ('artifice', 'marilite', 2, 4), ('artifice', 'fire_node', 1, 1),
    ('armstech', 'bronzium', 3, 6), ('armstech', 'plastifiber', 2, 4), ('armstech', 'nylasteel', 1, 1))
INSERT INTO craft_recipe_ingredients(recipe_id, material_id, quantity)
SELECT r.id, m.id, CASE r.source WHEN 'trainer' THEN i.base_quantity ELSE i.rare_quantity END
FROM ingredients i JOIN craft_materials m ON m.code=i.material
JOIN craft_recipes r ON r.code IN (i.profession || '_grade2_trainer', i.profession || '_grade2_discovery')
ON CONFLICT (recipe_id, material_id) DO NOTHING;

WITH models(class_code, profession, name) AS (VALUES
    ('sith_warrior', 'artifice', 'Дуэльный меч легионера'),
    ('sith_inquisitor', 'artifice', 'Двуклинковый меч заклинателя'),
    ('jedi_knight', 'artifice', 'Световой меч дозорного'),
    ('jedi_consular', 'artifice', 'Двуклинковый меч миротворца'),
    ('imperial_agent', 'armstech', 'Снайперская винтовка наблюдателя'),
    ('bounty_hunter', 'armstech', 'Тяжёлый бластер ловчего'),
    ('smuggler', 'armstech', 'Бластер корсара'),
    ('trooper', 'armstech', 'Штурмовая винтовка десантника'))
INSERT INTO item_templates(code, name, description, class_id, slot, required_level, quality, icon,
                           weapon_damage, force_tech_power, source_url, source_id)
SELECT 'craft_' || r.code || '_' || c.code, m.name || CASE r.source WHEN 'trainer' THEN ' МК-I' ELSE ' МК-II' END,
       'Изготовлено по оружейной схеме второго грейда.', c.id, 'main_hand', 15,
       CASE r.source WHEN 'trainer' THEN 'prototype' ELSE 'artifact' END, trophy.icon,
       CASE r.source WHEN 'trainer' THEN 12 ELSE 13 END, CASE r.source WHEN 'trainer' THEN 24 ELSE 26 END,
       trophy.source_url, trophy.source_id
FROM models m JOIN classes c ON c.code=m.class_code
JOIN item_templates trophy ON trophy.code=m.class_code || '_trophy_weapon_15'
JOIN craft_recipes r ON r.code IN (m.profession || '_grade2_trainer', m.profession || '_grade2_discovery')
ON CONFLICT (code) DO NOTHING;

INSERT INTO craft_recipe_outputs(recipe_id, item_template_id)
SELECT r.id, t.id FROM craft_recipes r CROSS JOIN classes c
JOIN item_templates t ON t.class_id=c.id
WHERE r.code IN ('artifice_grade2_trainer', 'artifice_grade2_discovery', 'armstech_grade2_trainer', 'armstech_grade2_discovery')
  AND t.code='craft_' || r.code || '_' || c.code
ON CONFLICT (recipe_id, item_template_id) DO NOTHING;
