WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
        ('sith_warrior', 'Первозданный медитативный световой меч', 'primal-meditation-lightsaber', '16141008498858875383'),
        ('sith_inquisitor', 'Первозданный двуклинковый меч потока', 'primal-flux-double-bladed-lightsaber', '16141015279395925821'),
        ('imperial_agent', 'Рифлёная снайперская винтовка', 'fluted-sniper-rifle', '16141008075748843019'),
        ('bounty_hunter', 'Штурмовой бластер', 'assault-blaster', '16140921334383022805'),
        ('jedi_knight', 'Световой меч эксперта суверена', 'sovrans-expert-lightsaber', '16141107309228801597'),
        ('jedi_consular', 'Двуклинковый меч потока хранителя', 'custodians-flux-double-bladed-lightsaber', '16141045856332564283'),
        ('smuggler', 'Бластерный пистолет M-44 особой сборки', 'custom-m-44-blaster-pistol', '16141076952710897377'),
        ('trooper', 'Винтовка тактического превосходства с Кадемиму', 'cademimu-rifle-of-tactical-mastery', '16140958281007436683')
)
INSERT INTO item_templates (code, name, class_id, slot, required_level, quality, icon,
                            weapon_damage, force_tech_power, source_url, source_id)
SELECT c.code || '_trophy_weapon_30', a.name, c.id, 'main_hand', 30, 'prototype',
       'images/items/' || c.code || '_trophy_weapon_30.png', 21, 42,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

INSERT INTO loot_tables (code, name)
VALUES ('capital_trophy_weapons_30', 'Трофейное оружие Транспортных тоннелей и Теневых ущелий')
ON CONFLICT (code) DO NOTHING;

WITH weapons AS (
    SELECT t.id FROM classes c JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_trophy_weapon_30'
    WHERE c.code IN ('sith_warrior', 'sith_inquisitor', 'imperial_agent', 'bounty_hunter',
                     'jedi_knight', 'jedi_consular', 'smuggler', 'trooper')
), resale AS (
    INSERT INTO merchant_buy_prices (merchant_id, item_template_id, price_credits)
    SELECT m.id, w.id, 50 FROM weapons w CROSS JOIN merchants m WHERE m.code = 'equipment'
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO loot_table_entries (loot_table_id, item_template_id, weight)
SELECT lt.id, w.id, 1 FROM weapons w CROSS JOIN loot_tables lt WHERE lt.code = 'capital_trophy_weapons_30'
ON CONFLICT (loot_table_id, item_template_id) DO NOTHING;

INSERT INTO npc_loot_tables (location_npc_id, loot_table_id, drop_chance_bp)
SELECT n.id, lt.id, 1000
FROM (VALUES
    ('coruscant', 'transit_tunnels', 'tunnel_beast'),
    ('dromund_kaas', 'shadow_gorges', 'cave_predator')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
JOIN loot_tables lt ON lt.code = 'capital_trophy_weapons_30'
WHERE n.code = 'normal' AND n.rank = 'normal' AND n.level = 31
ON CONFLICT (location_npc_id) DO NOTHING;
