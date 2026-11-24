CREATE TABLE location_npc_attack_steps (
    location_npc_id INTEGER NOT NULL REFERENCES location_npcs(id) ON DELETE CASCADE,
    position SMALLINT NOT NULL CHECK (position BETWEEN 1 AND 16),
    attack_code TEXT NOT NULL CHECK (attack_code IN ('npc_strike', 'npc_heavy_strike')),
    delay_ms INTEGER NOT NULL CHECK (delay_ms BETWEEN 1000 AND 60000),
    PRIMARY KEY (location_npc_id, position)
);
