INSERT INTO location_npc_health (location_npc_id, max_hp)
SELECT n.id, 553
FROM (VALUES
    ('coruscant', 'deep_underlevels', 'gang_leader'),
    ('dromund_kaas', 'sealed_sanctum', 'secret_cultist')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 48
ON CONFLICT (location_npc_id) DO NOTHING;
