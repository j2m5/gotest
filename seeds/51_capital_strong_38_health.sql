INSERT INTO location_npc_health (location_npc_id, max_hp)
SELECT n.id, 550
FROM (VALUES
    ('coruscant', 'power_sublevels', 'gang_enforcer'),
    ('dromund_kaas', 'ancient_catacombs', 'guardian_droid')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
WHERE n.code = 'strong' AND n.rank = 'strong' AND n.level = 38
ON CONFLICT (location_npc_id) DO NOTHING;
