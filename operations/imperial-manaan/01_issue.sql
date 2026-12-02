DO $issue$
DECLARE
    imperial_id integer;
    target_planet planets%ROWTYPE;
    landing_id integer;
    issued_at timestamptz;
BEGIN
    SELECT id INTO STRICT imperial_id FROM factions WHERE code = 'sith_empire' FOR NO KEY UPDATE;
    SELECT * INTO STRICT target_planet FROM planets WHERE code = 'manaan' FOR NO KEY UPDATE;
    IF EXISTS (SELECT 1 FROM major_orders WHERE code = 'imperial_manaan_landing') THEN
        RETURN;
    END IF;
    IF target_planet.core_faction_id IS NOT NULL OR target_planet.controlling_faction_id IS NOT NULL THEN
        RAISE EXCEPTION 'Manaan must be neutral to issue the Imperial landing order';
    END IF;
    SELECT id INTO STRICT landing_id FROM locations
        WHERE planet_id = target_planet.id AND code = 'outer_platform_landing';
    issued_at := clock_timestamp();
    IF EXISTS (
        SELECT 1 FROM major_orders
        WHERE (faction_id = imperial_id OR planet_id = target_planet.id) AND completed_at IS NULL
          AND starts_at < issued_at + interval '168 hours' AND ends_at > issued_at
    ) THEN
        RAISE EXCEPTION 'Another major order overlaps the Imperial landing on Manaan';
    END IF;
    INSERT INTO major_orders (code, title, faction_id, planet_id, location_id, required_victories, starts_at, ends_at)
    VALUES ('imperial_manaan_landing', 'Плацдарм на Манаане', imperial_id, target_planet.id, landing_id,
            12, issued_at, issued_at + interval '168 hours');
END
$issue$;
