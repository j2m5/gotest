BEGIN;
LOCK TABLE planet_invasions,invasion_victories,outpost_rounds,invasion_outpost_catalogs,invasion_outpost_objectives IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS (SELECT 1 FROM invasion_outpost_catalogs) OR EXISTS (SELECT 1 FROM invasion_outpost_objectives) THEN
        RAISE EXCEPTION 'cannot remove recorded invasion objectives' USING ERRCODE='23514';
    END IF;
    -- The earlier schema records the final PvE victory as the capture time.
    IF EXISTS (SELECT 1 FROM planet_invasions i WHERE i.captured_at IS NOT NULL AND
        (i.progress<>i.required_progress OR i.captured_at IS DISTINCT FROM
            (SELECT v.created_at FROM invasion_victories v WHERE v.invasion_id=i.id ORDER BY v.sequence DESC LIMIT 1))) THEN
        RAISE EXCEPTION 'cannot represent this capture in the combat-only history' USING ERRCODE='23514';
    END IF;
END $$;
DROP TRIGGER outpost_rounds_invasion_guard ON outpost_rounds;
DROP FUNCTION guard_invasion_outpost_round();
DROP TRIGGER outpost_rounds_invasion_settled ON outpost_rounds;
DROP FUNCTION validate_invasion_outpost_settlement();
DROP FUNCTION settle_invasion_score(integer,timestamptz);
DROP VIEW invasion_scores;
DROP VIEW invasion_objective_scores;
DROP TRIGGER outposts_invasion_snapshot ON outposts;
DROP FUNCTION snapshot_installed_invasion_outposts();
DROP TRIGGER invasion_objectives_snapshot ON planet_invasions;
DROP FUNCTION snapshot_issued_invasion_outposts();
DROP FUNCTION snapshot_invasion_outposts(integer);
DROP TABLE invasion_outpost_objectives;
DROP FUNCTION guard_invasion_objective();
DROP TABLE invasion_outpost_catalogs;
ALTER TABLE planet_invasions ADD CHECK ((captured_at IS NOT NULL)=(progress=required_progress));
CREATE OR REPLACE FUNCTION validate_invasion_progress() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.progress IS DISTINCT FROM (SELECT progress_after FROM invasion_victories WHERE invasion_id=NEW.id ORDER BY sequence DESC LIMIT 1)
       OR (NEW.captured_at IS NOT NULL AND NOT EXISTS (
           SELECT 1 FROM invasion_victories v JOIN planets p ON p.id=NEW.planet_id
           WHERE v.invasion_id=NEW.id AND v.sequence=(SELECT max(sequence) FROM invasion_victories WHERE invasion_id=NEW.id)
             AND v.progress_after=NEW.required_progress AND v.created_at=NEW.captured_at
             AND p.core_faction_id IS NULL AND p.controlling_faction_id=NEW.attacker_faction_id)) THEN
        RAISE EXCEPTION 'invasion progress requires its durable receipts and atomic capture' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END $$;
COMMIT;
