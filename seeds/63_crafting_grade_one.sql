-- All three crew-skill categories use the same trainer. Source names are from SWTOR.
INSERT INTO craft_professions(code,name,kind,price_credits) VALUES
 ('armstech','Оружейное дело','crafting',5),('artifice','Создание артефактов','crafting',5),
 ('armormech','Бронное дело','crafting',5),('synthweaving','Синтоткачество','crafting',5),
 ('cybertech','Кибертехника','crafting',5),('biochem','Биохимия','crafting',5),
 ('scavenging','Разбор техники','gathering',5),('archaeology','Археология','gathering',5),
 ('bioanalysis','Биоанализ','gathering',5),('slicing','Взлом систем','gathering',5),
 ('investigation','Расследование','mission',5),('treasure_hunting','Охота за сокровищами','mission',5),
 ('underworld_trading','Торговля на чёрном рынке','mission',5),('diplomacy','Дипломатия','mission',5)
ON CONFLICT (code) DO NOTHING;

WITH source(code,name,profession,slug) AS (VALUES
 ('desh','Деш','scavenging','desh'),('nylasteel','Ниласталь','investigation','nylasteel'),
 ('rubat','Кристалл рубат','archaeology','rubat-crystal'),('fire_node','Огненный самоцвет','treasure_hunting','fire-node'),
 ('terenthium','Терентиум','underworld_trading','terenthium'),('power_tube','Силовая трубка','slicing','power-tube'),
 ('cell_fiber','Диэлектрическое клеточное волокно','bioanalysis','dielectric-cell-fiber'),
 ('alien_blood','Образец крови инопланетного вида','diplomacy','alien-blood-sample'))
INSERT INTO craft_materials(code,name,profession_id,grade,source_url)
SELECT s.code,s.name,p.id,1,'https://swtor.jedipedia.net/en/itm/'||s.slug
FROM source s JOIN craft_professions p ON p.code=s.profession ON CONFLICT(code) DO NOTHING;

WITH titles(material,name) AS (VALUES ('desh','Разбор списанного спидера'),('nylasteel','Пропавшая партия сплава'),
 ('rubat','Кристаллы старой шахты'),('fire_node','Тайник картографа'),
 ('terenthium','Груз без манифеста'),('power_tube','Терминал ремонтного дока'),
 ('cell_fiber','Образцы из теплицы'),('alien_blood','Обмен с полевым госпиталем'))
INSERT INTO craft_missions(code,name,material_id,grade,min_skill,price_credits,duration_seconds,min_yield,max_yield,discovery_bp)
SELECT 'collect_'||m.code,t.name,m.id,m.grade,1,5,60,2,4,500 FROM titles t JOIN craft_materials m ON m.code=t.material
ON CONFLICT(code) DO NOTHING;

WITH families(profession,name,level) AS (VALUES ('armstech','Полевое стрелковое оружие',5),('artifice','Полевой световой меч',5),
 ('armormech','Сборный нагрудник',10),('synthweaving','Усиленное одеяние',10),
 ('cybertech','Полевой ретранслятор',10),('biochem','Адаптивный имплант',10)),
 tiers(source,suffix,price,extra) AS (VALUES ('trainer',' МК-I',3,0),('discovery',' МК-II',0,30))
INSERT INTO craft_recipes(code,name,profession_id,source,grade,min_skill,price_credits,duration_seconds)
SELECT f.profession||'_'||s.source,f.name||s.suffix,p.id,s.source,1,1,s.price,60+6*f.level+s.extra
FROM families f JOIN craft_professions p ON p.code=f.profession CROSS JOIN tiers s ON CONFLICT(code) DO NOTHING;

WITH pairs(profession,primary_material,secondary_material) AS (VALUES
 ('armstech','desh','nylasteel'),('artifice','rubat','fire_node'),('armormech','desh','terenthium'),
 ('synthweaving','rubat','terenthium'),('cybertech','desh','power_tube'),('biochem','cell_fiber','alien_blood'))
INSERT INTO craft_recipe_ingredients(recipe_id,material_id,quantity)
SELECT r.id,m.id,(CASE WHEN m.code=f.primary_material THEN 2 ELSE 1 END)*(CASE r.source WHEN 'trainer' THEN 1 ELSE 2 END)
FROM pairs f JOIN craft_professions p ON p.code=f.profession JOIN craft_recipes r ON r.profession_id=p.id AND r.grade=1
JOIN craft_materials m ON m.code IN (f.primary_material,f.secondary_material)
ON CONFLICT(recipe_id,material_id) DO NOTHING;

-- Weapons and armor reuse each class's own low-level appearance. The electronic
-- accessories have a shared device chassis and a class-specific calibration.
WITH variants(class_code,force_user,weapon,armor,callsign) AS (VALUES
 ('sith_warrior',true,'Штурмовой меч воина','Боевая кираса воина','Натиск'),
 ('sith_inquisitor',true,'Ритуальный меч инквизитора','Облачение инквизитора','Молния'),
 ('jedi_knight',true,'Боевой меч рыцаря','Защитная туника рыцаря','Оплот'),
 ('jedi_consular',true,'Световой меч консула','Мантия консула','Равновесие'),
 ('bounty_hunter',false,'Бластер следопыта','Панцирь охотника','Следопыт'),
 ('imperial_agent',false,'Снайперская винтовка агента','Бронежилет разведчика','Тень'),
 ('trooper',false,'Штурмовая пушка солдата','Нагрудник ударного отряда','Авангард'),
 ('smuggler',false,'Бластер капитана','Защитный жилет капитана','Вольный курс')),
 accessories(profession,source,slug,guid,icon) AS (VALUES
 ('cybertech','trainer','terenthium-adept-relay','16140997057897572261','craft_relay_prototype'),
 ('cybertech','discovery','agrinium-adept-relay','16140906188939899886','craft_relay_artifact'),
 ('biochem','trainer','biochemical-adept-package','16141030788733663508','craft_implant_prototype'),
 ('biochem','discovery','alien-blood-adept-package','16140987055366581906','craft_implant_artifact')),
 models AS (
 SELECT c.id AS class_id,c.code AS class_code,r.id AS recipe_id,p.code AS profession,r.code AS recipe_code,r.source,
     CASE p.code WHEN 'armstech' THEN v.weapon WHEN 'artifice' THEN v.weapon WHEN 'armormech' THEN v.armor
       WHEN 'synthweaving' THEN v.armor WHEN 'cybertech' THEN 'Полевой ретранслятор «'||v.callsign||'»'
       ELSE 'Адаптивный имплант «'||v.callsign||'»' END AS title,
     CASE WHEN p.code IN ('armstech','artifice') THEN 'main_hand' WHEN p.code IN ('armormech','synthweaving') THEN 'chest'
       WHEN p.code='cybertech' THEN 'ear' ELSE 'implant' END AS slot,
     COALESCE('images/items/'||a.icon||'.png',t.icon) AS icon,
     COALESCE('https://swtor.jedipedia.net/en/itm/'||a.slug,t.source_url) AS url,COALESCE(a.guid,t.source_id) AS guid,
     CASE r.source WHEN 'discovery' THEN 1 ELSE 0 END AS bonus
 FROM variants v JOIN classes c ON c.code=v.class_code
 JOIN craft_professions p ON p.code IN ('cybertech','biochem') OR
     (v.force_user AND p.code IN ('artifice','synthweaving')) OR
     (NOT v.force_user AND p.code IN ('armstech','armormech'))
 JOIN craft_recipes r ON r.profession_id=p.id AND r.grade=1
 LEFT JOIN accessories a ON a.profession=p.code AND a.source=r.source
 LEFT JOIN item_templates t ON t.code=c.code||CASE WHEN p.code IN ('armstech','artifice') THEN '_trophy_weapon' ELSE '_starter_chest' END
)
INSERT INTO item_templates(code,name,description,class_id,slot,required_level,quality,icon,mastery,endurance,power,
    weapon_damage,force_tech_power,armor_rating,source_url,source_id)
SELECT 'craft_'||recipe_code||'_'||class_code,title||CASE bonus WHEN 0 THEN ' МК-I' ELSE ' МК-II' END,
    'Изготовлено по ремесленной схеме первого грейда.',class_id,slot,CASE slot WHEN 'main_hand' THEN 5 ELSE 10 END,
    CASE bonus WHEN 0 THEN 'prototype' ELSE 'artifact' END,icon,
    CASE slot WHEN 'chest' THEN 10+bonus WHEN 'main_hand' THEN 0 ELSE 2+bonus END,
    CASE slot WHEN 'chest' THEN 12+bonus WHEN 'implant' THEN 2+bonus ELSE 0 END,
    CASE slot WHEN 'chest' THEN 3 WHEN 'ear' THEN 2+bonus ELSE 0 END,
    CASE slot WHEN 'main_hand' THEN 6+bonus ELSE 0 END,CASE slot WHEN 'main_hand' THEN 12+2*bonus ELSE 0 END,
    CASE slot WHEN 'chest' THEN 40+2*bonus ELSE 0 END,url,guid FROM models
ON CONFLICT(code) DO NOTHING;

INSERT INTO craft_recipe_outputs(recipe_id,item_template_id)
SELECT r.id,t.id FROM craft_recipes r CROSS JOIN classes c JOIN item_templates t ON t.class_id=c.id
WHERE t.code='craft_'||r.code||'_'||c.code ON CONFLICT(recipe_id,item_template_id) DO NOTHING;
