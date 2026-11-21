CREATE TABLE location_npc_health (
    location_npc_id INT PRIMARY KEY REFERENCES location_npcs(id) ON DELETE CASCADE,
    max_hp INT NOT NULL CHECK (max_hp > 0)
);
