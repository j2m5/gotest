CREATE INDEX crafting_discovery_history ON craft_jobs (character_id, id DESC)
    WHERE eligible_for_discovery AND completed_at IS NOT NULL;
