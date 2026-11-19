-- Independent vendor purchase prices; repeat seeding preserves manual edits.
INSERT INTO merchant_buy_prices(merchant_id,item_template_id,price_credits)
SELECT m.id,t.id,CASE WHEN t.quality='prototype' THEN CASE t.slot WHEN 'chest' THEN 12 ELSE 8 END
 ELSE CASE t.slot WHEN 'chest' THEN 7 ELSE 5 END END
FROM merchants m CROSS JOIN item_templates t JOIN classes c ON c.id=t.class_id
WHERE m.code='equipment' AND t.code IN (
 c.code||'_starter_chest',c.code||'_starter_hands',c.code||'_starter_feet',
 c.code||'_vendor_chest',c.code||'_vendor_hands',c.code||'_vendor_feet')
ON CONFLICT(merchant_id,item_template_id) DO NOTHING;
