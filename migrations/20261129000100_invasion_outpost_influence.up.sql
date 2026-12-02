BEGIN;

-- Combat receipts remain integer +/-1 receipts. Objectives are a separate,
-- immutable denominator, installed once even if the optional catalog arrives
-- after the operation. Deferred catalog triggers see the complete seed batch.
CREATE TABLE invasion_outpost_catalogs (
    invasion_id integer PRIMARY KEY REFERENCES planet_invasions(id)
);
CREATE TABLE invasion_outpost_objectives (
    invasion_id integer NOT NULL REFERENCES planet_invasions(id),
    outpost_id integer NOT NULL REFERENCES outposts(id),
    weight smallint NOT NULL CHECK (weight BETWEEN 1 AND 3),
    PRIMARY KEY (invasion_id,outpost_id)
);
CREATE TRIGGER invasion_outpost_objectives_immutable BEFORE UPDATE OR DELETE ON invasion_outpost_objectives
    FOR EACH ROW EXECUTE FUNCTION guard_combat_record_update();
CREATE TRIGGER invasion_outpost_catalogs_immutable BEFORE UPDATE OR DELETE ON invasion_outpost_catalogs
    FOR EACH ROW EXECUTE FUNCTION guard_combat_record_update();

CREATE FUNCTION snapshot_invasion_outposts(target integer) RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    PERFORM id FROM planet_invasions WHERE id=target FOR UPDATE;
    IF EXISTS (SELECT 1 FROM invasion_outpost_catalogs WHERE invasion_id=target) THEN RETURN; END IF;
    INSERT INTO invasion_outpost_objectives(invasion_id,outpost_id,weight)
    SELECT i.id,o.id,CASE o.difficulty WHEN 'easy' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END
    FROM planet_invasions i JOIN locations l ON l.planet_id=i.planet_id JOIN outposts o ON o.location_id=l.id
    WHERE i.id=target;
    IF FOUND THEN INSERT INTO invasion_outpost_catalogs VALUES(target); END IF;
END $$;
SELECT snapshot_invasion_outposts(id) FROM planet_invasions
WHERE captured_at IS NULL AND clock_timestamp()<ends_at ORDER BY id;

CREATE FUNCTION snapshot_issued_invasion_outposts() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN PERFORM snapshot_invasion_outposts(NEW.id); RETURN NEW; END $$;
CREATE TRIGGER invasion_objectives_snapshot AFTER INSERT ON planet_invasions
    FOR EACH ROW EXECUTE FUNCTION snapshot_issued_invasion_outposts();
CREATE FUNCTION snapshot_installed_invasion_outposts() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE target integer;
BEGIN
    FOR target IN SELECT i.id FROM planet_invasions i JOIN locations l ON l.planet_id=i.planet_id
      WHERE l.id=NEW.location_id AND i.captured_at IS NULL AND clock_timestamp()<i.ends_at ORDER BY i.id
    LOOP PERFORM snapshot_invasion_outposts(target); END LOOP;
    RETURN NEW;
END $$;
CREATE CONSTRAINT TRIGGER outposts_invasion_snapshot AFTER INSERT ON outposts
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION snapshot_installed_invasion_outposts();

CREATE FUNCTION guard_invasion_objective() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (SELECT 1 FROM invasion_outpost_catalogs WHERE invasion_id=NEW.invasion_id)
       OR NOT EXISTS (SELECT 1 FROM planet_invasions i JOIN locations l ON l.planet_id=i.planet_id
          JOIN outposts o ON o.location_id=l.id WHERE i.id=NEW.invasion_id AND o.id=NEW.outpost_id
          AND NEW.weight=CASE o.difficulty WHEN 'easy' THEN 1 WHEN 'medium' THEN 2 ELSE 3 END) THEN
        RAISE EXCEPTION 'invasion objective snapshot is immutable' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER invasion_objectives_guard BEFORE INSERT ON invasion_outpost_objectives
    FOR EACH ROW EXECUTE FUNCTION guard_invasion_objective();

-- Captured rounds, rather than the resetting current front, preserve the final
-- occupation at expiry and across subsequent campaigns.
CREATE VIEW invasion_objective_scores AS
SELECT i.id AS invasion_id,COALESCE(sum(o.weight),0)::bigint AS total_weight,
       COALESCE(sum(o.weight) FILTER (WHERE r.captured_by_faction_id=i.attacker_faction_id),0)::bigint AS held_weight,
       count(o.outpost_id)::integer AS outposts_total,
       count(o.outpost_id) FILTER (WHERE r.captured_by_faction_id=i.attacker_faction_id)::integer AS outposts_held
FROM planet_invasions i LEFT JOIN invasion_outpost_objectives o ON o.invasion_id=i.id
LEFT JOIN LATERAL (
    SELECT captured_by_faction_id FROM outpost_rounds r
    WHERE r.outpost_id=o.outpost_id AND r.operation_key='invasion:'||i.id
      AND r.captured_at IS NOT NULL AND r.captured_at>=i.starts_at
      AND r.captured_at<i.ends_at AND (i.captured_at IS NULL OR r.captured_at<=i.captured_at)
    ORDER BY r.round_number DESC LIMIT 1
) r ON true GROUP BY i.id;
CREATE VIEW invasion_scores AS
SELECT i.id AS invasion_id,i.progress AS combat_progress,
       bonus.progress AS outpost_progress,
       LEAST(i.required_progress::numeric,i.progress+bonus.progress) AS progress,
       s.outposts_held,s.outposts_total,
       -- Cross multiplication is exact even for thirds and sevenths. This is
       -- the single goal predicate used by settlement and every ledger guard.
       (i.progress>=i.required_progress OR (ratio.denominator>0 AND
          i.progress::numeric*ratio.denominator+ratio.numerator>=i.required_progress::numeric*ratio.denominator)) AS goal_reached
FROM planet_invasions i JOIN invasion_objective_scores s ON s.invasion_id=i.id
CROSS JOIN LATERAL (SELECT i.required_progress::numeric*s.held_weight AS numerator,3*s.total_weight AS denominator) ratio
CROSS JOIN LATERAL (SELECT COALESCE(ratio.numerator/NULLIF(ratio.denominator,0),0) AS progress) bonus;

-- Remove only the old equivalence between integer combat score and capture.
DO $$ DECLARE constraint_name text; BEGIN
    SELECT conname INTO STRICT constraint_name FROM pg_constraint
    WHERE conrelid='planet_invasions'::regclass AND contype='c'
      AND pg_get_constraintdef(oid) LIKE '%captured_at IS NOT NULL%progress = required_progress%';
    EXECUTE format('ALTER TABLE planet_invasions DROP CONSTRAINT %I',constraint_name);
END $$;

CREATE FUNCTION settle_invasion_score(target integer, at_time timestamptz) RETURNS boolean LANGUAGE plpgsql AS $$
DECLARE i planet_invasions; p planets; s record;
BEGIN
    SELECT * INTO i FROM planet_invasions WHERE id=target;
    SELECT * INTO p FROM planets WHERE id=i.planet_id FOR NO KEY UPDATE;
    SELECT * INTO i FROM planet_invasions WHERE id=target FOR UPDATE;
    IF i.captured_at IS NOT NULL OR at_time<i.starts_at OR at_time>=i.ends_at
       OR p.core_faction_id IS NOT NULL OR p.controlling_faction_id IS DISTINCT FROM i.defender_faction_id THEN RETURN false; END IF;
    SELECT * INTO s FROM invasion_scores WHERE invasion_id=i.id;
    IF NOT s.goal_reached THEN RETURN false; END IF;
    -- A battle may have ended before waiting for the planet lock. Include all
    -- events already incorporated in this score in the immutable cutoff. Only
    -- a winning event needs the historical timestamp scan.
    SELECT GREATEST(at_time,
      (SELECT max(created_at) FROM invasion_victories WHERE invasion_id=i.id),
      (SELECT max(r.captured_at) FROM outpost_rounds r JOIN invasion_outpost_objectives o
         ON o.outpost_id=r.outpost_id AND o.invasion_id=i.id
       WHERE r.operation_key='invasion:'||i.id AND r.captured_at>=i.starts_at AND r.captured_at<i.ends_at)) INTO at_time;
    UPDATE planets SET controlling_faction_id=i.attacker_faction_id WHERE id=i.planet_id;
    UPDATE planet_invasions SET captured_at=at_time WHERE id=i.id;
    RETURN true;
END $$;

CREATE OR REPLACE FUNCTION validate_invasion_progress() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE i planet_invasions; s record;
BEGIN
    -- Inspect the final row: combat progress and capture may be two updates in
    -- one transaction, and every deferred event must validate that same result.
    SELECT * INTO i FROM planet_invasions WHERE id=NEW.id;
    SELECT * INTO s FROM invasion_scores WHERE invasion_id=i.id;
    IF i.progress IS DISTINCT FROM COALESCE((SELECT progress_after FROM invasion_victories WHERE invasion_id=i.id ORDER BY sequence DESC LIMIT 1),0)
       OR (i.captured_at IS NULL AND s.goal_reached)
       OR (i.captured_at IS NOT NULL AND (
         NOT EXISTS (SELECT 1 FROM planets WHERE id=i.planet_id AND core_faction_id IS NULL AND controlling_faction_id=i.attacker_faction_id)
         OR NOT s.goal_reached
         OR NOT (EXISTS (SELECT 1 FROM invasion_victories v WHERE v.invasion_id=i.id AND v.created_at=i.captured_at)
           OR EXISTS (SELECT 1 FROM outpost_rounds r JOIN invasion_outpost_objectives o ON o.outpost_id=r.outpost_id AND o.invasion_id=i.id
              WHERE r.operation_key='invasion:'||i.id AND r.captured_at=i.captured_at))
       )) THEN
        RAISE EXCEPTION 'invasion progress requires its durable receipts and atomic capture' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END $$;

CREATE FUNCTION guard_invasion_outpost_round() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE i planet_invasions;
BEGIN
    IF TG_OP='DELETE' THEN
        RAISE EXCEPTION 'outpost round history is immutable' USING ERRCODE='23514';
    END IF;
    IF TG_OP='UPDATE' AND (ROW(NEW.id,NEW.outpost_id,NEW.operation_key,NEW.round_number,NEW.owner_faction_id,NEW.created_at)
          IS DISTINCT FROM ROW(OLD.id,OLD.outpost_id,OLD.operation_key,OLD.round_number,OLD.owner_faction_id,OLD.created_at)
          OR (OLD.captured_at IS NOT NULL AND NEW IS DISTINCT FROM OLD)) THEN
        RAISE EXCEPTION 'outpost round history is immutable' USING ERRCODE='23514';
    END IF;
    IF NEW.operation_key LIKE 'invasion:%' AND NEW.captured_at IS NOT NULL THEN
        SELECT * INTO i FROM planet_invasions WHERE 'invasion:'||id=NEW.operation_key;
        IF i.id IS NULL OR i.captured_at IS NOT NULL OR NEW.captured_at<i.starts_at OR NEW.captured_at>=i.ends_at
           OR NEW.captured_by_faction_id NOT IN(i.attacker_faction_id,i.defender_faction_id)
           OR NOT EXISTS (SELECT 1 FROM outposts o JOIN locations l ON l.id=o.location_id JOIN planets p ON p.id=l.planet_id
               WHERE o.id=NEW.outpost_id AND p.id=i.planet_id AND p.core_faction_id IS NULL AND p.controlling_faction_id=i.defender_faction_id)
           OR NOT EXISTS (SELECT 1 FROM outpost_strikes s JOIN characters c ON c.id=s.character_id
               WHERE s.round_id=NEW.id AND s.hp_after=0 AND c.faction_id=NEW.captured_by_faction_id) THEN
            RAISE EXCEPTION 'invasion outpost capture requires an eligible final strike' USING ERRCODE='23514';
        END IF;
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER outpost_rounds_invasion_guard BEFORE INSERT OR UPDATE OR DELETE ON outpost_rounds
    FOR EACH ROW EXECUTE FUNCTION guard_invasion_outpost_round();

CREATE FUNCTION validate_invasion_outpost_settlement() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF NEW.captured_at IS NOT NULL AND EXISTS (
      SELECT 1 FROM planet_invasions i JOIN invasion_scores s ON s.invasion_id=i.id
      WHERE NEW.operation_key='invasion:'||i.id AND i.captured_at IS NULL AND s.goal_reached
    ) THEN
        RAISE EXCEPTION 'winning outpost requires atomic invasion settlement' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END $$;
CREATE CONSTRAINT TRIGGER outpost_rounds_invasion_settled AFTER INSERT OR UPDATE ON outpost_rounds
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION validate_invasion_outpost_settlement();

-- A running campaign may already have enough genuine held weight when this
-- feature is installed. Settle it without rewriting its battle ledger.
-- Settlement reconstructs the winning timestamp from its durable receipts.
SELECT settle_invasion_score(i.id,i.starts_at)
FROM planet_invasions i JOIN invasion_scores s ON s.invasion_id=i.id
WHERE s.goal_reached AND i.captured_at IS NULL AND i.starts_at<=clock_timestamp() AND clock_timestamp()<i.ends_at
ORDER BY i.id;

COMMIT;
