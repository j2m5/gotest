-- A second level-15 main-hand offer. Source models supply the appearance.
-- The damage and Alacrity trade-off is shared by all eight classes.
WITH appearances(class_code, name, slug, source_id) AS (
    VALUES
    ('sith_warrior', 'Облегчённый световой меч соперника', 'primal-rival-lightsaber', '16140918112217756167'),
    ('sith_inquisitor', 'Облегчённый двуклинковый меч приверженца', 'primal-follower-double-bladed-lightsaber', '16141088429252824611'),
    ('jedi_knight', 'Облегчённый световой меч ученика суверена', 'sovrans-disciple-lightsaber', '16141006634354417066'),
    ('jedi_consular', 'Облегчённый двуклинковый меч соперника', 'sovrans-rival-double-bladed-lightsaber', '16141116155205933805'),
    ('imperial_agent', 'Лёгкая снайперская винтовка', 'light-sniper-rifle-2', '16141049134458223358'),
    ('bounty_hunter', 'Облегчённый бронзиевый бластер', 'bronzium-blaster', '16140928912100248465'),
    ('smuggler', 'Облегчённый звуковой бластер', 'heavy-sonic-blaster', '16141139193001837025'),
    ('trooper', 'Облегчённая ионная винтовка X', 'ion-x-blaster-rifle', '16140924162706230077')
)
INSERT INTO item_templates(code, name, class_id, slot, required_level, quality, icon,
                           weapon_damage, force_tech_power, alacrity, source_url, source_id)
SELECT c.code || '_swift_weapon_15', a.name, c.id, 'main_hand', 15, 'premium',
       'images/items/' || c.code || '_swift_weapon_15.png', 7, 14, 480,
       'https://swtor.jedipedia.net/en/itm/' || a.slug, a.source_id
FROM appearances a JOIN classes c ON c.code = a.class_code
ON CONFLICT (code) DO NOTHING;

WITH stock AS (
    SELECT m.id AS merchant_id, t.id AS item_template_id
    FROM merchants m CROSS JOIN classes c
    JOIN item_templates t ON t.class_id = c.id AND t.code = c.code || '_swift_weapon_15'
    WHERE m.code = 'equipment' AND c.code IN (
        'sith_warrior', 'sith_inquisitor', 'jedi_knight', 'jedi_consular',
        'imperial_agent', 'bounty_hunter', 'smuggler', 'trooper'
    )
), offers AS (
    INSERT INTO merchant_offers(merchant_id, item_template_id, price_credits)
    SELECT merchant_id, item_template_id, 75 FROM stock
    ON CONFLICT (merchant_id, item_template_id) DO NOTHING
)
INSERT INTO merchant_buy_prices(merchant_id, item_template_id, price_credits)
SELECT merchant_id, item_template_id, 18 FROM stock
ON CONFLICT (merchant_id, item_template_id) DO NOTHING;
