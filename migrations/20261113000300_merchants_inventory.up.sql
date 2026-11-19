BEGIN;

CREATE TABLE merchants (
    id SERIAL PRIMARY KEY,
    code VARCHAR(64) NOT NULL UNIQUE CHECK (code ~ '^[a-z][a-z0-9_]*$'),
    name VARCHAR(100) NOT NULL CHECK (char_length(btrim(name)) > 0),
    description TEXT NOT NULL DEFAULT '',
    image VARCHAR(255) NOT NULL DEFAULT '',
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE TRIGGER merchants_updated_at BEFORE UPDATE ON merchants
    FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

CREATE TABLE merchant_offers (
    id SERIAL PRIMARY KEY,
    merchant_id INT NOT NULL REFERENCES merchants(id),
    item_template_id INT NOT NULL REFERENCES item_templates(id),
    price_credits BIGINT NOT NULL CHECK (price_credits > 0),
    active BOOLEAN NOT NULL DEFAULT true,
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (merchant_id,item_template_id)
);
CREATE INDEX merchant_offers_item_idx ON merchant_offers(item_template_id);
CREATE TRIGGER merchant_offers_updated_at BEFORE UPDATE ON merchant_offers
    FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

CREATE TABLE character_items (
    id BIGSERIAL PRIMARY KEY,
    character_id INT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    item_template_id INT NOT NULL REFERENCES item_templates(id),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (character_id,id)
);
CREATE INDEX character_items_template_idx ON character_items(item_template_id);
CREATE TRIGGER character_items_updated_at BEFORE UPDATE ON character_items
    FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

-- Durable command receipts outlive catalog edits. Items referenced by a receipt
-- must retain their identity; future disposal should use a status, not DELETE.
CREATE TABLE merchant_purchases (
    id BIGSERIAL PRIMARY KEY,
    character_id INT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
    request_id VARCHAR(128) COLLATE "C" NOT NULL CHECK (request_id ~ '^[A-Za-z0-9][A-Za-z0-9:._/-]{0,127}$'),
    offer_id INT NOT NULL REFERENCES merchant_offers(id),
    item_id BIGINT NOT NULL UNIQUE,
    wallet_entry_id BIGINT NOT NULL UNIQUE REFERENCES wallet_entries(id),
    price_credits BIGINT NOT NULL CHECK (price_credits > 0),
    created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    UNIQUE (character_id,request_id),
    FOREIGN KEY (character_id,item_id) REFERENCES character_items(character_id,id)
);
CREATE INDEX merchant_purchases_offer_idx ON merchant_purchases(offer_id);
CREATE FUNCTION protect_merchant_purchase() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
    IF TG_OP = 'DELETE' AND NOT EXISTS (SELECT 1 FROM characters WHERE id=OLD.character_id) THEN
        RETURN OLD;
    END IF;
    RAISE EXCEPTION 'merchant: purchase receipts are immutable' USING ERRCODE='23514';
END $$;
CREATE TRIGGER merchant_purchases_immutable BEFORE UPDATE OR DELETE ON merchant_purchases
    FOR EACH ROW EXECUTE FUNCTION protect_merchant_purchase();

COMMIT;
