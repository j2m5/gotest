WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
    ('sith_warrior', 'Световой меч адепта тьмы', 'diabolists-adherent-lightsaber', '16141103784845835422'),
    ('sith_inquisitor', 'Двуклинковый меч знатока первобытной Силы', 'primal-specialist-double-bladed-lightsaber', '16141181716013284029'),
    ('jedi_knight', 'Световой меч адепта суверена', 'sovrans-adherent-lightsaber', '16141025310815272964'),
    ('jedi_consular', 'Двуклинковый меч знатока суверена', 'sovrans-specialist-double-bladed-lightsaber', '16141107565661924673'),
    ('imperial_agent', 'Восстановленная снайперская винтовка', 'reconstructed-sniper-rifle-2', '16141050604758223578'),
    ('bounty_hunter', 'Бластерный пистолет оперативной группы', 'task-force-blaster-pistol', '16141033878203166759'),
    ('smuggler', 'Заказной короткоствольный боевой бластер', 'custom-snub-nose-combat-blaster', '16141081767270112980'),
    ('trooper', 'Элитная бластерная винтовка «Проекция-X»', 'elite-projection-x-blaster-rifle', '16140916969372741722')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            weapon_damage, force_tech_power, source_url, source_id)
SELECT c.code || '_trophy_weapon_20', a.name, c.id, 'main_hand', 20, 'prototype',
       'images/items/' || c.code || '_trophy_weapon_20.png', 18, 36,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_trophy_weapons_20', 'Трофейное оружие столичных районов')
ON CONFLICT (code) DO NOTHING;

WITH weapons AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_weapon_20'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'jedi_knight', 'jedi_consular',
                     'imperial_agent', 'bounty_hunter', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, w.id, 35 FROM weapons w CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, w.id, 1 FROM weapons w CROSS JOIN loot_tables lt WHERE lt.code = 'capital_trophy_weapons_20'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 1000
FROM (VALUES
    ('coruscant', 'lower_markets', 'contraband_guard'),
    ('dromund_kaas', 'storm_marshes', 'swamp_predator')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_trophy_weapons_20'
WHERE n.code = 'normal' AND n.rank = 'normal' AND n.level = 21
ON CONFLICT (location_npc_id) DO NOTHING;
