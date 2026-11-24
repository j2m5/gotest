INSERT INTO location_npc_health (location_npc_id, max_hp)
SELECT n.id, 545
FROM (VALUES
    ('coruscant', 'transit_tunnels', 'hired_sharpshooter'),
    ('dromund_kaas', 'shadow_gorges', 'imperial_deserter')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN location_npcs n ON n.location_id = l.id
JOIN npc_templates t ON t.id = n.npc_template_id AND t.code = target.template_code
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 33
ON CONFLICT (location_npc_id) DO NOTHING;
