INSERT INTO location_npc_health (location_npc_id, max_hp)
SELECT n.id, h.max_hp
FROM (VALUES
    ('coruscant', 'service_walkways', 'underworld_scavenger', 224),
    ('dromund_kaas', 'jungle_road', 'tomb_raider', 224)
) AS h(planet_code, location_code, template_code, max_hp)
JOIN planets p ON p.code = h.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = h.location_code
JOIN location_npcs n ON n.location_id = l.id
JOIN npc_templates t ON t.id = n.npc_template_id AND t.code = h.template_code
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 8
ON CONFLICT (location_npc_id) DO NOTHING;
