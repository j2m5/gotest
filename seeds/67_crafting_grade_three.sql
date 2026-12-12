-- Each route keeps the same two support skills as grades 1 and 2.
WITH materials(code, name, profession, reference) AS (VALUES
    ('opila', 'Кристалл опила', 'archaeology', 'Opila Crystal'),
    ('tatooine_flamegem', 'Огнекамень Татуина', 'treasure_hunting', 'Tatooine Flamegem'),
    ('phobium', 'Фобиум', 'scavenging', 'Phobium'),
    ('ceraglass', 'Керастекло', 'investigation', 'Ceraglass'),
    ('xonolite', 'Ксонолит', 'underworld_trading', 'Xonolite'),
    ('power_capacitor', 'Силовой конденсатор', 'slicing', 'Power Capacitor'),
    ('bio_energy_cell', 'Образец биоэнергетической клетки', 'bioanalysis', 'Bio-Energy Cell Sample'),
    ('bioelectric_toxin', 'Биоэлектрический токсин', 'diplomacy', 'Bioelectric Toxin'))
INSERT INTO craft_materials(code, name, profession_id, grade, source_url)
SELECT m.code, m.name, p.id, 3, 'https://swtorista.com/materials/#:~:text=' || replace(m.reference, ' ', '%20')
FROM materials m JOIN craft_professions p ON p.code=m.profession
ON CONFLICT (code) DO NOTHING;

WITH missions(material, name) AS (VALUES
    ('opila', 'Кристаллы под руинами святилища'),
    ('tatooine_flamegem', 'Клад в Море Дюн'),
    ('phobium', 'Обломки фрегата на орбите'),
    ('ceraglass', 'По следам пропавшего патента'),
    ('xonolite', 'Контрабанда из доков Нар-Шаддаа'),
    ('power_capacitor', 'Взлом сети резервного питания'),
    ('bio_energy_cell', 'Светящиеся грибы Альдераана'),
    ('bioelectric_toxin', 'Переговоры с исследовательской станцией'))
INSERT INTO craft_missions(code, name, material_id, grade, min_skill, price_credits, duration_seconds, min_yield, max_yield, discovery_bp)
SELECT 'collect_' || m.code, j.name, m.id, 3, 3, 25, 120, 2, 4, 500
FROM missions j JOIN craft_materials m ON m.code=j.material AND m.grade=3
ON CONFLICT (code) DO NOTHING;

WITH families(profession, name, seconds) AS (VALUES
    ('artifice', 'Световой меч авангарда', 210),
    ('armstech', 'Стрелковое оружие авангарда', 210),
    ('armormech', 'Экспедиционный нагрудник', 240),
    ('synthweaving', 'Экспедиционное облачение', 240),
    ('cybertech', 'Фазовый ретранслятор', 240),
    ('biochem', 'Нейронный имплант', 240)),
variants(source, mark, price, extra_seconds) AS (VALUES
    ('trainer', ' МК-I', 25, 0), ('discovery', ' МК-II', 0, 30))
INSERT INTO craft_recipes(code, name, profession_id, source, grade, min_skill, price_credits, duration_seconds)
SELECT p.code || '_grade3_' || v.source, f.name || v.mark, p.id, v.source, 3, 3, v.price, f.seconds+v.extra_seconds
FROM families f JOIN craft_professions p ON p.code=f.profession CROSS JOIN variants v
ON CONFLICT (code) DO NOTHING;

-- One unit of the previous grade's primary material is needed for either quality.
WITH routes(profession, main, secondary, prior) AS (VALUES
    ('artifice', 'opila', 'tatooine_flamegem', 'nextor'),
    ('armstech', 'phobium', 'ceraglass', 'bronzium'),
    ('armormech', 'phobium', 'xonolite', 'bronzium'),
    ('synthweaving', 'opila', 'xonolite', 'nextor'),
    ('cybertech', 'phobium', 'power_capacitor', 'bronzium'),
    ('biochem', 'bio_energy_cell', 'bioelectric_toxin', 'genetic_anomaly'))
INSERT INTO craft_recipe_ingredients(recipe_id, material_id, quantity)
SELECT r.id, m.id, CASE r.source WHEN 'trainer' THEN i.base_qty ELSE i.rare_qty END
FROM routes f
CROSS JOIN LATERAL (VALUES (f.main, 4, 8), (f.secondary, 3, 6), (f.prior, 1, 1)) i(material, base_qty, rare_qty)
JOIN craft_materials m ON m.code=i.material
JOIN craft_recipes r ON r.code IN (f.profession || '_grade3_trainer', f.profession || '_grade3_discovery')
ON CONFLICT (recipe_id, material_id) DO NOTHING;

WITH models(class_code, force_user, weapon, chest, callsign) AS (VALUES
    ('sith_warrior', true, 'Световой меч завоевателя', 'Кираса завоевателя', 'Натиск'),
    ('sith_inquisitor', true, 'Двуклинковый меч прорицателя', 'Одеяние прорицателя', 'Молния'),
    ('jedi_knight', true, 'Световой меч хранителя', 'Туника хранителя', 'Оплот'),
    ('jedi_consular', true, 'Двуклинковый меч провидца', 'Мантия провидца', 'Равновесие'),
    ('imperial_agent', false, 'Снайперская винтовка резидента', 'Бронежилет резидента', 'Тень'),
    ('bounty_hunter', false, 'Тяжёлый бластер преследователя', 'Панцирь преследователя', 'Следопыт'),
    ('smuggler', false, 'Бластер контрабандиста', 'Куртка контрабандиста', 'Вольный курс'),
    ('trooper', false, 'Штурмовая винтовка ветерана', 'Нагрудник ветерана', 'Авангард')),
stats(slot, source, level, mastery, endurance, power, armor, damage, tech) AS (VALUES
    ('main_hand', 'trainer',   25,  0,  0, 0,  0, 19, 38),
    ('main_hand', 'discovery', 25,  0,  0, 0,  0, 20, 40),
    ('chest',     'trainer',   30, 12, 16, 3, 45,  0,  0),
    ('chest',     'discovery', 30, 12, 17, 4, 45,  0,  0),
    ('ear',       'trainer',   30,  4,  0, 5,  0,  0,  0),
    ('ear',       'discovery', 30,  5,  1, 5,  0,  0,  0),
    ('implant',   'trainer',   30,  5,  4, 0,  0,  0,  0),
    ('implant',   'discovery', 30,  5,  5, 0,  0,  0,  0))
INSERT INTO item_templates(code, name, description, class_id, slot, required_level, quality, icon,
                           mastery, endurance, power, armor_rating, weapon_damage, force_tech_power, source_url, source_id)
SELECT 'craft_' || r.code || '_' || c.code,
       CASE s.slot WHEN 'main_hand' THEN m.weapon WHEN 'chest' THEN m.chest
            WHEN 'ear' THEN 'Фазовый ретранслятор «' || m.callsign || '»'
            ELSE 'Нейронный имплант «' || m.callsign || '»' END ||
       CASE s.source WHEN 'trainer' THEN ' МК-I' ELSE ' МК-II' END,
       'Изготовлено по ремесленной схеме третьего грейда.', c.id, s.slot, s.level,
       CASE s.source WHEN 'trainer' THEN 'prototype' ELSE 'artifact' END, model.icon,
       s.mastery, s.endurance, s.power, s.armor, s.damage, s.tech, model.source_url, model.source_id
FROM models m JOIN classes c ON c.code=m.class_code
CROSS JOIN stats s
JOIN craft_professions p ON p.code=CASE s.slot
    WHEN 'main_hand' THEN CASE WHEN m.force_user THEN 'artifice' ELSE 'armstech' END
    WHEN 'chest' THEN CASE WHEN m.force_user THEN 'synthweaving' ELSE 'armormech' END
    WHEN 'ear' THEN 'cybertech' ELSE 'biochem' END
JOIN craft_recipes r ON r.code=p.code || '_grade3_' || s.source
JOIN item_templates model ON model.code=CASE s.slot
    WHEN 'main_hand' THEN c.code || '_trophy_weapon_20'
    WHEN 'chest' THEN c.code || '_trophy_chest_35'
    ELSE 'craft_' || p.code || '_' || s.source || '_' || c.code END
ON CONFLICT (code) DO NOTHING;

INSERT INTO craft_recipe_outputs(recipe_id, item_template_id)
SELECT r.id, t.id FROM craft_recipes r JOIN craft_professions p ON p.id=r.profession_id
CROSS JOIN classes c
JOIN item_templates t ON t.class_id=c.id AND t.code='craft_' || r.code || '_' || c.code
WHERE r.grade=3 AND r.code=p.code || '_grade3_' || r.source
ON CONFLICT (recipe_id, item_template_id) DO NOTHING;
