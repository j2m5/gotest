-- Both armor professions use the same underworld metal and keep one unit of grade 1 terenthium.
INSERT INTO craft_materials(code, name, profession_id, grade, source_url)
SELECT 'mullinine', 'Муллинин', id, 2, 'https://swtor.jedipedia.net/en/itm/mullinine'
FROM craft_professions WHERE code='underworld_trading'
ON CONFLICT (code) DO NOTHING;

INSERT INTO craft_missions(code, name, material_id, grade, min_skill, price_credits, duration_seconds, min_yield, max_yield, discovery_bp)
SELECT 'collect_mullinine', 'Сделка на ночном рынке', id, 2, 2, 15, 90, 2, 4, 500
FROM craft_materials WHERE code='mullinine'
ON CONFLICT (code) DO NOTHING;

WITH families(profession, name) AS (VALUES
    ('armormech', 'Тактический нагрудник'), ('synthweaving', 'Защитное облачение')),
variants(source, mark, price, seconds) AS (VALUES
    ('trainer', ' МК-I', 15, 180), ('discovery', ' МК-II', 0, 210))
INSERT INTO craft_recipes(code, name, profession_id, source, grade, min_skill, price_credits, duration_seconds)
SELECT p.code || '_grade2_' || v.source, f.name || v.mark, p.id, v.source, 2, 2, v.price, v.seconds
FROM families f JOIN craft_professions p ON p.code=f.profession CROSS JOIN variants v
ON CONFLICT (code) DO NOTHING;

WITH ingredients(profession, material, base_quantity, rare_quantity) AS (VALUES
    ('armormech', 'bronzium', 3, 6), ('armormech', 'mullinine', 2, 4), ('armormech', 'terenthium', 1, 1),
    ('synthweaving', 'nextor', 3, 6), ('synthweaving', 'mullinine', 2, 4), ('synthweaving', 'terenthium', 1, 1))
INSERT INTO craft_recipe_ingredients(recipe_id, material_id, quantity)
SELECT r.id, m.id, CASE r.source WHEN 'trainer' THEN i.base_quantity ELSE i.rare_quantity END
FROM ingredients i JOIN craft_materials m ON m.code=i.material
JOIN craft_recipes r ON r.code IN (i.profession || '_grade2_trainer', i.profession || '_grade2_discovery')
ON CONFLICT (recipe_id, material_id) DO NOTHING;

WITH models(class_code, profession, name) AS (VALUES
    ('sith_warrior', 'synthweaving', 'Кираса легионера'),
    ('sith_inquisitor', 'synthweaving', 'Одеяние заклинателя'),
    ('jedi_knight', 'synthweaving', 'Туника дозорного'),
    ('jedi_consular', 'synthweaving', 'Мантия миротворца'),
    ('imperial_agent', 'armormech', 'Бронежилет наблюдателя'),
    ('bounty_hunter', 'armormech', 'Панцирь ловчего'),
    ('smuggler', 'armormech', 'Куртка корсара'),
    ('trooper', 'armormech', 'Нагрудник десантника')),
variants(source, mark, quality, endurance, armor_rating) AS (VALUES
    ('trainer', ' МК-I', 'prototype', 14, 43), ('discovery', ' МК-II', 'artifact', 15, 44))
INSERT INTO item_templates(code, name, description, class_id, slot, required_level, quality, icon,
                           mastery, endurance, power, armor_rating, source_url, source_id)
SELECT 'craft_' || r.code || '_' || c.code, m.name || v.mark,
       'Изготовлено по схеме брони второго грейда.', c.id, 'chest', 20, v.quality, model.icon,
       12, v.endurance, 3, v.armor_rating, model.source_url, model.source_id
FROM models m JOIN classes c ON c.code=m.class_code
JOIN item_templates model ON model.code=c.code || '_field_chest'
CROSS JOIN variants v
JOIN craft_recipes r ON r.code=m.profession || '_grade2_' || v.source
ON CONFLICT (code) DO NOTHING;

INSERT INTO craft_recipe_outputs(recipe_id, item_template_id)
SELECT r.id, t.id FROM craft_recipes r CROSS JOIN classes c
JOIN item_templates t ON t.class_id=c.id
WHERE r.code IN ('armormech_grade2_trainer', 'armormech_grade2_discovery', 'synthweaving_grade2_trainer', 'synthweaving_grade2_discovery')
  AND t.code='craft_' || r.code || '_' || c.code
ON CONFLICT (recipe_id, item_template_id) DO NOTHING;
