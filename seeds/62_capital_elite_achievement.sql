INSERT INTO achievements (code, name, cartel_coins)
VALUES ('capital_elite_victory', 'Защитник столицы', 5)
ON CONFLICT (code) DO NOTHING;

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
)
UPDATE location_npcs n SET victory_achievement_id = a.id
FROM targets t, achievements a
WHERE n.id = t.id AND a.code = 'capital_elite_victory'
    AND n.victory_achievement_id IS NULL;
