-- The final two leveling grades. Level 50 equipment is reserved for endgame rewards.
WITH materials(grade, code, name, profession, reference) AS (VALUES
    (4, 'firkrann', 'Кристалл фиркранн', 'archaeology', 'Firkrann Crystal'),
    (4, 'ice_jewel', 'Ледяной самоцвет', 'treasure_hunting', 'Ice-Jewel'),
    (4, 'bondite', 'Бондит', 'scavenging', 'Bondite'),
    (4, 'laminasteel', 'Ламинасталь', 'investigation', 'Laminasteel'),
    (4, 'neuranium', 'Нейраний', 'underworld_trading', 'Neuranium'),
    (4, 'sonic_imprint_sensor', 'Датчик звукового отпечатка', 'slicing', 'Sonic Imprint Sensor'),
    (4, 'alien_bacteria', 'Инопланетные бактерии', 'bioanalysis', 'Alien Bacteria'),
    (4, 'synthetic_blood', 'Синтетическая кровь', 'diplomacy', 'Synthetic Blood'),
    (5, 'damind', 'Кристалл даминд', 'archaeology', 'Damind Crystal'),
    (5, 'nova_crystal', 'Кристалл новой звезды', 'treasure_hunting', 'Nova Crystal'),
    (5, 'electrum', 'Электрум', 'scavenging', 'Electrum'),
    (5, 'plexisteel', 'Плексисталь', 'investigation', 'Plexisteel'),
    (5, 'quadranium', 'Квадраний', 'underworld_trading', 'Quadranium'),
    (5, 'energy_converter', 'Преобразователь энергии', 'slicing', 'Energy Converter'),
    (5, 'parasitic_microorganism', 'Паразитический микроорганизм', 'bioanalysis', 'Parasitic Microorganism'),
    (5, 'experimental_serum', 'Экспериментальная сыворотка', 'diplomacy', 'Experimental Serum'))
INSERT INTO craft_materials(code, name, profession_id, grade, source_url)
SELECT m.code, m.name, p.id, m.grade, 'https://swtorista.com/materials/#:~:text=' || replace(m.reference, ' ', '%20')
FROM materials m JOIN craft_professions p ON p.code=m.profession
ON CONFLICT (code) DO NOTHING;

WITH missions(material, name) AS (VALUES
    ('firkrann', 'Раскопки в ущельях Балморры'),
    ('ice_jewel', 'Сокровища ледяных пещер Хота'),
    ('bondite', 'Остов транспортника на Тарисе'),
    ('laminasteel', 'Утерянная формула сплава'),
    ('neuranium', 'Тайный груз с Хатты'),
    ('sonic_imprint_sensor', 'Архив голосовых ключей'),
    ('alien_bacteria', 'Экспедиция в болота Тариса'),
    ('synthetic_blood', 'Поставка из полевого госпиталя'),
    ('damind', 'Запечатанный зал на Бельсависе'),
    ('nova_crystal', 'Тайник в поясе астероидов'),
    ('electrum', 'Заброшенная верфь Кореллии'),
    ('plexisteel', 'Чертежи экспериментального корпуса'),
    ('quadranium', 'Аукцион в порту Мос-Эйсли'),
    ('energy_converter', 'Обход блокировки энергосети'),
    ('parasitic_microorganism', 'Образцы из карантинной зоны'),
    ('experimental_serum', 'Переговоры с исследователями Манаана')),
grades(grade, price, seconds) AS (VALUES (4, 35, 150), (5, 45, 180))
INSERT INTO craft_missions(code, name, material_id, grade, min_skill, price_credits, duration_seconds, min_yield, max_yield, discovery_bp)
SELECT 'collect_' || m.code, j.name, m.id, g.grade, g.grade, g.price, g.seconds, 2, 4, 500
FROM missions j JOIN craft_materials m ON m.code=j.material JOIN grades g ON g.grade=m.grade
ON CONFLICT (code) DO NOTHING;

WITH families(profession, name4, name5, extra_seconds) AS (VALUES
    ('artifice', 'Световой меч дозора', 'Световой меч бастиона', 0),
    ('armstech', 'Стрелковое оружие дозора', 'Стрелковое оружие бастиона', 0),
    ('armormech', 'Тактический нагрудник', 'Усиленный нагрудник бастиона', 30),
    ('synthweaving', 'Тактическое облачение', 'Усиленное облачение бастиона', 30),
    ('cybertech', 'Спектральный ретранслятор', 'Квантовый ретранслятор', 30),
    ('biochem', 'Синаптический усилитель', 'Нейронный ускоритель', 30)),
grades(grade, price, seconds) AS (VALUES (4, 35, 270), (5, 45, 330)),
variants(source, mark, extra_seconds) AS (VALUES ('trainer', ' МК-I', 0), ('discovery', ' МК-II', 30))
INSERT INTO craft_recipes(code, name, profession_id, source, grade, min_skill, price_credits, duration_seconds)
SELECT p.code || '_grade' || g.grade || '_' || v.source,
       CASE g.grade WHEN 4 THEN f.name4 ELSE f.name5 END || v.mark, p.id, v.source, g.grade, g.grade,
       CASE v.source WHEN 'trainer' THEN g.price ELSE 0 END, g.seconds+f.extra_seconds+v.extra_seconds
FROM families f JOIN craft_professions p ON p.code=f.profession CROSS JOIN grades g CROSS JOIN variants v
ON CONFLICT (code) DO NOTHING;

-- One unit of the previous primary material remains useful at either quality.
WITH routes(profession, main3, main4, secondary4, main5, secondary5) AS (VALUES
    ('artifice', 'opila', 'firkrann', 'ice_jewel', 'damind', 'nova_crystal'),
    ('armstech', 'phobium', 'bondite', 'laminasteel', 'electrum', 'plexisteel'),
    ('armormech', 'phobium', 'bondite', 'neuranium', 'electrum', 'quadranium'),
    ('synthweaving', 'opila', 'firkrann', 'neuranium', 'damind', 'quadranium'),
    ('cybertech', 'phobium', 'bondite', 'sonic_imprint_sensor', 'electrum', 'energy_converter'),
    ('biochem', 'bio_energy_cell', 'alien_bacteria', 'synthetic_blood', 'parasitic_microorganism', 'experimental_serum'))
INSERT INTO craft_recipe_ingredients(recipe_id, material_id, quantity)
SELECT r.id, m.id, CASE r.source WHEN 'trainer' THEN i.base_qty ELSE i.rare_qty END
FROM routes f
CROSS JOIN LATERAL (VALUES
    (4, f.main4, 5, 10), (4, f.secondary4, 4, 8), (4, f.main3, 1, 1),
    (5, f.main5, 6, 12), (5, f.secondary5, 5, 10), (5, f.main4, 1, 1)
) i(grade, material, base_qty, rare_qty)
JOIN craft_materials m ON m.code=i.material
JOIN craft_recipes r ON r.grade=i.grade AND r.code=f.profession || '_grade' || i.grade || '_' || r.source
ON CONFLICT (recipe_id, material_id) DO NOTHING;

WITH models(class_code, force_user, weapon4, weapon5, chest4, chest5, callsign) AS (VALUES
    ('sith_warrior', true, 'Световой меч карающего', 'Световой меч покорителя', 'Кираса карающего', 'Кираса покорителя', 'Натиск'),
    ('sith_inquisitor', true, 'Двуклинковый меч мистика', 'Двуклинковый меч владыки', 'Одеяние мистика', 'Одеяние владыки', 'Молния'),
    ('jedi_knight', true, 'Световой меч защитника', 'Световой меч миротворца', 'Туника защитника', 'Туника миротворца', 'Оплот'),
    ('jedi_consular', true, 'Двуклинковый меч наставника', 'Двуклинковый меч мудреца', 'Мантия наставника', 'Мантия мудреца', 'Равновесие'),
    ('imperial_agent', false, 'Снайперская винтовка разведчика', 'Снайперская винтовка призрака', 'Бронежилет оперативника дозора', 'Бронежилет призрака', 'Тень'),
    ('bounty_hunter', false, 'Тяжёлый бластер следопыта', 'Тяжёлый бластер искателя', 'Панцирь следопыта', 'Панцирь искателя', 'Следопыт'),
    ('smuggler', false, 'Бластер гонца', 'Бластер вольного пилота', 'Куртка гонца', 'Куртка вольного пилота', 'Вольный курс'),
    ('trooper', false, 'Пехотная винтовка дозора', 'Штурмовая винтовка командира', 'Нагрудник дозорного', 'Нагрудник командира', 'Авангард')),
stats(grade, slot, source, level, mastery, endurance, power, armor, damage, tech) AS (VALUES
    (4, 'main_hand', 'trainer',   35,  0,  0, 0,  0, 22, 44),
    (4, 'main_hand', 'discovery', 35,  0,  0, 0,  0, 23, 46),
    (4, 'chest',     'trainer',   40, 14, 17, 4, 48,  0,  0),
    (4, 'chest',     'discovery', 40, 15, 18, 4, 48,  0,  0),
    (4, 'ear',       'trainer',   40,  6,  1, 5,  0,  0,  0),
    (4, 'ear',       'discovery', 40,  6,  2, 6,  0,  0,  0),
    (4, 'implant',   'trainer',   40,  6,  5, 0,  0,  0,  0),
    (4, 'implant',   'discovery', 40,  6,  6, 0,  0,  0,  0),
    (5, 'main_hand', 'trainer',   45,  0,  0, 0,  0, 24, 48),
    (5, 'main_hand', 'discovery', 45,  0,  0, 0,  0, 25, 52),
    (5, 'chest',     'trainer',   49, 16, 19, 5, 52,  0,  0),
    (5, 'chest',     'discovery', 49, 17, 20, 6, 53,  0,  0),
    (5, 'ear',       'trainer',   49,  7,  3, 6,  0,  0,  0),
    (5, 'ear',       'discovery', 49,  8,  3, 7,  0,  0,  0),
    (5, 'implant',   'trainer',   49,  7,  6, 0,  0,  0,  0),
    (5, 'implant',   'discovery', 49,  7,  7, 0,  0,  0,  0))
INSERT INTO item_templates(code, name, description, class_id, slot, required_level, quality, icon,
                           mastery, endurance, power, armor_rating, weapon_damage, force_tech_power, source_url, source_id)
SELECT 'craft_' || r.code || '_' || c.code,
       CASE s.slot
           WHEN 'main_hand' THEN CASE s.grade WHEN 4 THEN m.weapon4 ELSE m.weapon5 END
           WHEN 'chest' THEN CASE s.grade WHEN 4 THEN m.chest4 ELSE m.chest5 END
           WHEN 'ear' THEN CASE s.grade WHEN 4 THEN 'Спектральный ретранслятор' ELSE 'Квантовый ретранслятор' END || ' «' || m.callsign || '»'
           ELSE CASE s.grade WHEN 4 THEN 'Синаптический усилитель' ELSE 'Нейронный ускоритель' END || ' «' || m.callsign || '»'
       END || CASE s.source WHEN 'trainer' THEN ' МК-I' ELSE ' МК-II' END,
       CASE s.grade WHEN 4 THEN 'Изготовлено по ремесленной схеме четвёртого грейда.'
                    ELSE 'Изготовлено по ремесленной схеме пятого грейда.' END,
       c.id, s.slot, s.level, CASE s.source WHEN 'trainer' THEN 'prototype' ELSE 'artifact' END, model.icon,
       s.mastery, s.endurance, s.power, s.armor, s.damage, s.tech, model.source_url, model.source_id
FROM models m JOIN classes c ON c.code=m.class_code
CROSS JOIN stats s
JOIN craft_professions p ON p.code=CASE s.slot
    WHEN 'main_hand' THEN CASE WHEN m.force_user THEN 'artifice' ELSE 'armstech' END
    WHEN 'chest' THEN CASE WHEN m.force_user THEN 'synthweaving' ELSE 'armormech' END
    WHEN 'ear' THEN 'cybertech' ELSE 'biochem' END
JOIN craft_recipes r ON r.code=p.code || '_grade' || s.grade || '_' || s.source
JOIN item_templates model ON model.code=CASE s.slot
    WHEN 'main_hand' THEN c.code || '_trophy_weapon_30'
    WHEN 'chest' THEN c.code || '_trophy_chest_35'
    ELSE 'craft_' || p.code || '_' || s.source || '_' || c.code END
ON CONFLICT (code) DO NOTHING;

INSERT INTO craft_recipe_outputs(recipe_id, item_template_id)
SELECT r.id, t.id FROM craft_recipes r JOIN craft_professions p ON p.id=r.profession_id
CROSS JOIN classes c
JOIN item_templates t ON t.class_id=c.id AND t.code='craft_' || r.code || '_' || c.code
WHERE r.grade IN (4,5) AND r.code=p.code || '_grade' || r.grade || '_' || r.source
ON CONFLICT (recipe_id, item_template_id) DO NOTHING;
