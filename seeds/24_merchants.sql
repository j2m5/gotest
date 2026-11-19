-- Separate fixed definitions: lower stats and premium-quality class appearances.
-- This is an initial catalog, not a rebalance script: reruns preserve edits.
INSERT INTO item_templates(code,name,description,class_id,slot,required_level,quality,icon,
    mastery,endurance,power,armor_rating,source_url,source_id)
SELECT replace(code,'_starter_','_vendor_'),
    CASE WHEN slot='chest' AND name LIKE 'Одеяние%' THEN 'Походное '
         WHEN slot='chest' THEN 'Походная ' ELSE 'Походные ' END || lower(name),
    'Простая экипировка для первых вылазок. Продаётся за кредиты.',
    class_id,slot,10,'premium',replace(icon,'_starter_','_vendor_'),
    CASE WHEN slot='chest' THEN 8 ELSE 5 END,
    CASE WHEN slot='chest' THEN 10 ELSE 6 END,
    CASE WHEN slot='chest' THEN 2 ELSE 1 END,
    CASE WHEN slot='chest' THEN 32 ELSE 16 END,
    source_url,source_id
FROM item_templates WHERE code LIKE '%\_starter\_%' ESCAPE '\'
ON CONFLICT (code) DO NOTHING;

INSERT INTO merchants(code,name,description,image)
VALUES ('equipment','Торговец экипировкой',
    'Походная экипировка для вашего класса. Всё необходимое для первых вылазок.',
    'images/scenes/merchant.jpg')
ON CONFLICT (code) DO NOTHING;

INSERT INTO merchant_offers(merchant_id,item_template_id,price_credits)
SELECT m.id,t.id,CASE WHEN t.slot='chest' THEN 30 ELSE 20 END
FROM merchants m CROSS JOIN item_templates t
WHERE m.code='equipment' AND t.code LIKE '%\_vendor\_%' ESCAPE '\'
ON CONFLICT (merchant_id,item_template_id) DO NOTHING;
