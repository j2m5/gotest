BEGIN;

CREATE TABLE craft_professions (
    id serial PRIMARY KEY, code text NOT NULL UNIQUE, name text NOT NULL,
    kind text NOT NULL CHECK (kind IN ('crafting','gathering','mission')),
    production boolean GENERATED ALWAYS AS (kind='crafting') STORED,
    price_credits integer NOT NULL CHECK (price_credits>0), UNIQUE (id,production)
);
CREATE TABLE craft_materials (
    id serial PRIMARY KEY, code text NOT NULL UNIQUE, name text NOT NULL,
    profession_id integer NOT NULL, production boolean NOT NULL DEFAULT false CHECK (NOT production),
    grade smallint NOT NULL CHECK (grade>0), source_url text NOT NULL,
    FOREIGN KEY (profession_id,production) REFERENCES craft_professions(id,production), UNIQUE (id,grade)
);
CREATE TABLE craft_missions (
    id serial PRIMARY KEY, code text NOT NULL UNIQUE, name text NOT NULL,
    material_id integer NOT NULL, grade smallint NOT NULL CHECK (grade>0),
    min_skill integer NOT NULL CHECK (min_skill>0), price_credits integer NOT NULL CHECK (price_credits>0),
    duration_seconds integer NOT NULL CHECK (duration_seconds>0),
    min_yield integer NOT NULL CHECK (min_yield>0), max_yield integer NOT NULL CHECK (max_yield>=min_yield),
    discovery_bp integer NOT NULL CHECK (discovery_bp BETWEEN 0 AND 10000),
    FOREIGN KEY (material_id,grade) REFERENCES craft_materials(id,grade)
);
CREATE TABLE craft_recipes (
    id serial PRIMARY KEY, code text NOT NULL UNIQUE, name text NOT NULL,
    profession_id integer NOT NULL, production boolean NOT NULL DEFAULT true CHECK (production),
    source text NOT NULL CHECK (source IN ('trainer','discovery')), grade smallint NOT NULL CHECK (grade>0),
    min_skill integer NOT NULL CHECK (min_skill>0), price_credits integer NOT NULL,
    duration_seconds integer NOT NULL CHECK (duration_seconds>0),
    CHECK ((source='trainer' AND price_credits>0) OR (source='discovery' AND price_credits=0)),
    FOREIGN KEY (profession_id,production) REFERENCES craft_professions(id,production), UNIQUE(id,profession_id)
);
CREATE TABLE craft_recipe_ingredients (
    recipe_id integer NOT NULL REFERENCES craft_recipes(id), material_id integer NOT NULL REFERENCES craft_materials(id),
    quantity integer NOT NULL CHECK (quantity>0), PRIMARY KEY(recipe_id,material_id)
);
CREATE TABLE craft_recipe_outputs (
    recipe_id integer NOT NULL REFERENCES craft_recipes(id), item_template_id integer NOT NULL REFERENCES item_templates(id),
    PRIMARY KEY(recipe_id,item_template_id)
);
CREATE TABLE character_professions (
    character_id integer NOT NULL REFERENCES characters(id) ON DELETE CASCADE, profession_id integer NOT NULL,
    slot smallint NOT NULL CHECK (slot BETWEEN 1 AND 3), production boolean GENERATED ALWAYS AS (slot=1) STORED,
    skill integer NOT NULL DEFAULT 1 CHECK (skill>0), created_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp(),
    PRIMARY KEY(character_id,profession_id), UNIQUE(character_id,slot),
    FOREIGN KEY(profession_id,production) REFERENCES craft_professions(id,production)
);
CREATE TRIGGER character_professions_updated BEFORE UPDATE ON character_professions FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();
CREATE TABLE character_recipes (
    character_id integer NOT NULL, recipe_id integer NOT NULL, profession_id integer NOT NULL,
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(character_id,recipe_id),
    FOREIGN KEY(character_id,profession_id) REFERENCES character_professions(character_id,profession_id) ON DELETE CASCADE,
    FOREIGN KEY(recipe_id,profession_id) REFERENCES craft_recipes(id,profession_id)
);
CREATE TABLE character_materials (
    character_id integer NOT NULL REFERENCES characters(id) ON DELETE CASCADE, material_id integer NOT NULL REFERENCES craft_materials(id),
    quantity bigint NOT NULL CHECK (quantity>=0), PRIMARY KEY(character_id,material_id),
    updated_at timestamptz NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER character_materials_updated BEFORE UPDATE ON character_materials FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();
CREATE TABLE craft_training_receipts (
    character_id integer NOT NULL REFERENCES characters(id) ON DELETE CASCADE, request_id varchar(128) NOT NULL,
    profession_id integer REFERENCES craft_professions(id), recipe_id integer REFERENCES craft_recipes(id),
    wallet_entry_id bigint NOT NULL UNIQUE REFERENCES wallet_entries(id), price_credits integer NOT NULL CHECK(price_credits>0),
    created_at timestamptz NOT NULL DEFAULT clock_timestamp(), PRIMARY KEY(character_id,request_id),
    CHECK(num_nonnulls(profession_id,recipe_id)=1)
);
CREATE TABLE craft_jobs (
    id bigserial PRIMARY KEY, character_id integer NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    request_id varchar(128) NOT NULL, profession_id integer NOT NULL REFERENCES craft_professions(id),
    mission_id integer REFERENCES craft_missions(id), recipe_id integer REFERENCES craft_recipes(id),
    item_template_id integer REFERENCES item_templates(id), material_id integer REFERENCES craft_materials(id),
    quantity integer, eligible_for_discovery boolean NOT NULL DEFAULT false, discovered_recipe_id integer REFERENCES craft_recipes(id),
    wallet_entry_id bigint UNIQUE REFERENCES wallet_entries(id), price_credits integer NOT NULL CHECK(price_credits>=0),
    started_at timestamptz NOT NULL, finishes_at timestamptz NOT NULL CHECK(finishes_at>started_at),
    completed_at timestamptz CHECK(completed_at>=finishes_at), item_id bigint UNIQUE REFERENCES character_items(id),
    UNIQUE(character_id,request_id),
    FOREIGN KEY(recipe_id,item_template_id) REFERENCES craft_recipe_outputs(recipe_id,item_template_id),
    CHECK ((mission_id IS NOT NULL AND recipe_id IS NULL AND item_template_id IS NULL AND material_id IS NOT NULL
            AND quantity IS NOT NULL AND quantity>0 AND price_credits>0 AND wallet_entry_id IS NOT NULL AND item_id IS NULL) OR
           (recipe_id IS NOT NULL AND item_template_id IS NOT NULL AND mission_id IS NULL AND material_id IS NULL AND quantity IS NULL
            AND price_credits=0 AND wallet_entry_id IS NULL AND NOT eligible_for_discovery AND ((completed_at IS NULL)=(item_id IS NULL)))),
    CHECK(discovered_recipe_id IS NULL OR eligible_for_discovery)
);
CREATE UNIQUE INDEX crafting_one_open_job ON craft_jobs(character_id) WHERE completed_at IS NULL;
CREATE INDEX crafting_due_jobs ON craft_jobs(finishes_at,character_id) WHERE completed_at IS NULL;
CREATE INDEX crafting_history ON craft_jobs(character_id,id DESC);
COMMIT;
