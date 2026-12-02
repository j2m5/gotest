BEGIN;
-- Refuse to discard paid training, inventory or pending deliveries.
LOCK TABLE craft_jobs,character_professions,character_materials IN ACCESS EXCLUSIVE MODE;
DO $$ BEGIN
    IF EXISTS(SELECT FROM character_professions) OR EXISTS(SELECT FROM craft_jobs) OR EXISTS(SELECT FROM character_materials) THEN
        RAISE EXCEPTION 'crafting progress exists' USING ERRCODE='23514';
    END IF;
END $$;
DROP TABLE craft_jobs,craft_training_receipts,character_materials,character_recipes,character_professions,
           craft_recipe_outputs,craft_recipe_ingredients,craft_recipes,craft_missions,craft_materials,craft_professions;
COMMIT;
