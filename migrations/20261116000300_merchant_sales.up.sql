BEGIN;

CREATE TABLE merchant_buy_prices (
 merchant_id INT NOT NULL REFERENCES merchants(id),
 item_template_id INT NOT NULL REFERENCES item_templates(id),
 price_credits BIGINT NOT NULL CHECK(price_credits>0),
 active BOOLEAN NOT NULL DEFAULT true,
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 updated_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
 PRIMARY KEY(merchant_id,item_template_id)
);
CREATE INDEX merchant_buy_prices_template_idx ON merchant_buy_prices(item_template_id);
CREATE TRIGGER merchant_buy_prices_updated_at BEFORE UPDATE ON merchant_buy_prices
 FOR EACH ROW EXECUTE FUNCTION set_row_updated_at();

ALTER TABLE character_items ADD COLUMN sold_at TIMESTAMPTZ
 CHECK(sold_at IS NULL OR (isfinite(sold_at) AND sold_at>=created_at));
CREATE INDEX character_items_available_idx ON character_items(character_id,id DESC) WHERE sold_at IS NULL;

CREATE TABLE merchant_sales (
 id BIGSERIAL PRIMARY KEY,
 character_id INT NOT NULL REFERENCES characters(id) ON DELETE CASCADE,
 request_id VARCHAR(128) COLLATE "C" NOT NULL CHECK(request_id ~ '^[A-Za-z0-9][A-Za-z0-9:._/-]{0,127}$'),
 merchant_id INT NOT NULL REFERENCES merchants(id),
 item_id BIGINT NOT NULL UNIQUE,
 wallet_entry_id BIGINT NOT NULL UNIQUE REFERENCES wallet_entries(id),
 price_credits BIGINT NOT NULL CHECK(price_credits>0),
 created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp() CHECK(isfinite(created_at)),
 UNIQUE(character_id,request_id),
 FOREIGN KEY(character_id,item_id) REFERENCES character_items(character_id,id)
);
CREATE INDEX merchant_sales_merchant_idx ON merchant_sales(merchant_id);

CREATE FUNCTION protect_merchant_sale() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='DELETE' AND NOT EXISTS(SELECT 1 FROM characters WHERE id=OLD.character_id) THEN RETURN OLD; END IF;
 RAISE EXCEPTION 'merchant sale receipts are immutable' USING ERRCODE='23514';
END $$;
CREATE TRIGGER merchant_sales_immutable BEFORE UPDATE OR DELETE ON merchant_sales
 FOR EACH ROW EXECUTE FUNCTION protect_merchant_sale();

CREATE FUNCTION guard_sold_item() RETURNS TRIGGER LANGUAGE plpgsql AS $$
BEGIN
 IF TG_OP='UPDATE' AND OLD.sold_at IS NOT NULL AND
    ROW(NEW.id,NEW.character_id,NEW.item_template_id,NEW.created_at,NEW.sold_at) IS DISTINCT FROM
    ROW(OLD.id,OLD.character_id,OLD.item_template_id,OLD.created_at,OLD.sold_at) THEN
  RAISE EXCEPTION 'sold item identity and sale time are immutable' USING ERRCODE='23514';
 END IF;
 IF NEW.sold_at IS NOT NULL AND EXISTS(SELECT 1 FROM character_equipment WHERE item_id=NEW.id) THEN
  RAISE EXCEPTION 'equipped item cannot be sold' USING ERRCODE='23514';
 END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER character_items_sold_guard BEFORE INSERT OR UPDATE ON character_items
 FOR EACH ROW EXECUTE FUNCTION guard_sold_item();

CREATE FUNCTION guard_equipment_available_item() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE available BOOLEAN;
BEGIN
 SELECT sold_at IS NULL INTO available FROM character_items WHERE id=NEW.item_id FOR SHARE;
 IF available IS NOT TRUE THEN RAISE EXCEPTION 'sold or missing item cannot be equipped' USING ERRCODE='23514'; END IF;
 RETURN NEW;
END $$;
CREATE TRIGGER character_equipment_available_guard BEFORE INSERT OR UPDATE ON character_equipment
 FOR EACH ROW EXECUTE FUNCTION guard_equipment_available_item();

-- Both directions are checked at commit; sold_at and its immutable receipt
-- must agree, while allowing the existing owner-deletion cascade.
CREATE FUNCTION validate_merchant_sale_state() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE target_id BIGINT; owner_id INT; sold TIMESTAMPTZ;
BEGIN
 IF TG_TABLE_NAME='character_items' THEN target_id:=NEW.id; ELSE target_id:=NEW.item_id; END IF;
 SELECT character_id,sold_at INTO owner_id,sold FROM character_items WHERE id=target_id;
 IF NOT FOUND THEN RETURN NULL; END IF;
 IF sold IS NULL OR NOT EXISTS(SELECT 1 FROM merchant_sales WHERE item_id=target_id AND character_id=owner_id AND created_at=sold) THEN
  RAISE EXCEPTION 'sold item and sale receipt must be committed together' USING ERRCODE='23514';
 END IF;
 RETURN NULL;
END $$;
CREATE CONSTRAINT TRIGGER merchant_sales_state AFTER INSERT ON merchant_sales
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION validate_merchant_sale_state();
CREATE CONSTRAINT TRIGGER character_items_sale_state AFTER INSERT OR UPDATE ON character_items
 DEFERRABLE INITIALLY DEFERRED FOR EACH ROW WHEN(NEW.sold_at IS NOT NULL)
 EXECUTE FUNCTION validate_merchant_sale_state();

COMMIT;
