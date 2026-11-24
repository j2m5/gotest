WITH placements AS (
    SELECT n.id
    FROM (VALUES
        ('coruscant', 'workshop_quarter', 'rogue_loader'),
        ('dromund_kaas', 'quarry_trails', 'damaged_drill_droid')
    ) AS target(planet_code, location_code, template_code)
    JOIN planets p ON p.code = target.planet_code
    JOIN locations l ON l.planet_id = p.id AND l.code = target.location_code
    JOIN location_npcs n ON n.location_id = l.id
    JOIN npc_templates t ON t.id = n.npc_template_id AND t.code = target.template_code
    WHERE n.code = 'normal' AND n.rank = 'normal' AND n.level = 16
), health AS (
    INSERT INTO location_npc_health (location_npc_id, max_hp)
    SELECT id, 200 FROM placements
    ON CONFLICT (location_npc_id) DO NOTHING
)
UPDATE location_npcs n
SET experience_reward = 100
FROM placements
WHERE n.id = placements.id AND n.experience_reward IS NULL;
