-- The ability template supplies rank 1. Upgrades share its identity and cooldown.
CREATE TABLE ability_ranks (
    ability_id INTEGER NOT NULL REFERENCES abilities(id) ON DELETE CASCADE,
    rank SMALLINT NOT NULL CHECK (rank > 1),
    required_level SMALLINT NOT NULL REFERENCES levels(level) CHECK (required_level > 1),
    damage INTEGER NOT NULL CHECK (damage >= 0),
    mp_cost INTEGER NOT NULL CHECK (mp_cost >= 0),
    PRIMARY KEY (ability_id, rank),
    UNIQUE (ability_id, required_level)
);
