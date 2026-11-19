BEGIN;

-- Monolithic equipment definitions; ownership and sockets belong to later modules.
CREATE TABLE item_templates (
    id SERIAL PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE CHECK (code ~ '^[a-z][a-z0-9_]*$'),
    name VARCHAR(100) NOT NULL CHECK (char_length(btrim(name)) > 0),
    description TEXT NOT NULL DEFAULT '',
    class_id INT NOT NULL REFERENCES classes(id),
    slot VARCHAR(16) NOT NULL CHECK (slot IN ('head','chest','wrists','hands','waist','legs','feet','main_hand','off_hand','ear','implant','relic')),
    required_level SMALLINT NOT NULL REFERENCES levels(level),
    quality VARCHAR(16) NOT NULL CHECK (quality IN ('standard','premium','prototype','artifact','legendary')),
    icon VARCHAR(255) NOT NULL CHECK (icon ~ '^images/items/[a-z0-9_]+[.]png$'),
    mastery INT NOT NULL DEFAULT 0 CHECK (mastery >= 0),
    endurance INT NOT NULL DEFAULT 0 CHECK (endurance >= 0),
    power INT NOT NULL DEFAULT 0 CHECK (power >= 0),
    force_tech_power INT NOT NULL DEFAULT 0 CHECK (force_tech_power >= 0),
    accuracy INT NOT NULL DEFAULT 0 CHECK (accuracy >= 0),
    alacrity INT NOT NULL DEFAULT 0 CHECK (alacrity >= 0),
    critical INT NOT NULL DEFAULT 0 CHECK (critical >= 0),
    defense INT NOT NULL DEFAULT 0 CHECK (defense >= 0),
    shield INT NOT NULL DEFAULT 0 CHECK (shield >= 0),
    absorption INT NOT NULL DEFAULT 0 CHECK (absorption >= 0),
    armor_rating INT NOT NULL DEFAULT 0 CHECK (armor_rating >= 0),
    source_url TEXT NOT NULL CHECK (char_length(btrim(source_url)) > 0),
    source_id VARCHAR(64) NOT NULL CHECK (char_length(btrim(source_id)) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX item_templates_class_level_idx ON item_templates(class_id,required_level,code);
CREATE TRIGGER item_templates_updated_at BEFORE UPDATE ON item_templates
    FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

CREATE TABLE loot_tables (
    id SERIAL PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE CHECK (code ~ '^[a-z][a-z0-9_]*$'),
    name VARCHAR(100) NOT NULL CHECK (char_length(btrim(name)) > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER loot_tables_updated_at BEFORE UPDATE ON loot_tables
    FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

-- Relative weights apply after filtering by class and the NPC's level.
CREATE TABLE loot_table_entries (
    loot_table_id INT NOT NULL REFERENCES loot_tables(id),
    item_template_id INT NOT NULL REFERENCES item_templates(id),
    weight INT NOT NULL DEFAULT 1 CHECK (weight > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY (loot_table_id,item_template_id)
);
CREATE INDEX loot_table_entries_item_idx ON loot_table_entries(item_template_id);
CREATE TRIGGER loot_table_entries_updated_at BEFORE UPDATE ON loot_table_entries
    FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

-- A placement has a definite level/rank; shared NPC prototypes do not.
-- One roll per victory, then at most one item from the eligible entries.
CREATE TABLE npc_loot_tables (
    location_npc_id INT PRIMARY KEY REFERENCES location_npcs(id),
    loot_table_id INT NOT NULL REFERENCES loot_tables(id),
    drop_chance_bp SMALLINT NOT NULL CHECK (drop_chance_bp BETWEEN 0 AND 10000),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE INDEX npc_loot_tables_table_idx ON npc_loot_tables(loot_table_id);
CREATE TRIGGER npc_loot_tables_updated_at BEFORE UPDATE ON npc_loot_tables
    FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

COMMIT;
