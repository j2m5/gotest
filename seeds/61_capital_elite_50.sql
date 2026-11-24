WITH targets AS (
    SELECT n.id
    FROM (VALUES
        ('coruscant', 'deep_underlevels', 'ancient_automaton'),
        ('dromund_kaas', 'sealed_sanctum', 'guardian_droid')
    ) AS target(planet_code, location_code, template_code)
    JOIN planets p ON p.code = target.planet_code
    JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
    JOIN npc_templates t ON t.code = target.template_code
    JOIN location_npcs n ON n.location_id = l.id AND n.npc_template_id = t.id
    WHERE n.code = 'elite' AND n.rank = 'elite' AND n.level = 50
), health AS (
    INSERT INTO location_npc_health (location_npc_id, max_hp)
    SELECT id, 725 FROM targets
    ON CONFLICT (location_npc_id) DO NOTHING
)
INSERT INTO location_npc_attack_steps (location_npc_id, position, attack_code, delay_ms)
SELECT t.id, step.position, step.attack_code, step.delay_ms
FROM targets t
CROSS JOIN (VALUES
    (1, 'npc_strike', 5000),
    (2, 'npc_strike', 8000),
    (3, 'npc_heavy_strike', 3000)
) AS step(position, attack_code, delay_ms)
WHERE NOT EXISTS (
    SELECT 1 FROM location_npc_attack_steps s WHERE s.location_npc_id = t.id
)
ON CONFLICT (location_npc_id, position) DO NOTHING;
