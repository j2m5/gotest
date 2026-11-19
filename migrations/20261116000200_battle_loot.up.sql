BEGIN;

-- Chosen privately at start; NULL is a durable no-drop result. Encounters that
-- predate this migration have no row and never receive retroactive loot.
CREATE TABLE battle_loot_rolls (
    battle_id BIGINT PRIMARY KEY REFERENCES battle_executions(battle_id),
    item_template_id INT REFERENCES item_templates(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp() CHECK (isfinite(created_at))
);
CREATE INDEX battle_loot_rolls_template_idx ON battle_loot_rolls(item_template_id);

CREATE TABLE battle_item_rewards (
    battle_id BIGINT PRIMARY KEY REFERENCES battle_loot_rolls(battle_id),
    character_id INT NOT NULL REFERENCES characters(id),
    item_id BIGINT NOT NULL UNIQUE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp() CHECK (isfinite(created_at)),
    FOREIGN KEY (character_id,item_id) REFERENCES character_items(character_id,id)
);
CREATE INDEX battle_item_rewards_character_idx ON battle_item_rewards(character_id);

CREATE FUNCTION protect_battle_loot_history() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    RAISE EXCEPTION 'battle loot history is immutable' USING ERRCODE='23514';
END $$;
CREATE TRIGGER battle_loot_rolls_immutable BEFORE UPDATE OR DELETE ON battle_loot_rolls
    FOR EACH ROW EXECUTE FUNCTION protect_battle_loot_history();
CREATE TRIGGER battle_item_rewards_immutable BEFORE UPDATE OR DELETE ON battle_item_rewards
    FOR EACH ROW EXECUTE FUNCTION protect_battle_loot_history();

-- The reward is inserted before the battle's final update in the same atomic
-- operation. Validate the final state at commit, including owner and template.
CREATE FUNCTION validate_battle_item_reward() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF NOT EXISTS (
        SELECT 1 FROM battles b JOIN battle_loot_rolls p ON p.battle_id=b.id
        JOIN character_items i ON i.id=NEW.item_id
        WHERE b.id=NEW.battle_id AND b.status='won'
          AND b.character_id=NEW.character_id AND i.character_id=NEW.character_id
          AND i.item_template_id=p.item_template_id
    ) THEN
        RAISE EXCEPTION 'battle loot requires a victory and its planned item for the same character' USING ERRCODE='23514';
    END IF;
    RETURN NEW;
END $$;
CREATE CONSTRAINT TRIGGER battle_item_rewards_valid AFTER INSERT ON battle_item_rewards
    DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION validate_battle_item_reward();

COMMIT;
