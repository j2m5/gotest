ALTER TABLE location_npcs
    ADD COLUMN experience_reward INTEGER CHECK (experience_reward > 0);
