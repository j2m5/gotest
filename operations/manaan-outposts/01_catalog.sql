-- A fixed pilot catalog. Running this again preserves owners, damage and round history.
DO $seed$
DECLARE
    planet integer;
    site record;
    side record;
    place integer;
    outpost integer;
    placement integer;
    template integer;
    level_hint smallint;
    faction integer;
    loot_id integer;
BEGIN
    SELECT id INTO STRICT planet FROM planets WHERE code='manaan' FOR NO KEY UPDATE;
    -- Starter gloves share the established class appearance and use a small
    -- budget specific to these level-one field pieces.
    INSERT INTO item_templates(code,name,class_id,slot,required_level,quality,icon,mastery,endurance,armor_rating,source_url,source_id)
    SELECT c.code||'_manaan_deck_gloves',a.name,c.id,'hands',1,'standard',original.icon,1,1,3,original.source_url,original.source_id
    FROM (VALUES ('sith_warrior','Краги абордажника'),('sith_inquisitor','Перчатки аколита экспедиции'),
        ('imperial_agent','Перчатки портового связного'),('bounty_hunter','Нарукавицы докового охотника'),
        ('jedi_knight','Краги защитника причала'),('jedi_consular','Перчатки целителя экспедиции'),
        ('smuggler','Перчатки вольного шкипера'),('trooper','Рукавицы палубного стрелка')) a(code,name)
    JOIN classes c ON c.code=a.code JOIN item_templates original ON original.code=c.code||'_starter_hands'
    ON CONFLICT (code) DO NOTHING;
    INSERT INTO loot_tables(code,name) VALUES ('manaan_deck_gloves','Снаряжение палубной команды Манаана') ON CONFLICT(code) DO NOTHING;
    INSERT INTO loot_table_entries(loot_table_id,item_template_id,weight)
    SELECT lt.id,t.id,1 FROM loot_tables lt CROSS JOIN classes c JOIN item_templates t ON t.code=c.code||'_manaan_deck_gloves'
    WHERE lt.code='manaan_deck_gloves' ON CONFLICT DO NOTHING;

    FOR site IN SELECT * FROM (VALUES
        ('outer_platform_landing','platform_control','Диспетчерская посадочной платформы','easy',60,2,15,5,'manaan_deck_gloves',2000),
        ('loading_pier_walkways','pier_watch','Пост охраны причала','easy',60,2,15,5,'field_weapons_5',2000),
        ('closed_kolto_depots','kolto_customs','Таможенный склад колто','medium',120,3,30,10,'starter_armor_10',3000),
        ('seized_cargo_berths','berth_patrol','Док патрульных катеров','medium',120,3,30,10,'capital_trophy_weapons_20',3000),
        ('old_pump_control','pump_station','Укреплённый центр управления насосами','hard',220,5,55,18,'capital_strong_belts_40',4000)
    ) s(loc,code,name,tier,max_hp,guards,xp,credits,loot,chance)
    LOOP
        SELECT id,recommended_level INTO STRICT place,level_hint FROM locations WHERE planet_id=planet AND code=site.loc;
        INSERT INTO outposts(location_id,code,name,difficulty,max_hp,guard_count,capture_experience,capture_credits)
        VALUES(place,'manaan_'||site.code,site.name,site.tier,site.max_hp,site.guards,site.xp,site.credits)
        ON CONFLICT(code) DO NOTHING;
        SELECT id INTO STRICT outpost FROM outposts WHERE code='manaan_'||site.code AND location_id=place;
        SELECT id INTO STRICT loot_id FROM loot_tables WHERE code=site.loot;
        FOR side IN SELECT * FROM (VALUES
            ('neutral',NULL,'Охранник селкатского форпоста','Охраняет местные объекты Манаана.'),
            ('imperial','sith_empire','Караульный имперского форпоста','Служит в имперском гарнизоне Манаана.'),
            ('republic','galactic_republic','Караульный республиканского форпоста','Служит в республиканском гарнизоне Манаана.')
        ) g(tag,faction_code,name,description)
        LOOP
            faction := NULL;
            IF side.faction_code IS NOT NULL THEN
                SELECT id INTO STRICT faction FROM factions WHERE code=side.faction_code;
            END IF;
            INSERT INTO npc_templates(code,name,description,kind)
            VALUES('manaan_outpost_'||side.tag,side.name,side.description,'humanoid') ON CONFLICT(code) DO NOTHING;
            SELECT id INTO STRICT template FROM npc_templates WHERE code='manaan_outpost_'||side.tag;
            INSERT INTO location_npcs(location_id,npc_template_id,code,position,level,rank)
            SELECT place,template,'outpost_'||site.code||'_'||side.tag,COALESCE(max(position),0)+1,level_hint,'normal'
            FROM location_npcs WHERE location_id=place ON CONFLICT(location_id,code) DO NOTHING;
            SELECT id INTO STRICT placement FROM location_npcs
            WHERE location_id=place AND code='outpost_'||site.code||'_'||side.tag AND npc_template_id=template;
            INSERT INTO outpost_garrisons(outpost_id,faction_id,location_npc_id) VALUES(outpost,faction,placement)
            ON CONFLICT(location_npc_id) DO NOTHING;
            INSERT INTO npc_spawns(location_npc_id,slot) SELECT placement,s FROM generate_series(1,site.guards) s ON CONFLICT DO NOTHING;
            INSERT INTO npc_loot_tables(location_npc_id,loot_table_id,drop_chance_bp)
            VALUES(placement,loot_id,site.chance) ON CONFLICT(location_npc_id) DO NOTHING;
        END LOOP;
    END LOOP;
END $seed$;
