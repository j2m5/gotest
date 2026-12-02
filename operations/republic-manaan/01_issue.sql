DO $issue$
DECLARE
    republic_id integer;
    imperial_id integer;
    target_planet planets%ROWTYPE;
    landing_id integer;
    position_base integer;
    garrison_id integer;
    trooper_id integer;
    issued_at timestamptz;
BEGIN
    PERFORM id FROM factions WHERE code IN ('galactic_republic', 'sith_empire')
        ORDER BY id FOR NO KEY UPDATE;
    SELECT id INTO STRICT republic_id FROM factions WHERE code = 'galactic_republic';
    SELECT id INTO STRICT imperial_id FROM factions WHERE code = 'sith_empire';
    SELECT * INTO STRICT target_planet FROM planets WHERE code = 'manaan' FOR NO KEY UPDATE;
    IF EXISTS (SELECT 1 FROM planet_invasions WHERE code = 'republic_manaan_counteroffensive') THEN
        RETURN;
    END IF;
    IF target_planet.core_faction_id IS NOT NULL OR target_planet.controlling_faction_id IS DISTINCT FROM imperial_id THEN
        RAISE EXCEPTION 'Manaan must be an Imperial outer holding to issue the Republic counteroffensive';
    END IF;
    SELECT id INTO STRICT landing_id FROM locations
        WHERE planet_id = target_planet.id AND code = 'outer_platform_landing';

    INSERT INTO npc_templates (code, name, description, kind) VALUES
        ('manaan_imperial_garrison', 'Боец имперского гарнизона', 'Охраняет грузовые шлюзы Внешней посадочной платформы.', 'humanoid'),
        ('manaan_republic_trooper', 'Республиканский десантник', 'Высадился на Манаане в составе передового отряда Республики.', 'humanoid');
    SELECT coalesce(max(position), 0) INTO position_base FROM location_npcs WHERE location_id = landing_id;
    INSERT INTO location_npcs (location_id, npc_template_id, code, position, level, rank)
    SELECT landing_id, id, 'invasion_imperial_garrison', position_base + 1, 1, 'normal'
        FROM npc_templates WHERE code = 'manaan_imperial_garrison'
    RETURNING id INTO STRICT garrison_id;
    INSERT INTO location_npcs (location_id, npc_template_id, code, position, level, rank)
    SELECT landing_id, id, 'invasion_republic_landing', position_base + 2, 1, 'normal'
        FROM npc_templates WHERE code = 'manaan_republic_trooper'
    RETURNING id INTO STRICT trooper_id;
    INSERT INTO npc_spawns (location_npc_id, slot) VALUES
        (garrison_id, 1), (garrison_id, 2), (trooper_id, 1), (trooper_id, 2);

    issued_at := clock_timestamp();
    INSERT INTO planet_invasions (code, title, planet_id, location_id, attacker_faction_id, defender_faction_id,
                                  attacker_target_id, defender_target_id, required_progress, starts_at, ends_at)
    VALUES ('republic_manaan_counteroffensive', 'Возвращение Манаана', target_planet.id, landing_id, republic_id,
            imperial_id, garrison_id, trooper_id, 12, issued_at, issued_at + interval '168 hours');
END
$issue$;
