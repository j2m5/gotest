UPDATE location_npcs AS n
SET experience_reward = 4500
FROM (VALUES
    ('coruscant', 'deep_underlevels', 'tunnel_beast'),
    ('dromund_kaas', 'sealed_sanctum', 'guardian_droid')
) AS target(planet_code, location_code, template_code)
JOIN planets p ON p.code = target.planet_code
JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
JOIN npc_templates t ON t.code = target.template_code
WHERE n.location_id = l.id AND n.npc_template_id = t.id
  AND n.code = 'normal' AND n.rank = 'normal' AND n.level = 46
  AND n.experience_reward IS NULL;
