BEGIN;
DO $$ BEGIN
 IF EXISTS(SELECT 1 FROM merchant_sales) OR EXISTS(SELECT 1 FROM character_items WHERE sold_at IS NOT NULL) THEN
  RAISE EXCEPTION 'cannot remove merchant sale history; restore a pre-sales backup to downgrade';
 END IF;
END $$;
DROP TRIGGER character_items_sale_state ON character_items;
DROP TRIGGER character_items_sold_guard ON character_items;
DROP TRIGGER character_equipment_available_guard ON character_equipment;
DROP TABLE merchant_sales;
DROP TABLE merchant_buy_prices;
DROP FUNCTION validate_merchant_sale_state();
DROP FUNCTION guard_equipment_available_item();
DROP FUNCTION guard_sold_item();
DROP FUNCTION protect_merchant_sale();
DROP INDEX character_items_available_idx;
ALTER TABLE character_items DROP COLUMN sold_at;
COMMIT;
