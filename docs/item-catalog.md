# Предметы, торговец, экипировка и лут-листы

В основном каталоге 336 классовых шаблонов. В каждом из двух грейдов ремесла по 64 модели, по 16 на каждый вид изделия — оружие, нагрудники, ушные устройства и импланты. Остальные распределены по уровням. Восемь — стартовое оружие **1-го уровня**,
16 — оружие **5-го уровня**, восемь — нагрудники **7-го уровня**,
48 — нагрудники, перчатки и сапоги **10-го уровня**. На **15-м уровне** доступны 24 образца оружия и восемь вариантов наручей. На **20-м уровне** — восемь образцов трофейного оружия и восемь поясов, на **25-м** — по восемь вариантов поножей и шлемов. На **30-м уровне** у каждого класса есть трофейное оружие и перчатки, на **35-м** — сапоги и нагрудник, на **40-м** — наручи и пояс, на **45-м** — поножи и шлем.
У каждого класса свои названия и иконки. Характеристики каждой модели одинаковы
для всех восьми классов. Торговец продаёт 56
предметов качества `premium`, а с NPC выпадают 144 трофейных предмета качества `prototype`.

Ремесло, торговец и победы над NPC выдают личные экземпляры в инвентарь. Надетые вещи увеличивают
характеристики персонажа и учитываются в PvE. Победа приносит опыт, кредиты и, при
успешном броске добычи, один предмет. Покупка и хранение вещи без надевания не влияют
на характеристики.

## Улучшенные схемы

В ресурсной миссии можно изучить неизвестную схему МК-II своей производственной профессии в дополнение к материалам. У каждого персонажа свой счётчик для каждого грейда. Например, шесть неудачных вылазок за кристаллами рубат повышают шанс и в следующей миссии за огненным самоцветом. На кристаллы некстор второго грейда эта серия не влияет.

| Подходящая попытка | Шанс найти схему в этой миссии |
| --- | ---: |
| 1–6 | 5% |
| 7, 8, 9 | 7%, 9%, 11% |
| 10–19 | От 13% до 31% с шагом в 2 процентных пункта |
| 20 | 100% |

Учитываются завершённые миссии, в которых на старте хватало производственного навыка и оставалась неизвестная схема того же грейда. Результат фиксируется при оплате. Перезапуск игры или повтор запроса его сохраняет. Схема изучается при завершении миссии, после чего серия заканчивается. Мастерская показывает шанс следующей попытки, когда персонаж свободен и миссия подходит для поиска.

## Ремесло первого грейда

Шесть базовых рецептов дают синие прототипы, шесть найденных схем — фиолетовые артефакты. На выбор доступны 32 классовые модели каждого качества. Оружейник делает стрелковое оружие, создатель артефактов — световые мечи. Бронник и синтоткач изготавливают нагрудники технических и чувствительных к Силе классов соответственно. Кибертехник и биохимик могут выбрать любой из восьми классов. [Ремесленный каталог](../seeds/63_crafting_grade_one.sql)

| Изделие | Уровень для надевания | Синий прототип | Фиолетовый артефакт | Время изготовления |
| --- | ---: | --- | --- | --- |
| Оружие | 5 | 6 урона, 12 силы/техномощи | 7 урона, 14 силы/техномощи | 90 / 120 с |
| Нагрудник | 10 | 10 мастерства, 12 выносливости, 3 мощи, 40 брони | 11 мастерства, 13 выносливости, 3 мощи, 42 брони | 120 / 150 с |
| Ушное устройство | 10 | 2 мастерства, 2 мощи | 3 мастерства, 3 мощи | 120 / 150 с |
| Имплант | 10 | 2 мастерства, 2 выносливости | 3 мастерства, 3 выносливости | 120 / 150 с |

Базовый рецепт расходует 2 единицы основного сырья и 1 дополнительного, улучшенный — 4 и 2. Можно надеть два экземпляра импланта. Вместе с ушным устройством синий комплект даёт 6 мастерства, 4 выносливости и 2 мощи, а фиолетовый — 9, 6 и 3. Оформление взято с ранних устройств и имплантов SWTOR. [Синий ретранслятор](https://swtor.jedipedia.net/en/itm/terenthium-adept-relay) · [Фиолетовый ретранслятор](https://swtor.jedipedia.net/en/itm/agrinium-adept-relay) · [Синий имплант](https://swtor.jedipedia.net/en/itm/biochemical-adept-package) · [Фиолетовый имплант](https://swtor.jedipedia.net/en/itm/alien-blood-adept-package)

## Оружейные рецепты второго грейда

Оружие можно изготовить с производственным навыком 2 и надеть с 15-го уровня персонажа. У тренера базовый рецепт стоит 15 кредитов. При том же навыке в миссиях второго грейда можно найти улучшенную схему. Каждая вылазка стоит 15 кредитов, требует навык 2 в своей ресурсной профессии и за 90 секунд приносит 2–4 единицы одного материала.

| Профессия | Основной материал | Дополнительный материал | Материал первого грейда |
| --- | --- | --- | --- |
| Создание артефактов | Кристалл некстор, археология | Марилит, охота за сокровищами | 1 огненный самоцвет |
| Оружейное дело | Бронзиум, разбор техники | Пластиволокно, расследование | 1 единица ниластали |

Все четыре новых материала относятся ко второму грейду в SWTOR. [Кристалл некстор](https://swtor.jedipedia.net/en/itm/nextor-crystal) · [Марилит](https://swtor.jedipedia.net/en/itm/marilite) · [Бронзиум](https://swtor.jedipedia.net/en/itm/bronzium) · [Пластиволокно](https://swtor.jedipedia.net/en/itm/plastifiber)

Базовый рецепт расходует 3 единицы основного и 2 дополнительного материала, улучшенный — 6 и 4. Для каждой версии нужна ещё одна единица материала первого грейда. Синий образец изготавливается за 2 мин 30 с и даёт 12 урона оружия и 24 силы/техномощи, как классовый трофей 15-го уровня. Фиолетовый занимает 3 мин и даёт 13 и 26. Для каждого из восьми классов предусмотрены свои название и внешний вид. [Каталог рецептов](../seeds/64_crafting_grade_two_weapons.sql)

Если после первого синего изделия остался прежний вспомогательный материал, покупка рецепта и сбор на первый синий образец второго грейда стоят 45–60 кредитов. При выходе 3–4 единиц основного материала хватит двух миссий, при выходе 2 потребуется третья. Полное время работ составляет от 5 мин 30 с до 7 мин.

## Нагрудники второго грейда

Бронник изготавливает нагрудники для имперского агента, охотника за головами, контрабандиста и солдата. Синтоткач шьёт облачения для ситха-воина, ситха-инквизитора, джедая-рыцаря и джедая-консула. Каждый рецепт даёт выбор из четырёх классовых моделей. Для изготовления нужен навык профессии 2, для надевания — **20-й уровень** и подходящий класс. [Каталог моделей и рецептов](../seeds/65_crafting_grade_two_chests.sql)

Бронник добывает бронзиум разбором техники, синтоткач — кристаллы некстор с помощью археологии. Обоим нужна торговля на чёрном рынке. Сохраните терентиум с первой вылазки. При навыке торговли 2 открывается «Сделка на ночном рынке». Она стоит 15 кредитов и за 90 секунд приносит 2–4 единицы [муллинина](https://swtor.jedipedia.net/en/itm/mullinine).

| Модель | Бронзиум или некстор | Муллинин | Терентиум | Изготовление | Мастерство | Выносливость | Мощь | Броня |
| --- | ---: | ---: | ---: | ---: | ---: | ---: | ---: | ---: |
| Синий прототип МК-I | 3 | 2 | 1 | 3 мин | 12 | 14 | 3 | 43 |
| Фиолетовый артефакт МК-II | 6 | 4 | 1 | 3 мин 30 с | 12 | 15 | 3 | 44 |

Тренер продаёт рецепт МК-I за 15 кредитов. Если терентиум уже есть, на покупку рецепта и сбор новых материалов уйдёт **45–60 кредитов**. Вместе с изготовлением это займёт от **6 мин до 7 мин 30 с**. Третья миссия понадобится, только если первая вылазка за основным материалом принесёт две единицы. Весь путь с пустого склада, включая обучение трём профессиям и первый синий нагрудник 10-го уровня, стоит **73–88 кредитов** и занимает от 10 мин до 11 мин 30 с по таймерам работ.

При производственном навыке 2 схему МК-II можно найти в любой ресурсной миссии второго грейда. У [трофейного нагрудника 35-го уровня](#трофейные-нагрудники-35-го-уровня) при той же выносливости на 1 больше мастерства и мощи, а брони — на 2.

## Ушные устройства и импланты второго грейда

Кибертехник изготавливает тактический ретранслятор для слота «Ухо», биохимик — синаптический имплант для любого из двух слотов имплантов. Каждый рецепт предлагает восемь классовых моделей. Для изготовления нужен навык профессии 2. Надеть вещь может персонаж указанного класса с **20-го уровня**. [Модели и рецепты](../seeds/66_crafting_grade_two_accessories.sql)

| Профессия | Основной материал | Дополнительный материал | Из запасов первого грейда |
| --- | --- | --- | --- |
| Кибертехника | Бронзиум, разбор техники | Чип усиления, взлом систем | Силовая трубка |
| Биохимия | Генетическая аномалия, биоанализ | Молекулярный программатор, дипломатия | Образец крови инопланетного вида |

Бронзиум уже приносит «Разбор обшивки грузового челнока». Чипы усиления можно найти в миссии «Заброшенный узел связи», генетические аномалии — в «Следах жизни в ледяной пещере», молекулярные программаторы — в «Обмене с орбитальной клиникой». Названия материалов, их грейд и профессии сверены по [каталогу SWTOR](https://swtorista.com/materials/). Каждая вылазка требует навык 2 в соответствующей ресурсной профессии, стоит 15 кредитов, длится 90 секунд и приносит 2–4 единицы материала.

| Изделие | Мастерство | Выносливость | Мощь | Изготовление |
| --- | ---: | ---: | ---: | ---: |
| Ретранслятор МК-I | 3 | 0 | 4 | 3 мин |
| Ретранслятор МК-II | 4 | 0 | 4 | 3 мин 30 с |
| Имплант МК-I | 4 | 3 | 0 | 3 мин |
| Имплант МК-II | 4 | 4 | 0 | 3 мин 30 с |

Базовый рецепт МК-I стоит 15 кредитов у тренера. На одно изделие нужны 3 единицы основного и 2 дополнительного материала. Улучшенную схему МК-II можно найти в любой миссии второго грейда при производственном навыке 2. Расход материалов для неё — 6 и 4 единицы соответственно. На каждый экземпляр любого качества нужна ещё одна единица материала первого грейда.

**Одна работа даёт один предмет.** Два одинаковых импланта можно надеть одновременно, если изготовить два экземпляра. Пара синих имплантов даёт 8 мастерства и 6 выносливости, пара фиолетовых — 8 и 8. Смешанная пара даёт 8 и 7.

Если начинать с пустого склада без профессий, первый синий предмет второго грейда обойдётся в **73–88 кредитов** и займёт от 10 мин до 11 мин 30 с с учётом обучения и первого изделия 10-го уровня. Для двух синих имплантов с нуля нужно **88–123 кредита** и от 14 мин 30 с до 18 мин 30 с. Если первая дипломатическая миссия принесла всего два образца крови, за третьим понадобится вернуться в миссию первого грейда.

## Оружие 5-го уровня

Походное оружие стоит 25 кредитов и даёт 4 урона оружия и 8 единиц Force/Tech Power.
Трофейное даёт 6 и 12 соответственно. Стартовый образец даёт 2 и 4. Урон оружия
учитывается в базовой атаке, Force/Tech Power — в классовом приёме. Все три образца
занимают основную руку. При замене прежнее оружие остаётся в инвентаре.

| Класс | У торговца | В добыче |
| --- | --- | --- |
| Сит-воин | [Походный световой меч воина](https://swtor.jedipedia.net/en/itm/warriors-lightsaber) | [Трофейный световой меч воина](https://swtor.jedipedia.net/en/itm/warriors-lightsaber) |
| Сит-инквизитор | [Походный световой меч аколита](https://swtor.jedipedia.net/en/itm/acolytes-lightsaber) | [Трофейный световой меч аколита](https://swtor.jedipedia.net/en/itm/acolytes-lightsaber) |
| Имперский агент | [Спортивная снайперская винтовка](https://swtor.jedipedia.net/en/itm/sport-snipe-2) | [Реквизированная снайперская винтовка наводчика MK-2](https://swtor.jedipedia.net/en/itm/requisitioned-targeters-sniper-rifle-mk-2) |
| Охотник за головами | [Прицельный бластер](https://swtor.jedipedia.net/en/itm/target-blaster-2) | [Бластерный пистолет L-14](https://swtor.jedipedia.net/en/itm/l-14-blaster-pistol) |
| Рыцарь-джедай | [Походный световой меч посвящённого](https://swtor.jedipedia.net/en/itm/initiates-lightsaber) | [Трофейный световой меч посвящённого](https://swtor.jedipedia.net/en/itm/initiates-lightsaber) |
| Джедай-консул | [Походный световой меч консула](https://swtor.jedipedia.net/en/itm/consulars-lightsaber) | [Трофейный световой меч консула](https://swtor.jedipedia.net/en/itm/consulars-lightsaber) |
| Контрабандист | [Бластерный пистолет M-41](https://swtor.jedipedia.net/en/itm/m-41-blaster-pistol-2) | [Заказной лёгкий боевой бластер](https://swtor.jedipedia.net/en/itm/custom-light-combat-blaster) |
| Солдат | [Лёгкая бластерная винтовка](https://swtor.jedipedia.net/en/itm/light-blaster-rifle-2) | [Прочная бластерная винтовка](https://swtor.jedipedia.net/en/itm/durable-blaster-rifle) |

Ссылки ведут на исходные модели и иконки SWTOR. Для четырёх классов Силы у каждого
свой световой меч в зелёной и синей рамках качества. У остальных классов различаются
и сами модели походного и трофейного оружия. Требование 5-го уровня, характеристики,
цены и шансы добычи подобраны для нашей игры.

## Первый нагрудник, уровень 7

Торговец продаёт одну модель для каждого класса. Все восемь дают 4 мастерства,
8 выносливости, 1 мощи и 24 рейтинга брони. У персонажа с базовыми 100 ХП и пустыми
остальными слотами брони запас здоровья увеличивается до 212 ХП. Нагрудник можно
купить заранее. При замене на 10-м уровне прежняя вещь остаётся в инвентаре.

| Класс | Иконка | Название в игре | Источник оформления |
| --- | --- | --- | --- |
| Сит-воин | ![Нагрудник воина](../frontend/public/images/items/sith_warrior_field_chest.png) | Жилет ситха-налётчика | [Sith Assailant’s Vest](https://swtor.jedipedia.net/en/itm/sith-assailants-vest) |
| Сит-инквизитор | ![Нагрудник инквизитора](../frontend/public/images/items/sith_inquisitor_field_chest.png) | Одеяние тёмного адепта | [Adept’s Robe, вариант инквизитора](https://swtor.jedipedia.net/en/itm/adepts-robe) |
| Имперский агент | ![Нагрудник агента](../frontend/public/images/items/imperial_agent_field_chest.png) | Куртка клана Фаатры | [Fa’athra Clan Jacket](https://swtor.jedipedia.net/en/itm/faathra-clan-jacket) |
| Охотник за головами | ![Нагрудник охотника](../frontend/public/images/items/bounty_hunter_field_chest.png) | Нагрудник охотника с Нал-Хатты | [Huttese Hunter’s Chestplate](https://swtor.jedipedia.net/en/itm/huttese-hunters-chestplate) |
| Джедай-рыцарь | ![Нагрудник рыцаря](../frontend/public/images/items/jedi_knight_field_chest.png) | Жилет храмового стража | [Temple Watchman’s Vest](https://swtor.jedipedia.net/en/itm/temple-watchmans-vest) |
| Джедай-консул | ![Нагрудник консула](../frontend/public/images/items/jedi_consular_field_chest.png) | Роба адепта Силы | [Adept’s Robe, вариант консула](https://swtor.jedipedia.net/en/itm/adepts-robe) |
| Контрабандист | ![Нагрудник контрабандиста](../frontend/public/images/items/smuggler_field_chest.png) | Куртка караванщика | [Caravaner Jacket](https://swtor.jedipedia.net/en/itm/caravaner-jacket) |
| Солдат | ![Нагрудник солдата](../frontend/public/images/items/trooper_field_chest.png) | Броня гарнизонного стража | [Fort Guard’s Body Armor](https://swtor.jedipedia.net/en/itm/fort-guards-body-armor) |

Для каждой модели выбрана классовая иконка ранней вещи SWTOR с зелёной рамкой
качества `premium`. Требование 7-го уровня и числовые характеристики заданы в нашей игре.

## Классовая броня 10-го уровня

| Класс | Комплект | Нагрудник | Перчатки | Сапоги |
| --- | --- | --- | --- | --- |
| Сит-воин | Послушник | ![Броня послушника](../frontend/public/images/items/sith_warrior_starter_chest.png) | ![Перчатки послушника](../frontend/public/images/items/sith_warrior_starter_hands.png) | ![Сапоги послушника](../frontend/public/images/items/sith_warrior_starter_feet.png) |
| Сит-инквизитор | Аколит | ![Одеяние аколита](../frontend/public/images/items/sith_inquisitor_starter_chest.png) | ![Перчатки аколита](../frontend/public/images/items/sith_inquisitor_starter_hands.png) | ![Сапоги аколита](../frontend/public/images/items/sith_inquisitor_starter_feet.png) |
| Имперский агент | Оперативник | ![Куртка оперативника](../frontend/public/images/items/imperial_agent_starter_chest.png) | ![Перчатки оперативника](../frontend/public/images/items/imperial_agent_starter_hands.png) | ![Сапоги оперативника](../frontend/public/images/items/imperial_agent_starter_feet.png) |
| Охотник за головами | Наёмник | ![Броня наёмника](../frontend/public/images/items/bounty_hunter_starter_chest.png) | ![Перчатки наёмника](../frontend/public/images/items/bounty_hunter_starter_hands.png) | ![Сапоги наёмника](../frontend/public/images/items/bounty_hunter_starter_feet.png) |
| Рыцарь-джедай | Падаван | ![Кираса падавана](../frontend/public/images/items/jedi_knight_starter_chest.png) | ![Перчатки падавана](../frontend/public/images/items/jedi_knight_starter_hands.png) | ![Сапоги падавана](../frontend/public/images/items/jedi_knight_starter_feet.png) |
| Джедай-консул | Ученик-консул | ![Одеяние ученика-консула](../frontend/public/images/items/jedi_consular_starter_chest.png) | ![Перчатки ученика-консула](../frontend/public/images/items/jedi_consular_starter_hands.png) | ![Сапоги ученика-консула](../frontend/public/images/items/jedi_consular_starter_feet.png) |
| Контрабандист | Вольный стрелок | ![Куртка вольного стрелка](../frontend/public/images/items/smuggler_starter_chest.png) | ![Перчатки вольного стрелка](../frontend/public/images/items/smuggler_starter_hands.png) | ![Сапоги вольного стрелка](../frontend/public/images/items/smuggler_starter_feet.png) |
| Солдат | Республиканский новобранец | ![Броня новобранца](../frontend/public/images/items/trooper_starter_chest.png) | ![Перчатки новобранца](../frontend/public/images/items/trooper_starter_hands.png) | ![Сапоги новобранца](../frontend/public/images/items/trooper_starter_feet.png) |

## Предварительный баланс

| Слот | Mastery | Endurance | Power | Armor Rating |
| --- | ---: | ---: | ---: | ---: |
| Нагрудник | 10 | 12 | 3 | 40 |
| Перчатки | 6 | 7 | 2 | 20 |
| Сапоги | 6 | 7 | 2 | 20 |

Остальные рейтинги равны нулю. Это экспериментальные значения **нашей игры**,
а не точная копия чисел SWTOR. Armor Rating здесь — вклад в броню, отдельный
от Defense, уровня персонажа и рейтинга предмета в источнике. Тяжести брони нет.

## Оружие 15-го уровня

За 75 кредитов игрок может выбрать силу удара или скорость перезарядки. Третий вариант добывается с обычных дроидов 16-го уровня в Квартале мастерских Корусанта и на Тропах каменоломен Дромунд-Кааса с шансом 10%. Все три модели занимают основную руку.

| Модель | Урон оружия | Сила / техномощь | Рейтинг скорости | Общий откат | Откат классового приёма |
| --- | ---: | ---: | ---: | ---: | ---: |
| Полевая | 8 | 16 | 0 | 1,500 с | 6,000 с |
| Облегчённая | 7 | 14 | 480 | 1,458 с | 5,831 с |
| Трофейная | 12 | 24 | 0 | 1,500 с | 6,000 с |

В таблице показаны откаты персонажа без других источников скорости. Облегчённое оружие даёт ему 2,90% скорости. Стоимость применения умений в энергии та же.

| Класс | Полевое у торговца | Облегчённое у торговца | Трофей с дроида |
| --- | --- | --- | --- |
| Сит-воин | [Световой меч приверженца тьмы](https://swtor.jedipedia.net/en/itm/diabolists-devotee-lightsaber) | [Облегчённый световой меч соперника](https://swtor.jedipedia.net/en/itm/primal-rival-lightsaber) | [Световой меч ученика тьмы](https://swtor.jedipedia.net/en/itm/diabolists-disciple-lightsaber) |
| Сит-инквизитор | [Двуклинковый меч первобытной силы](https://swtor.jedipedia.net/en/itm/primal-devotee-double-bladed-lightsaber) | [Облегчённый двуклинковый меч приверженца](https://swtor.jedipedia.net/en/itm/primal-follower-double-bladed-lightsaber) | [Двуклинковый меч последователя Силы](https://swtor.jedipedia.net/en/itm/primal-disciple-double-bladed-lightsaber) |
| Имперский агент | [Снайперский бластер ополчения](https://swtor.jedipedia.net/en/itm/militia-sniping-blaster-2) | [Лёгкая снайперская винтовка](https://swtor.jedipedia.net/en/itm/light-sniper-rifle-2) | [Снайперский бластер меткого ополченца](https://swtor.jedipedia.net/en/itm/militia-sniping-blaster) |
| Охотник за головами | [Промышленный бластер](https://swtor.jedipedia.net/en/itm/industrial-blaster) | [Облегчённый бронзиевый бластер](https://swtor.jedipedia.net/en/itm/bronzium-blaster) | [Заказной промышленный бластер](https://swtor.jedipedia.net/en/itm/custom-industrial-blaster) |
| Рыцарь-джедай | [Световой меч странствующего падавана](https://swtor.jedipedia.net/en/itm/acolytes-lightsaber-2) | [Облегчённый световой меч ученика суверена](https://swtor.jedipedia.net/en/itm/sovrans-disciple-lightsaber) | [Световой меч приверженца Силы](https://swtor.jedipedia.net/en/itm/primal-devotee-lightsaber) |
| Джедай-консул | [Двуклинковый меч суверена](https://swtor.jedipedia.net/en/itm/sovrans-devotee-double-bladed-lightsaber) | [Облегчённый двуклинковый меч соперника](https://swtor.jedipedia.net/en/itm/sovrans-rival-double-bladed-lightsaber) | [Двуклинковый меч ученика суверена](https://swtor.jedipedia.net/en/itm/sovrans-disciple-double-bladed-lightsaber) |
| Контрабандист | [Стандартный галактический бластер](https://swtor.jedipedia.net/en/itm/standard-galactic-blaster) | [Облегчённый звуковой бластер](https://swtor.jedipedia.net/en/itm/heavy-sonic-blaster) | [Заказной галактический бластер](https://swtor.jedipedia.net/en/itm/custom-standard-galactic-blaster) |
| Солдат | [Заводская бластерная винтовка](https://swtor.jedipedia.net/en/itm/factory-blaster-rifle-2) | [Облегчённая ионная винтовка X](https://swtor.jedipedia.net/en/itm/ion-x-blaster-rifle) | [Усиленная заводская бластерная винтовка](https://swtor.jedipedia.net/en/itm/factory-blaster-rifle) |

У этих 24 вариантов разные иконки раннего оружия SWTOR. Названия адаптированы, характеристики и требование 15-го уровня заданы для нашей игры. Для трофейных мечей использована синяя рамка игрового качества.

## Трофейные наручи 15-го уровня

Бандит-вышибала в Квартале мастерских на Корусканте и Имперский дезертир на Тропах каменоломен Дромунд-Кааса с вероятностью **35% за победу** дают наручи класса победителя. Наручи занимают слот запястий и дают **6 выносливости и 12 брони**. После надевания максимум здоровья увеличивается на 84 ХП. Торговец принимает запасную пару за 12 кредитов.

| Класс | Наручи в нашей игре | Прототип внешнего вида в Jedipedia |
| --- | --- | --- |
| Сит-воин | Наручи послушника | [Initiate’s Offense Armguards](https://swtor.jedipedia.net/en/itm/initiates-offense-armguards) |
| Сит-инквизитор | Повязки аколита | [Acolyte’s Offense Bracers](https://swtor.jedipedia.net/en/itm/acolytes-offense-bracers-2) |
| Имперский агент | Манжеты оперативника | [Scout’s Offense Bracers](https://swtor.jedipedia.net/en/itm/scouts-offense-bracers) |
| Охотник за головами | Наручи наёмника | [Trainee’s Offense Bracers](https://swtor.jedipedia.net/en/itm/trainees-offense-bracers) |
| Рыцарь-джедай | Наручи падавана | [Initiate’s Offense Armguards](https://swtor.jedipedia.net/en/itm/initiates-offense-armguards) |
| Джедай-консул | Повязки ученика Силы | [Acolyte’s Offense Bracers](https://swtor.jedipedia.net/en/itm/acolytes-offense-bracers-2) |
| Контрабандист | Манжеты авантюриста | [Scout’s Offense Bracers](https://swtor.jedipedia.net/en/itm/scouts-offense-bracers) |
| Солдат | Наручи новобранца | [Trainee’s Offense Bracers](https://swtor.jedipedia.net/en/itm/trainees-offense-bracers) |

В каждой из четырёх карточек ранней брони SWTOR есть несколько вариантов внешнего вида. Для каждого из восьми классов взята своя иконка. В нашей игре требование уровня и характеристики заданы в каталоге.

## Трофейное оружие 20-го уровня

На Нижних рынках Корусканта оружие выпадает с Охранника контрабандистов, в Грозовых топях Дромунд-Кааса — с Болотного охотника. Оба противника обычные, 21-го уровня. За каждую победу положены 270 опыта и 63 кредита. Шанс дополнительно получить оружие своего класса составляет 10%.

Каждая модель занимает основную руку и даёт **18 урона оружия и 36 силы/техномощи**. Получить её можно до 20-го уровня, надеть — с 20-го. Торговец принимает лишний экземпляр за 35 кредитов. Для внешнего вида использованы предметы SWTOR с требованием от 19-го до 25-го уровня и иконки в синей рамке качества `prototype`.

| Класс | Иконка | Игровое название и источник оформления |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_weapon_20.png) | [Световой меч адепта тьмы](https://swtor.jedipedia.net/en/itm/diabolists-adherent-lightsaber) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_weapon_20.png) | [Двуклинковый меч знатока первобытной Силы](https://swtor.jedipedia.net/en/itm/primal-specialist-double-bladed-lightsaber) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_weapon_20.png) | [Восстановленная снайперская винтовка](https://swtor.jedipedia.net/en/itm/reconstructed-sniper-rifle-2) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_weapon_20.png) | [Бластерный пистолет оперативной группы](https://swtor.jedipedia.net/en/itm/task-force-blaster-pistol) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_weapon_20.png) | [Световой меч адепта суверена](https://swtor.jedipedia.net/en/itm/sovrans-adherent-lightsaber) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_weapon_20.png) | [Двуклинковый меч знатока суверена](https://swtor.jedipedia.net/en/itm/sovrans-specialist-double-bladed-lightsaber) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_weapon_20.png) | [Заказной короткоствольный боевой бластер](https://swtor.jedipedia.net/en/itm/custom-snub-nose-combat-blaster) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_weapon_20.png) | [Элитная бластерная винтовка «Проекция-X»](https://swtor.jedipedia.net/en/itm/elite-projection-x-blaster-rifle) |

## Трофейные пояса 20-го уровня

Наёмный стрелок на Нижних рынках Корусканта и Джунглевый хищник в Грозовых топях Дромунд-Кааса дают пояс класса победителя с вероятностью **35% за победу**. Оба NPC сильные, 23-го уровня, с 510 ХП. Каждый даёт 230 опыта и 138 кредитов.

Пояс можно добыть заранее и надеть с 20-го уровня в слот «Пояс». Он даёт **5 выносливости и 8 брони**. С предметом максимум здоровья растёт на 70 ХП. Торговец выкупает снятый пояс за 20 кредитов. Оформление взято у классовых поясов SWTOR с исходным требованием 16-го или 24-го уровня.

| Класс | Иконка | Пояс и источник оформления |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_belt_20.png) | [Пояс оплота](https://swtor.jedipedia.net/en/itm/aftermarket-bulwarks-belt-mk-2) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_belt_20.png) | [Пояс владыки Силы](https://swtor.jedipedia.net/en/itm/aftermarket-force-lords-belt-mk-2) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_belt_20.png) | [Тактический пояс наводчика](https://swtor.jedipedia.net/en/itm/aftermarket-targeters-belt-mk-2) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_belt_20.png) | [Пояс бластерного стрелка](https://swtor.jedipedia.net/en/itm/aftermarket-boltblasters-belt-mk-2) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_belt_20.png) | [Пояс сокрушителя](https://swtor.jedipedia.net/en/itm/aftermarket-pummelers-belt-mk-2) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_belt_20.png) | [Пояс дуэлянта](https://swtor.jedipedia.net/en/itm/aftermarket-duelists-belt-mk-2) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_belt_20.png) | [Пояс меткого стрелка](https://swtor.jedipedia.net/en/itm/decorated-targeters-belt-mk-2) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_belt_20.png) | [Пояс штурмовика](https://swtor.jedipedia.net/en/itm/decorated-boltblasters-belt-mk-2) |

## Трофейные поножи 25-го уровня

Сбойный грузовой дроид на Заброшенных фабриках Корусканта и Расхититель гробниц в Забытых руинах Дромунд-Кааса — обычные NPC 26-го уровня. За победу игрок получает **430 опыта и 78 кредитов**, а с вероятностью **10%** ещё и поножи своего класса.

Поножи можно добыть заранее и надеть с 25-го уровня. Все восемь вариантов дают **+5 выносливости и +10 брони**. Запас здоровья увеличивается на 70 ХП. За снятую или запасную пару торговец платит **25 кредитов**. Иконки взяты у классовых вещей SWTOR с исходным требованием от 24-го до 29-го уровня.

| Класс | Иконка | Предмет и источник оформления |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_legs_25.png) | [Дюраниевые поножи](https://swtor.jedipedia.net/en/itm/duranium-greaves-3) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_legs_25.png) | [Подол мантии владыки Силы](https://swtor.jedipedia.net/en/itm/decorated-force-lords-lower-robe-mk-2) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_legs_25.png) | [Поножи из волоконной сетки](https://swtor.jedipedia.net/en/itm/fiber-mesh-leggings) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_legs_25.png) | [Взрывозащитные поножи](https://swtor.jedipedia.net/en/itm/blastguard-greaves-4) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_legs_25.png) | [Поножи сокрушителя](https://swtor.jedipedia.net/en/itm/decorated-pummelers-greaves-mk-2) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_legs_25.png) | [Подол мантии дуэлянта](https://swtor.jedipedia.net/en/itm/decorated-duelists-lower-robe-mk-2-2) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_legs_25.png) | [Брюки меткого стрелка](https://swtor.jedipedia.net/en/itm/decorated-targeters-leggings-mk-2) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_legs_25.png) | [Штурмовые набедренники](https://swtor.jedipedia.net/en/itm/decorated-boltblasters-legplates-mk-2) |

## Трофейные шлемы 25-го уровня

На Заброшенных фабриках Корусканта шлем выпадает с Перепрограммированного дроида-стража, в Забытых руинах Дромунд-Кааса — с Древнего дроида-хранителя. Оба дроида сильные, 28-го уровня, с 515 ХП. Победа приносит **280 опыта и 168 кредитов**. Шанс дополнительно получить шлем своего класса — **35% за победу**.

Шлем можно надеть с **25-го уровня**. Каждый вариант даёт **+4 мастерства, +3 выносливости и +6 брони**. Три единицы выносливости увеличивают максимум здоровья на 42 ХП. Торговец даёт за шлем **30 кредитов**. Для каждого класса взята своя иконка головного убора SWTOR с исходным требованием от 24-го до 29-го уровня.

| Класс | Иконка | Предмет и источник внешнего вида |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_helmet_25.png) | [Шлем боевого наставника](https://swtor.jedipedia.net/en/itm/battle-instructor-headgear) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_helmet_25.png) | [Шлем боевого разума](https://swtor.jedipedia.net/en/itm/cerebral-battle-headgear) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_helmet_25.png) | [Противоосколочный шлем](https://swtor.jedipedia.net/en/itm/flak-helmet-4) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_helmet_25.png) | [Взрывозащитный шлем](https://swtor.jedipedia.net/en/itm/blastguard-helmet-4) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_helmet_25.png) | [Шлем сокрушителя MK-2](https://swtor.jedipedia.net/en/itm/decorated-pummelers-headgear-mk-2) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_helmet_25.png) | [Головной убор дуэлянта MK-2](https://swtor.jedipedia.net/en/itm/decorated-duelists-headgear-mk-2) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_helmet_25.png) | [Головной убор наводчика MK-2](https://swtor.jedipedia.net/en/itm/decorated-targeters-headgear-mk-2) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_helmet_25.png) | [Шлем бластерного стрелка MK-2](https://swtor.jedipedia.net/en/itm/decorated-boltblasters-helmet-mk-2) |

## Трофейное оружие 30-го уровня

Подземный хищник в Транспортных тоннелях Корусканта и Пещерный зверь в Теневых ущельях Дромунд-Кааса дают **770 опыта и 93 кредита** за победу. Вероятность дополнительно получить оружие своего класса — **10% за победу**. Оба противника обычные, 31-го уровня, с 420 ХП.

Оружие можно добыть заранее и надеть в основную руку с 30-го уровня. Каждая модель даёт **21 единицу урона оружия и 42 единицы силы/техномощи**. После замены прежнее оружие остаётся в личном инвентаре. Торговец покупает лишний экземпляр нового оружия за **50 кредитов**. Иконки подобраны по предметам SWTOR 29–33-го уровней. В игре это прототипы с фиксированными характеристиками.

| Класс | Иконка | Предмет и источник внешнего вида |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_weapon_30.png) | [Первозданный медитативный световой меч](https://swtor.jedipedia.net/en/itm/primal-meditation-lightsaber) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_weapon_30.png) | [Первозданный двуклинковый меч потока](https://swtor.jedipedia.net/en/itm/primal-flux-double-bladed-lightsaber) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_weapon_30.png) | [Рифлёная снайперская винтовка](https://swtor.jedipedia.net/en/itm/fluted-sniper-rifle) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_weapon_30.png) | [Штурмовой бластер](https://swtor.jedipedia.net/en/itm/assault-blaster) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_weapon_30.png) | [Световой меч эксперта суверена](https://swtor.jedipedia.net/en/itm/sovrans-expert-lightsaber) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_weapon_30.png) | [Двуклинковый меч потока хранителя](https://swtor.jedipedia.net/en/itm/custodians-flux-double-bladed-lightsaber) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_weapon_30.png) | [Бластерный пистолет M-44 особой сборки](https://swtor.jedipedia.net/en/itm/custom-m-44-blaster-pistol) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_weapon_30.png) | [Винтовка тактического превосходства с Кадемиму](https://swtor.jedipedia.net/en/itm/cademimu-rifle-of-tactical-mastery) |

## Трофейные перчатки 30-го уровня

Наёмный стрелок в Транспортных тоннелях Корусканта и Имперский дезертир в Теневых ущельях Дромунд-Кааса дают **330 опыта и 198 кредитов** за победу. Оба противника сильные, 33-го уровня, с 545 ХП. С вероятностью **35% за победу** в личный инвентарь также попадает пара перчаток класса персонажа.

Перчатки можно добыть заранее и надеть с 30-го уровня. У всех восьми вариантов фиксированные характеристики — **8 мастерства, 9 выносливости, 3 мощи и 24 брони**. Замена трофейных перчаток 10-го уровня даёт ещё 2 мастерства, 2 выносливости, 1 мощи и 4 брони. Торговец выкупает ненадетую пару за **40 кредитов**. Для каждого класса подобрана иконка перчаток из SWTOR с исходным требованием от 27-го до 33-го уровня.

| Класс | Иконка | Предмет и источник внешнего вида |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_gloves_30.png) | [Перчатки стремительного правосудия](https://swtor.jedipedia.net/en/itm/agile-judgment-gloves) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_gloves_30.png) | [Обмотки окутывающей Силы](https://swtor.jedipedia.net/en/itm/enshrouding-force-handwraps) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_gloves_30.png) | [Перчатки с накладками](https://swtor.jedipedia.net/en/itm/banded-handgear-4) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_gloves_30.png) | [Взрывозащитные рукавицы](https://swtor.jedipedia.net/en/itm/blastguard-gauntlets) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_gloves_30.png) | [Рукавицы неистового натиска](https://swtor.jedipedia.net/en/itm/rampage-assault-handgear) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_gloves_30.png) | [Обмотки ясной защиты](https://swtor.jedipedia.net/en/itm/lucid-defense-handwraps) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_gloves_30.png) | [Перчатки рейнджера сектора](https://swtor.jedipedia.net/en/itm/sector-rangers-handgear-2) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_gloves_30.png) | [Боевые рукавицы](https://swtor.jedipedia.net/en/itm/battle-gauntlets-2) |

## Трофейные сапоги 35-го уровня

Перепрограммированный дроид-страж в Энергетических подуровнях Корусканта и Расхититель гробниц в Древних катакомбах Дромунд-Кааса дают **1 200 опыта и 108 кредитов** за победу. Оба противника обычные, 36-го уровня, с 480 ХП. Шанс дополнительно получить пару сапог своего класса — **10% за победу**.

Сапоги можно добыть заранее и надеть с 35-го уровня. Каждая пара даёт **8 мастерства, 10 выносливости, 3 мощи и 26 брони**. При замене трофейных сапог 10-го уровня прибавка составляет 2 мастерства, 3 выносливости, 1 мощи и 6 брони. Эти 3 выносливости увеличивают максимум здоровья на 42 ХП. Ненадетую пару торговец выкупает за **45 кредитов**. Иконки взяты у классовых вариантов обуви SWTOR 31–37-го уровней.

| Класс | Иконка | Предмет и источник внешнего вида |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_boots_35.png) | [Военные сапоги](https://swtor.jedipedia.net/en/itm/military-footgear-3) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_boots_35.png) | [Парчовые сапоги](https://swtor.jedipedia.net/en/itm/brocart-footwear) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_boots_35.png) | [Сапоги с лакированной сеткой](https://swtor.jedipedia.net/en/itm/lacquer-mesh-longboots-2) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_boots_35.png) | [Пласталевые сапоги](https://swtor.jedipedia.net/en/itm/plasteel-treads) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_boots_35.png) | [Штурмовые сапоги](https://swtor.jedipedia.net/en/itm/assault-boots-4) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_boots_35.png) | [Сенаторские туфли](https://swtor.jedipedia.net/en/itm/senators-shoes) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_boots_35.png) | [Сапоги с накладками](https://swtor.jedipedia.net/en/itm/banded-longboots-2) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_boots_35.png) | [Боевые сапоги](https://swtor.jedipedia.net/en/itm/battle-treads) |

## Трофейные нагрудники 35-го уровня

Бандит-вышибала в Энергетических подуровнях Корусканта и Древний дроид-хранитель в Древних катакомбах Дромунд-Кааса — сильные противники 38-го уровня с 550 ХП. Победа приносит **380 опыта и 228 кредитов**. Шанс дополнительно получить нагрудник своего класса — **35% за победу**.

Нагрудник можно добыть заранее и надеть с 35-го уровня. У всех восьми моделей **13 мастерства, 15 выносливости, 4 мощи и 46 брони**. При замене трофейного нагрудника 10-го уровня персонаж получает ещё 3 мастерства, 3 выносливости, 1 мощи и 6 брони. Максимум здоровья увеличивается на 42 ХП. Торговец выкупает ненадетую вещь за **50 кредитов**.

Иконки взяты из экипировки SWTOR 31–37-го уровней. Для каждой модели выбран вариант внешнего вида соответствующего класса и фракции.

| Класс | Иконка | Предмет и источник внешнего вида |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_chest_35.png) | [Военный мундир](https://swtor.jedipedia.net/en/itm/military-suit-2) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_chest_35.png) | [Парчовое одеяние](https://swtor.jedipedia.net/en/itm/brocart-coat-2) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_chest_35.png) | [Кираса с лакированной сеткой](https://swtor.jedipedia.net/en/itm/lacquer-mesh-cuirass-3) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_chest_35.png) | [Пласталевая кираса](https://swtor.jedipedia.net/en/itm/plasteel-cuirass-2) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_chest_35.png) | [Штурмовая броня](https://swtor.jedipedia.net/en/itm/assault-armor-4) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_chest_35.png) | [Сенаторское одеяние](https://swtor.jedipedia.net/en/itm/senators-coat-2) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_chest_35.png) | [Кираса с накладками](https://swtor.jedipedia.net/en/itm/banded-cuirass-2) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_chest_35.png) | [Боевая броня](https://swtor.jedipedia.net/en/itm/battle-armor-4) |

## Трофейные наручи 40-го уровня

Подземный хищник в Закрытых секторах Корусканта и Адепт тайного культа на Ритуальных площадках Дромунд-Кааса — обычные противники 41-го уровня с 540 ХП. За победу каждый даёт **2 200 опыта и 123 кредита**. С вероятностью **10% за победу** персонаж также получает наручи своего класса.

Наручи можно добыть заранее и надеть с 40-го уровня. У каждой пары **10 выносливости и 20 брони**. При замене трофейных наручей 15-го уровня персонаж получает ещё 56 ХП и 8 брони. Торговец выкупает ненадетую пару за **55 кредитов**. Для восьми классов подобраны иконки наручей SWTOR 35–45-го уровней.

| Класс | Иконка | Предмет и источник внешнего вида |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_wrists_40.png) | [Наручи латника](https://swtor.jedipedia.net/en/itm/bracemans-armguards-4) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_wrists_40.png) | [Манжеты кормчего](https://swtor.jedipedia.net/en/itm/helsmans-cuffs) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_wrists_40.png) | [Наручи с лакированной сеткой](https://swtor.jedipedia.net/en/itm/lacquer-mesh-wristguards-4) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_wrists_40.png) | [Наручи коммандос](https://swtor.jedipedia.net/en/itm/commando-bracers-3) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_wrists_40.png) | [Штурмовые наручи](https://swtor.jedipedia.net/en/itm/assault-bracers-2) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_wrists_40.png) | [Сенаторские манжеты](https://swtor.jedipedia.net/en/itm/senators-cuffs) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_wrists_40.png) | [Боевые наручи](https://swtor.jedipedia.net/en/itm/combat-bracers-3) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_wrists_40.png) | [Пласталевые наручи](https://swtor.jedipedia.net/en/itm/plasteel-vambraces-4) |

## Трофейные пояса 40-го уровня

Перепрограммированный дроид-страж в Закрытых секторах Корусканта и Древний дроид-хранитель на Ритуальных площадках Дромунд-Кааса — сильные противники 43-го уровня с 551 ХП. Победитель получает **430 опыта и 258 кредитов**. Шанс дополнительно получить пояс своего класса — **35% за победу**.

Надеть пояс можно с 40-го уровня. Он даёт **10 выносливости и 20 брони**. При замене трофейного пояса 20-го уровня это прибавляет 70 ХП и 12 брони. Торговец выкупает ненадетый пояс за **60 кредитов**. Для внешнего вида подобраны восемь поясов SWTOR 35–45-го уровней.

| Класс | Иконка | Предмет и источник внешнего вида |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_belt_40.png) | [Пояс латника](https://swtor.jedipedia.net/en/itm/bracemans-belt) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_belt_40.png) | [Кушак Норриса](https://swtor.jedipedia.net/en/itm/norris-sash) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_belt_40.png) | [Пояс с лакированной сеткой](https://swtor.jedipedia.net/en/itm/lacquer-mesh-belt-4) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_belt_40.png) | [Пояс коммандос](https://swtor.jedipedia.net/en/itm/commando-girdle-2) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_belt_40.png) | [Штурмовой пояс](https://swtor.jedipedia.net/en/itm/assault-belt) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_belt_40.png) | [Кушак из зейдской ткани](https://swtor.jedipedia.net/en/itm/zeyd-cloth-sash) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_belt_40.png) | [Боевой пояс](https://swtor.jedipedia.net/en/itm/combat-belt-3) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_belt_40.png) | [Пласталевый пояс](https://swtor.jedipedia.net/en/itm/plasteel-girdle-3) |

## Трофейные поножи 45-го уровня

Подземный хищник в Глубинах нижнего города Корусканта и Древний дроид-хранитель в Запечатанном святилище Дромунд-Кааса — обычные противники 46-го уровня с 600 ХП. За победу полагаются **4 500 опыта и 138 кредитов**. С шансом **15% за победу** персонаж также получает поножи своего класса.

Каждая пара даёт **12 выносливости и 24 брони**. При замене трофейных поножей 25-го уровня максимальное здоровье увеличивается на 98 ХП, броня — на 14. Поножи можно надеть с 45-го уровня. За ненадетую пару торговец платит **65 кредитов**. Внешний вид взят у моделей SWTOR 43–47-го уровней.

| Класс | Иконка | Название и источник |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_legs_45.png) | [Тяжёлые экзоскелетные поножи](https://swtor.jedipedia.net/en/itm/heavy-exoskeletal-greaves) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_legs_45.png) | [Нижняя роба из зейдской ткани](https://swtor.jedipedia.net/en/itm/zeyd-cloth-lower-robe) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_legs_45.png) | [Штурмовые поножи из циридия](https://swtor.jedipedia.net/en/itm/ciridium-onslaught-leggings) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_legs_45.png) | [Взрывозащитные поножи MKII](https://swtor.jedipedia.net/en/itm/blastguard-greaves-mkii-2) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_legs_45.png) | [Кристаллические поножи сокрушителя MK-2](https://swtor.jedipedia.net/en/itm/crystalline-pummelers-greaves-mk-2) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_legs_45.png) | [Кристаллическая нижняя роба владыки Силы MK-2](https://swtor.jedipedia.net/en/itm/crystalline-force-lords-lower-robe-mk-2) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_legs_45.png) | [Кристаллические поножи наводчика MK-2](https://swtor.jedipedia.net/en/itm/crystalline-targeters-leggings-mk-2) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_legs_45.png) | [Кристаллические набедренники бластерного стрелка MK-2](https://swtor.jedipedia.net/en/itm/crystalline-boltblasters-legplates-mk-2) |

## Трофейные шлемы 45-го уровня

Главарь банды в Глубинах нижнего города Корусканта и Адепт тайного культа в Запечатанном святилище Дромунд-Кааса — сильные противники 48-го уровня с 553 ХП. Награда за победу составляет 288 кредитов и до 480 опыта с учётом предела 50-го уровня. С вероятностью **35%** также выпадает один шлем класса победителя.

Шлем занимает слот «Голова» и даёт **7 мастерства, 5 выносливости и 10 брони**. Замена трофейного шлема 25-го уровня прибавляет 3 мастерства, 28 максимальных ХП и 4 брони. Торговец выкупает ненадетый экземпляр за **70 кредитов**. Для восьми вариантов использованы разные иконки моделей SWTOR с требуемым уровнем от 43 до 46.

| Класс | Иконка | Название и источник |
| --- | --- | --- |
| Сит-воин | ![](../frontend/public/images/items/sith_warrior_trophy_helmet_45.png) | [Боевой шлем](https://swtor.jedipedia.net/en/itm/combat-headgear-2) |
| Сит-инквизитор | ![](../frontend/public/images/items/sith_inquisitor_trophy_helmet_45.png) | [Головной убор из зейдской ткани](https://swtor.jedipedia.net/en/itm/zeyd-cloth-cap) |
| Имперский агент | ![](../frontend/public/images/items/imperial_agent_trophy_helmet_45.png) | [Штурмовой шлем из циридия](https://swtor.jedipedia.net/en/itm/ciridium-onslaught-headgear) |
| Охотник за головами | ![](../frontend/public/images/items/bounty_hunter_trophy_helmet_45.png) | [Взрывозащитный шлем MKII](https://swtor.jedipedia.net/en/itm/blastguard-helmet-mkii-2) |
| Рыцарь-джедай | ![](../frontend/public/images/items/jedi_knight_trophy_helmet_45.png) | [Кристаллический шлем сокрушителя MK-2](https://swtor.jedipedia.net/en/itm/crystalline-pummelers-headgear-mk-2) |
| Джедай-консул | ![](../frontend/public/images/items/jedi_consular_trophy_helmet_45.png) | [Кристаллический головной убор владыки Силы MK-2](https://swtor.jedipedia.net/en/itm/crystalline-force-lords-headgear-mk-2) |
| Контрабандист | ![](../frontend/public/images/items/smuggler_trophy_helmet_45.png) | [Кристаллический головной убор наводчика MK-2](https://swtor.jedipedia.net/en/itm/crystalline-targeters-headgear-mk-2) |
| Солдат | ![](../frontend/public/images/items/trooper_trophy_helmet_45.png) | [Кристаллический шлем бластерного стрелка MK-2](https://swtor.jedipedia.net/en/itm/crystalline-boltblasters-helmet-mk-2) |

## Торговец и личный инвентарь

`/merchant` показывает семь товаров выбранного класса в порядке требуемого уровня.
Сначала идёт оружие 5-го уровня за 25 кредитов, затем четыре предмета брони и два варианта оружия 15-го уровня по 75 кредитов.

| Слот | Уровень | Цена в кредитах | Мастерство | Выносливость | Мощь | Armor Rating |
| --- | ---: | ---: | ---: | ---: | ---: | ---: |
| Нагрудник | 7 | 20 | 4 | 8 | 1 | 24 |
| Нагрудник | 10 | 30 | 8 | 10 | 2 | 32 |
| Перчатки | 10 | 20 | 5 | 6 | 1 | 16 |
| Сапоги | 10 | 20 | 5 | 6 | 1 | 16 |

Остальные рейтинги брони равны нулю. Цены и баланс экспериментальные. Покупать
вещи можно заранее, надевать — с указанного в карточке уровня. Новая покупка
недоступна в активном бою. Кредиты списываются у персонажа; монеты картеля не используются.
Каждая покупка создаёт отдельный экземпляр, включая повторную покупку того же шаблона.
`/inventory` хранит вещи персонажа и загружает их по 20, от новых к старым.

API покупки: `GET /api/merchant?character_id=N`, `POST /api/merchant/purchase`,
`GET /api/inventory?character_id=N[&before=ID]`. Покупка принимает только
`character_id`, `offer_id`, `expected_price` (строка) и `request_id`.
Сервер проверяет сессию, бан аккаунта, выбранного персонажа, класс и текущую цену.
Списание через `WalletRepository.ApplyInTx`, создание экземпляра и неизменяемая
квитанция покупки выполняются в одной PostgreSQL-транзакции. Ошибка откатывает всё.

`request_id` уникален в пределах персонажа. Повтор с теми же параметрами возвращает
исходные ID покупки/вещи и остаток **на момент покупки**; актуальный баланс читается
заново из кошелька. Изменённые параметры с тем же ключом дают `purchase_conflict`.
Успешная квитанция воспроизводится даже после смены цены, отключения товара или
начала боя. Деньги и BIGINT ID передаются строками без потери точности в JavaScript.

При неизвестном результате браузер сохраняет команду в `sessionStorage` отдельно
для аккаунта и персонажа. Кнопка «Проверить покупку» повторяет исходную команду;
перезагрузка сама ничего не покупает. Новая покупка разрешается после выяснения
результата предыдущей. При недоступном хранилище команда сохраняется в памяти вкладки.

## Настройки добычи

Список `field_weapons_5` содержит восемь трофейных образцов оружия, по одному на класс.
В `starter_armor_10` входят 24 шаблона брони, по три на класс. У всех шаблонов вес 1.

| Ранг NPC | Оружие с NPC ур. 5–9 | Броня с NPC ур. 10–19 |
| --- | ---: | ---: |
| normal | 10% | 20% |
| strong | 20% | 35% |
| elite | 30% | 50% |

У обычного Сбойного грузового дроида в Квартале мастерских Корусанта и Повреждённого бурового дроида на Тропах каменоломен Дромунд-Кааса действует список `capital_veteran_16`. В каждой победе шанс получить трофейное оружие своего класса составляет 10%, одну из трёх деталей брони — 20%, закончить бой без вещи — 70%. Шанс определяется одним броском на предмет, затем сервер выбирает его по весам 3 для оружия и 2 для каждой детали брони. Вещь можно получить заранее и надеть с требуемого уровня.

`drop_chance_bp` хранится в сотых долях процента: 10000 означает 100%, 0 отключает
добычу. Шанс относится ко всему списку. После успешного броска выбирается максимум
один предмет по относительным весам **среди вариантов подходящего класса**. В базовом списке оружия
остаётся один шаблон, в `starter_armor_10` — три равновероятных слота. Список `capital_strong_wrists_15`
у двух сильных противников 18-го уровня содержит ровно одни подходящие наручи. При успешном броске они занимают весь предметный дроп.
У двух сильных противников 23-го уровня в списке `capital_strong_belts_20` по одному поясу на класс.
Список `capital_trophy_legs_25` у двух обычных противников 26-го уровня содержит по одному варианту поножей на класс.
У двух сильных дроидов 28-го уровня список `capital_strong_helmets_25` содержит по одному шлему на класс.
Список `capital_trophy_weapons_30` закреплён за двумя обычными противниками 31-го уровня. У каждого класса одна подходящая модель оружия.
Список `capital_strong_gloves_30` закреплён за двумя сильными противниками 33-го уровня в тех же районах. У каждого класса одна подходящая пара перчаток.
В Энергетических подуровнях и Древних катакомбах действует список `capital_trophy_boots_35` для двух обычных противников 36-го уровня. В нём по одной паре сапог на класс.
Список `capital_strong_chests_35` закреплён за двумя сильными противниками 38-го уровня в тех же локациях. При успешном броске игрок получает один нагрудник своего класса.
Для Подземного хищника в Закрытых секторах и Адепта тайного культа на Ритуальных площадках действует список `capital_trophy_wrists_40`. В нём по одной паре наручей на класс.
У сильных дроидов в тех же локациях действует список `capital_strong_belts_40`. Для каждого класса в нём один пояс.
К обычным противникам 46-го уровня в Глубинах нижнего города и Запечатанном святилище привязан список `capital_trophy_legs_45`. При успешном броске из него выпадает одна пара поножей класса победителя.
У Главаря банды и Адепта тайного культа в этих двух районах свой список `capital_strong_helmets_45`. В нём по одному шлему на класс.

`LootRepository.ForNPC` читает классовые варианты и дополнительно ограничивает
требуемый уровень вещи уровнем NPC. При отсутствии подходящих вещей возвращает nil,
не подменяя их другим классом. Привязка относится к `location_npcs`, потому что
один `npc_templates` может встречаться на разных уровнях. Фильтр не зависит от
уровня победившего персонажа: победа над более сильным NPC не должна ухудшать его добычу.

При старте боя сервер фиксирует скрытый результат в `battle_loot_rolls`: выбранный
шаблон либо NULL, если предмет не выпал. Класс берётся из персонажа на сервере,
уровень NPC — из снимка боя. Два независимых броска вычисляются из криптографического
seed боя через HMAC с доменами `loot/drop` и `loot/item`; число действий на выбор
не влияет. Изменение шансов или состава списка действует на последующие бои.

При победе одна транзакция добавляет `character_items`, квитанцию `battle_item_rewards`,
опыт, кредиты и итоговую запись журнала. Повторы, параллельные запросы и перезапуск
не создают вторую вещь. При ошибке сохранения вся операция откатывается, следующий
запрос использует прежний выбор. Отступление, поражение и истечение времени награды
не дают. Бои, начатые до этой миграции, завершаются без ретроактивной выдачи предметов.

Событие `won` содержит необязательный `loot` с ID экземпляра (строкой) и типизированным
снимком шаблона на момент выдачи. Экран победы показывает карточку и ссылку на инвентарь;
журнал — название добычи. Итоговое событие сохраняется после очистки подробного журнала
через 30 дней. Вещь автоматически не надевается; для надевания нужен её требуемый уровень.

## Продажа ненужных вещей

В карточке ненадетого предмета на `/inventory` есть цена и кнопка продажи.
Подтверждение показывает название и сумму; отмена ничего не меняет. Продажа
доступна вне боя, надетую вещь сначала нужно снять. Уровень персонажа не мешает
продать уже принадлежащую ему вещь. Обратный выкуп пока не предусмотрен.

| Уровень | Предмет | Выкуп покупной вещи (`premium`) | Выкуп трофея (`prototype`) |
| ---: | --- | ---: | ---: |
| 5 | Оружие | 6 | 9 |
| 7 | Нагрудник | 5 | — |
| 10 | Нагрудник | 7 | 12 |
| 10 | Перчатки, сапоги | 5 | 8 |
| 15 | Оружие | 18 | 25 |
| 15 | Наручи | — | 12 |
| 20 | Оружие | — | 35 |
| 20 | Пояс | — | 20 |
| 25 | Поножи | — | 25 |
| 25 | Шлем | — | 30 |
| 30 | Оружие | — | 50 |
| 30 | Перчатки | — | 40 |
| 35 | Сапоги | — | 45 |
| 35 | Нагрудник | — | 50 |
| 40 | Наручи | — | 55 |
| 40 | Пояс | — | 60 |
| 45 | Поножи | — | 65 |
| 45 | Шлем | — | 70 |

Это предварительные цены в кредитах, одинаковые для восьми классов. Они хранятся
в `merchant_buy_prices` отдельно от цены покупки. Отсутствие активной цены или
отключение торговца запрещает новую продажу. В API инвентаря `sell_price_credits`
содержит строковую текущую котировку; `"0"` означает, что продажи сейчас нет,
в том числе для надетой вещи.

`POST /api/merchant/sell` принимает `character_id`, строковые `item_id` и
`expected_price`, а также `request_id`. Сервер проверяет владельца, выбранного
персонажа, бой, экипировку и цену. При изменении цены возвращает `price_changed`:
нужно обновить инвентарь и подтвердить новую сумму. Кредиты зачисляются персонажу,
монеты картеля не меняются.

Зачисление в кошелёк, отметка `character_items.sold_at` и квитанция `merchant_sales`
сохраняются одной транзакцией. Проданный экземпляр скрывается из инвентаря,
сохраняя ID и ссылки из покупки/боя; надеть его или продать вторично нельзя.
Параллельная попытка надеть вещь согласуется с продажей блокировкой персонажа.
БД дополнительно запрещает сочетание продажи с экипировкой и изменение истории.

При потере ответа «Проверить продажу» повторяет исходную команду, включая цену.
Команда сохраняется в `sessionStorage` в пределах аккаунта и персонажа; чтение
страницы автоматически продажу не отправляет. Повтор возвращает прежнюю квитанцию
и баланс на момент операции. Баланс в интерфейсе затем перечитывается из кошелька.
Старый запрос покупки или награды за бой не возвращает проданную вещь в инвентарь.

Миграция `20261116000300_merchant_sales` сохраняет прежние вещи как непроданные.
Откат при наличии продаж запрещён. Сид `25_merchant_buy_prices.sql` добавляет
48 цен на броню, `28_field_weapons.sql` добавляет 16 цен на оружие,
`29_field_chests.sql` — восемь цен на нагрудники 7-го уровня.
Ещё 16 цен на полевое и трофейное оружие задаёт `31_veteran_weapons.sql`, восемь цен на облегчённое — `33_swift_weapons.sql`.
Повторный запуск сохраняет ручные правки и отключённые предложения.
Проверки — `tests/db/merchant_sale*_test.go`, маршруты и `tests/frontend/sale*`;
браузерный сценарий включает потерю уже успешного ответа и безопасный повтор.

## Хранение и наполнение

- `item_templates`: шаблон, класс, слот, уровень, качество, локальная иконка и
  отдельные числовые поля характеристик. Внешний `source_id` хранится строкой.
- `loot_tables` / `loot_table_entries`: список и относительные веса шаблонов.
- `npc_loot_tables`: одно размещение NPC, список добычи и общий шанс.
- `merchants` / `merchant_offers`: торговец, доступность, ссылка на шаблон и цена.
- `merchant_buy_prices`: отдельные закупочные цены по торговцу и шаблону.
- `character_items`: личные экземпляры с `character_id`, `item_template_id` и `sold_at`.
- `merchant_sales`: квитанция продажи, ID экземпляра, цена и запись начисления кредитов.
- `battle_loot_rolls`: неизменяемый результат выбора при старте боя, включая отсутствие вещи.
- `battle_item_rewards`: неизменяемая квитанция выдачи, уникальная по бою и экземпляру.
  При фиксации транзакции БД проверяет победу, владельца и выбранный шаблон.
- `merchant_purchases`: квитанция, ключ запроса, экземпляр, цена и запись кошелька.
  Она неизменяема, пока существует владелец. Продажа сохраняет ID экземпляра и
  квитанцию через `sold_at`; будущая утилизация также должна сохранять историю,
  чтобы не позволять повторно выполнить уже оплаченную команду.

Миграции каталога и торговли: `20261113000200_item_catalog`, `20261113000300_merchants_inventory`.
Выдача добычи: `20261116000200_battle_loot`; откат при наличии истории выбора запрещён,
чтобы не допустить повторной выдачи после обновления. Для возврата к старой версии
нужна резервная копия до этой миграции.
Броню, торговца и цены добавляют сиды 23–25. Сид `27_starting_weapons.sql` выдаёт
стартовое оружие, а `28_field_weapons.sql` добавляет оружие 5-го уровня, предложения и добычу.
Сид `29_field_chests.sql` добавляет нагрудники 7-го уровня, а `31_veteran_weapons.sql` — оружие 15-го уровня. Для двух обычных столичных дроидов сид 31 заменяет исходную привязку брони с шансом 20% на смешанную таблицу. Сид `32_capital_droid_rewards.sql` задаёт их ХП и опыт за победу. Повторный запуск сохраняет ID, изменённые цены, веса, назначенные списки и шансы добычи. Обновление применяют командами `npm run migrate` и `npm run seed`.

Сид `33_swift_weapons.sql` добавляет восемь облегчённых классовых моделей, предложения торговца и цены продажи. Он использует существующие числовые поля каталога, включая `alacrity`.
Сид `35_capital_trophy_bracers.sql` добавляет наручи и назначает их двум размещениям со стандартным шансом 35%. Начатый бой сохраняет выбранную при старте добычу.
Сид `38_capital_trophy_weapons.sql` добавляет список `capital_trophy_weapons_20` с одним оружием на класс и назначает его двум размещениям обычных NPC 21-го уровня. Повторная загрузка сохраняет настроенные характеристики, цены и привязки добычи.
Сид `40_capital_trophy_belts.sql` назначает пояс двум размещениям сильных NPC 23-го уровня. Встреча, начатая до добавления поясов, завершается с добычей, выбранной при её старте.
Сид `42_capital_trophy_leggings.sql` назначает поножи двум размещениям обычных NPC 26-го уровня. Регрессионные тесты `tests/db/capital_trophy_catalog_test.go` и `tests/db/capital_trophy_battle_test.go` проверяют повторную загрузку каталога и путь от победы до экипировки.
Сид `44_capital_trophy_helmets.sql` добавляет классовые шлемы и назначает их двум размещениям сильных дроидов 28-го уровня. Бои, начатые до обновления, завершаются с добычей, определённой при их старте.
Сид `45_capital_normal_31_experience.sql` задаёт опыт за двух обычных противников 31-го уровня. Сид `46_capital_trophy_weapons_30.sql` добавляет восемь моделей оружия, цены выкупа и список добычи для тех же размещений.
Сид `47_capital_strong_33_health.sql` задаёт стартовое здоровье двум сильным противникам 33-го уровня. Сид `48_capital_trophy_gloves_30.sql` добавляет им восемь классовых перчаток и цены выкупа. Повторный запуск сохраняет ручные настройки, а бои, начатые до установки, завершаются с прежней добычей.
Сид `49_capital_normal_36_experience.sql` задаёт 1 200 опыта за победу над двумя обычными NPC 36-го уровня. Сид `50_capital_trophy_boots_35.sql` назначает им классовые сапоги и задаёт цены выкупа. Уже начатый бой сохраняет опыт и результат броска добычи со старта встречи.
После сида `51_capital_strong_38_health.sql` Бандит-вышибала в Энергетических подуровнях и Древний дроид-хранитель в Древних катакомбах начинают новые бои с 550 ХП. В открытом бою сохраняются прежний максимум здоровья и уже нанесённый урон.
Сид `52_capital_trophy_chests_35.sql` добавляет для этих двух размещений восемь классовых нагрудников и цены их выкупа. Встречи, начатые до обновления, завершаются с исходным броском добычи.
Сид `53_capital_normal_41_experience.sql` задаёт награду за двух обычных противников 41-го уровня, а `54_capital_trophy_bracers_40.sql` добавляет восемь классовых наручей, цены выкупа и список добычи для тех же размещений. Бои, открытые до обновления, сохраняют награду со старта встречи.
Сид `55_capital_strong_43_health.sql` задаёт 551 ХП для новых встреч с сильными дроидами 43-го уровня в Закрытых секторах Корусканта и на Ритуальных площадках Дромунд-Кааса. Персонаж получает за победу 430 опыта и 258 кредитов.
Сид `56_capital_trophy_belts_40.sql` добавляет пояса, цены их выкупа и список добычи для этих двух дроидов. Начатая до обновления встреча сохраняет результат броска добычи со старта боя.
Сиды `57_capital_normal_46_experience.sql` и `58_capital_trophy_leggings_45.sql` задают 4 500 опыта и 15% на классовые поножи в двух столичных размещениях 46-го уровня. Новые правила действуют с начала следующего боя. Открытая встреча использует награду и бросок добычи, зафиксированные при её старте.
Сид `59_capital_strong_48_health.sql` задаёт 553 ХП для новых боёв с Главарём банды в Глубинах нижнего города и Адептом тайного культа в Запечатанном святилище. Награда за победу над каждым — 480 опыта и 288 кредитов.
Сид `60_capital_trophy_helmets_45.sql` добавляет классовые шлемы, цены выкупа и список добычи для этих двух размещений. Шанс получить шлем действует с начала нового боя.
Тесты каталога и лут-листов находятся в `tests/db/item_*_test.go`, покупки и инвентаря —
в `tests/db/merchant*_test.go` и `tests/db/inventory_test.go`. Браузерный сценарий
проверяет потерю ответа после оплаты, перезагрузку, безопасный повтор, пагинацию и
смену персонажа. `tests/loot/` проверяет шансы и веса, `tests/db/combat_loot*_test.go` —
атомарность, повторы, фильтры, миграции, сохранение истории и путь от победы до инвентаря.
`tests/db/field_weapons_test.go` проверяет все классовые образцы и замену стартового
клинка трофеем, а `tests/frontend/early-weapons.browser.mjs` — покупку и экипировку у игрока 5-го уровня.
Тестовые деньги, бои и вещи создаются только в изолированных схемах.

## Экипировка и характеристики

`/inventory` позволяет надеть вещь своего класса и уровня, `/equipment` — посмотреть
14 слотов и снять вещи. Предыдущая вещь при замене остаётся в инвентаре. Для имплантов
и реликвий выбирается свободный слот; если заняты оба, игрок явно выбирает заменяемый.
В активном бою изменение комплекта запрещено сервером.

`character_equipment` связывает слот и личный экземпляр. Состав слотов хранится в
`equipment_slots`; миграция `20261114000100_equipment` создаёт обе таблицы и нужные
поля персонажа без изменения прежнего HP. Владение экземпляром и запрет надеть его
дважды обеспечены внешним ключом и уникальным ограничением. Класс, уровень и
категорию слота проверяет модуль `equipment`.

`attributes` отдельно рассчитывает сумму базовых и надетых статов:

- Максимум HP = прежний максимум без вещей + 14 × выносливость экипировки.
- Бонус урона оружейной атаки = `ceil(0.20 × Mastery + 0.23 × Power)` плюс урон основной руки.
- Бонус урона Силы и технологий = `ceil(0.20 × Mastery + 0.23 × (Power + ForceTechPower))`.
- Бонус лечения = `ceil(0.14 × Mastery + 0.17 × Power)`. Для лечения Силой и технологиями к `Power` добавляется `ForceTechPower`.
- Снижение урона бронёй = `Armor Rating / (100 + Armor Rating)`.

Коэффициенты бонусов взяты из калькулятора. Формула брони экспериментальная.
Defense даёт шанс уклонения. Крит, точность, щит и поглощение участвуют в бою.
Скорость сокращает общий и личные откаты умений персонажа. Новые бои сохраняют
её в параметре `player_alacrity_percent` снимка правил версии 4. В прежних
снимках этот параметр отсутствует и бонус для всей такой встречи равен нулю.

При изменении максимума HP сначала учитывается прошедшая регенерация, затем
сохраняется доля здоровья с дробным остатком и округлением вниз. Цикл снять/надеть
не лечит персонажа. Энергия и сроки восстановления 300/60 секунд не меняются.
Суммарные характеристики проверяются на переполнение до сохранения.

API: `GET /api/equipment?character_id=N`, `PUT /api/equipment` с
`{character_id,slot,item_id,expected_revision}`. ID предмета и ревизия — строки;
`item_id:null` снимает вещь. Изменение состава, HP и ревизии атомарно. Устаревший
запрос получает `equipment_changed`; запрос уже установленного состояния ничего
не меняет. После потери ответа интерфейс перечитывает состояние без повторного PUT.

Правка шаблона уже надетой вещи требует отдельного пересчёта HP и ревизий владельцев;
текущие сиды не обновляют существующие шаблоны. Будущий редактор баланса должен
выполнять такую операцию согласованно. Down-миграция отказывается работать, пока
есть надетые вещи или применённые бонусы HP: сначала нужно снять экипировку.
Проверки находятся в `tests/attributes`, `tests/character/resource_resize_test.go`,
`tests/db/equipment*_test.go`, `tests/combat/equipment_test.go` и `tests/frontend/equipment*`.

## Вторичные боевые характеристики

`AttributeSummary.secondary` содержит итоговые проценты. В профиле и экипировке
они показаны рядом с рейтингами. Использованы кривые исследованного
[калькулятора](https://github.com/j2m5/swtor-calculator/blob/e377b8d9631fcd66246a0166575e3bcc0468146b/src/helpers/formulas.js)
с фиксированным уровнем нормировки **50**, независимо от текущего уровня персонажа:

`P = 100 × C × (1 − (1 − 0.01/C)^(R/(50 × D)))`

| Вклад рейтинга | C | D | Итоговый показатель |
| --- | ---: | ---: | --- |
| Accuracy | 0.30 | 3.2 | 100% + вклад рейтинга |
| Alacrity | 0.30 | 3.2 | Бонус скорости от 0 до 30% |
| Critical | 0.30 | 2.41 | Шанс: 5% + рейтинг + вклад Mastery; дополнительный эффект: 50% + рейтинг |
| Mastery | 0.20 | 12.93 | Только дополнительный шанс критического эффекта |
| Defense | 0.30 | 5 | 5% + вклад рейтинга |
| Shield | 0.50 | 2.079 | 5% + вклад рейтинга |
| Absorption | 0.50 | 2.189 | 20% + вклад рейтинга |

Дополнительный критический эффект +50% означает множитель 1.5 для урона или лечения.
Кривые имеют убывающую отдачу. Сначала складываются базовые и надетые рейтинги,
затем рассчитываются проценты; округление до двух знаков применяется только для UI.

Для откатов сервер использует полный процент скорости. Длительность равна
`ceil(базовые миллисекунды × 100 / (100 + процент скорости))`.
При 160 рейтинга бонус равен 1%. Общий откат занимает 1486 мс, личный откат
шестисекундного приёма — 5941 мс. Перед боем панель учитывает надетые вещи,
во время боя использует значения со старта встречи. Уже запущенные таймеры
сохраняют своё время готовности после отступления, смены экипировки и входа в игру.

Промах и уклонение проверяются первым броском. Точность выше 100% уменьшает шанс
уклонения цели. После попадания второй бросок определяет крит, щит или обычный удар:
крит и щит не срабатывают вместе, крит имеет приоритет при пересечении их диапазонов.
Броня снижает урон; при срабатывании щита применяется процент поглощения. Расчёт
округляется вниз после всех множителей, с минимумом 1 для частично сниженного удара.
Промах/уклонение и полное поглощение дают 0. Лечение проверяет свой крит отдельно.
Промах и уклонение расходуют энергию и запускают оба кулдауна обычным образом.

Для всех четырёх типов атаки действуют общие правила попадания, крита, уклонения,
брони и щита. Тип определяет источник бонусного урона. Рейтинг щита действует
самостоятельно, требование к генератору отложено.
NPC пока используют базовые проценты без рейтингов; их прежний рост HP, урона и
брони по уровню/рангу сохранён. Пассивная регенерация по-прежнему занимает 300/60 секунд.

Миграция `20261116000100_combat_secondary` добавляет `battle_executions.roll_seed`.
Для версий 3 и 4 сервер один раз генерирует 32 случайных байта, сохраняет их в транзакции
старта и использует HMAC-SHA256 от номера события и вида броска. Seed неизменяем и
не попадает в API. Повтор команды, откат транзакции и восстановление таймеров после
перезапуска сохраняют результат для того же состояния боя. Down-миграция запрещена
при наличии боёв версии 3, чтобы не потерять их сохранённое состояние.

JSON-события дополнены необязательными `outcome`, `absorbed`, `healing_critical`.
Старые события читаются как прежде. В журнале видны промахи, уклонения, криты,
срабатывания щита и поглощённый урон. Проверки: `tests/attributes/secondary_test.go`,
`tests/combat/secondary_test.go`, `tests/db/combat_secondary*_test.go`,
`tests/frontend/secondary*`; RNG и транзакции проверяются без случайно падающих тестов.

## Источники оформления

Карточки брони 10-го уровня в таблице ниже проверены 13.11.2026.
В них использованы классовые варианты war/kni, inq/jco, spy/smu и bh/tro.
Названия адаптированы на русский. Исходные ID и ссылки сохранены
в шаблонах. У некоторых источников модифицируемая конструкция — в нашем первом наборе
их оформление используется для монолитных предметов с собственными фиксированными статами.

| Семейство | Нагрудник | Перчатки | Сапоги |
| --- | --- | --- | --- |
| Initiate — воин / рыцарь | [Chestguard](https://swtor.jedipedia.net/en/itm/initiates-offense-chestguard) | [Handgear](https://swtor.jedipedia.net/en/itm/initiates-offense-handgear) | [Boots](https://swtor.jedipedia.net/en/itm/initiates-offense-boots) |
| Acolyte — инквизитор / консул | [Vestments](https://swtor.jedipedia.net/en/itm/acolytes-offense-vestments) | [Gloves](https://swtor.jedipedia.net/en/itm/acolytes-offense-gloves) | [Boots](https://swtor.jedipedia.net/en/itm/acolytes-offense-boots) |
| Scout — агент / контрабандист | [Jacket](https://swtor.jedipedia.net/en/itm/scouts-offense-jacket) | [Gloves](https://swtor.jedipedia.net/en/itm/scouts-offense-gloves) | [Boots](https://swtor.jedipedia.net/en/itm/scouts-offense-boots) |
| Trainee — охотник / солдат | [Body Armor](https://swtor.jedipedia.net/en/itm/trainees-offense-body-armor) | [Gauntlets](https://swtor.jedipedia.net/en/itm/trainees-offense-gauntlets) | [Boots](https://swtor.jedipedia.net/en/itm/trainees-offense-boots) |

Оригинальные изображения SWTOR получены из `swtorfiles.jedipedia.net/icons/56-4-1/`
для `prototype` и `icons/56-3-1/` для `premium`
и сохранены в `frontend/public/images/items/`; при игре запросов к внешнему сайту нет.
Классовые appearance идентифицируются в разделах Appearance исходных карточек.
Изображения принадлежат правообладателям SWTOR / Star Wars; Jedipedia — источник справочных данных.

## Стартовые атаки и оружие

Сиды `26_class_combat_abilities.sql` и `27_starting_weapons.sql` добавляют каждому
из восьми классов вторую прямую атаку и бесплатное оружие основной руки. Оружие
имеет уровень 1, качество `standard`, Weapon Damage 2 и Force/Tech Power 4.
Остальные характеристики равны нулю. Игрок получает один личный экземпляр при
создании персонажа. При обновлении существующего персонажа свободная основная рука
заполняется автоматически. При занятой руке или активном бое оружие ждёт в инвентаре.
Повторный запуск сидов сохраняет выбор игрока после снятия или замены оружия.

У каждого класса своя иконка. Джедаи и ситы получают учебные клинки, агент —
снайперскую винтовку, солдат — бластерную. У охотника и контрабандиста свои
модели пистолетов. Каждый шаблон хранит URL источника и его Global ID. Пути
исходных иконок в таблице даны относительно `https://swtorfiles.jedipedia.net/icons/`.
Игровые копии хранятся в `frontend/public/images/items/`.

| Класс / локальный файл без `.png` | Исходная карточка | Global ID | Исходная иконка |
| --- | --- | --- | --- |
| `sith_warrior_training_blade` | [Sith Training Blade](https://swtor.jedipedia.net/en/itm/sith-training-blade) | 16141080979677493850 | `56-2-1/melee.trainingsaber.a01_v01.png` |
| `sith_inquisitor_practice_blade` | [Favored Acolyte's Practice Lightsaber](https://swtor.jedipedia.net/en/itm/favored-acolytes-practice-lightsaber) | 16141162431080639562 | `56-3-1/electroblade.low05.a01_v01.png` |
| `jedi_knight_training_blade` | [Tythonian Training Lightsaber](https://swtor.jedipedia.net/en/itm/tythonian-training-lightsaber) | 16140979207774485497 | `56-3-1/electroblade.low03.a01_v01.png` |
| `jedi_consular_training_blade` | [Consular's Training Blade](https://swtor.jedipedia.net/en/itm/consulars-training-blade) | 16141090295123752854 | `56-3-1/electroblade.low05.a02_v01.png` |
| `imperial_agent_training_rifle` | [Standard-Issue Sniper Rifle](https://swtor.jedipedia.net/en/itm/standard-issue-sniper-rifle) | 16141148031538035076 | `56-2-1/rifle_sniperhigh36_a01_v01.png` |
| `bounty_hunter_training_blaster` | [Hunter's Blaster](https://swtor.jedipedia.net/en/itm/hunters-blaster) | 16141152696998161966 | `56-10-1-1/blaster.low06.a03_v02.png` |
| `smuggler_training_blaster` | [Common Blaster Pistol](https://swtor.jedipedia.net/en/itm/common-blaster-pistol) | 16141127682692919702 | `56-2-1/blaster.low06.a01_v02.png` |
| `trooper_training_rifle` | [Standard-Issue Blaster Rifle](https://swtor.jedipedia.net/en/itm/standard-issue-blaster-rifle) | 16140968659234566373 | `56-2-1/rifle.sniperlow02.a01_v02.png` |

Классовые приёмы и семь иконок взяты из PHP-прототипа игры. Исходные записи
хранились в таблице `lesson_allskills`, изображения — в `images/skills/`.
В нашей игре все восемь атак доступны с уровня 1, наносят 24
базового урона, расходуют 16 энергии и восстанавливаются 6000 мс. Из исходной
игры перенесены образ и роль атаки; эффекты представлены одним прямым попаданием.

| Класс | Атака / тип | ID `lesson_allskills` | Локальная иконка способности |
| --- | --- | ---: | --- |
| Sith Warrior | Force Scream / Force | 17 | `force_scream.png` |
| Jedi Knight | Blade Storm / Force | 29 | `blade_storm.png` |
| Sith Inquisitor | Shock / Force | 10 | `shock.png` |
| Jedi Consular | Project / Force | 14 | `project.png` |
| Imperial Agent | Fragmentation Grenade / Tech | 11 | `frag_grenade.png` |
| Smuggler | Thermal Grenade / Tech | 15 | `thermal_grenade.png` |
| Bounty Hunter | Missile Blast / Tech | 12 | `missile_blast.png` |
| Trooper | Explosive Round / Tech | 16 | `explosive_round.png` |

Иконка термальной гранаты контрабандиста взята из карточки его способности.
[Thermal Grenade в Jedipedia](https://swtor.jedipedia.net/en/abl/thermal-grenade)

## Следующие этапы

Следующие отдельные этапы: оставшиеся характеристики и расширение
каталога по уровням. Ограничения вместимости и обратный выкуп пока не реализованы.
Позже — оболочки, компоненты и ручная настройка статов.
