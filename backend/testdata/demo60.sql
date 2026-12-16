-- psql -X -v ON_ERROR_STOP=1 -v demo_date=2026-12-16 -f demo60.sql
-- Explicit demo-only load. Reusing the same date preserves the schedule.
\set ON_ERROR_STOP on
BEGIN;
SET LOCAL lock_timeout='3s';
SET LOCAL timezone='UTC';
SELECT set_config('torga.demo_date', :'demo_date', true);
DO $demo$
DECLARE
 anchor timestamptz := current_setting('torga.demo_date')::date + time '08:00';
 src smallint;
 r record;
 uid uuid;
 ext text;
 cat integer;
 typ text;
 state text;
 about text;
 allowed text;
BEGIN
 IF current_database() NOT IN ('torga_demo','release_test') THEN RAISE EXCEPTION 'demo database required'; END IF;
 PERFORM pg_advisory_xact_lock(604016);
 INSERT INTO sources(code,name,base_url) VALUES ('demo60','Учебный каталог «Торги»','urn:torga:demo60')
 ON CONFLICT(code) DO NOTHING;
 SELECT id INTO STRICT src FROM sources WHERE code='demo60' AND base_url='urn:torga:demo60' AND NOT is_enabled;
 FOR r IN SELECT * FROM (VALUES
 -- slot, category, city, title, purpose/industry, area, price/ceiling, period/stage, restriction/recipient
 (1,'nonresidential','Уфа','Помещение под кофейню','Общественное питание и торговля',24,30000,'month','Без открытого огня'),
 (2,'nonresidential','Стерлитамак','Швейная мастерская','Лёгкая промышленность и пошив одежды',68,432000,'year','Дневной режим работы'),
 (3,'nonresidential','Салават','Магазин у остановки','Розничная торговля',53,3850000,'sale','Отдельный вход'),
 (4,'nonresidential','Уфа','Зал для занятий и встреч','Уставная деятельность социально ориентированной НКО',82,216000,'year','Только для НКО'),
 (5,'nonresidential','Октябрьский','Офис для студии разработки','ИТ и программирование',41,23500,'month','Без производственного оборудования'),
 (6,'nonresidential','Нефтекамск','Цех сборки мебели','Производство мебели',214,8400000,'sale','Требуется вентиляция'),
 (7,'nonresidential','Белорецк','Пункт проката лыж','Туризм и услуги проката',36,192000,'year','Сезонное хранение инвентаря'),
 (8,'nonresidential','Туймазы','Склад с погрузочной зоной','Транспорт и логистика',315,78000,'month','Доступ грузового транспорта днём'),
 (9,'nonresidential','Бирск','Гончарная мастерская','Творческая мастерская',48.5,14500,'month','Печь согласуется отдельно'),
 (10,'nonresidential','Кумертау','Сервисный бокс','Ремонт техники и услуги',93,2760000,'sale','Предусмотреть сбор отходов'),
 (11,'nonresidential','Уфа','Пекарня с витриной','Общественное питание',57,540000,'year','Нужна вытяжка'),
 (12,'nonresidential','Ишимбай','Пункт выдачи заказов','Торговля и услуги',29,NULL,NULL,'Без хранения продуктов'),
 (13,'nonresidential','Сибай','Офис проектного бюро','Строительство и проектирование',72,31500,'month','Офисная эксплуатация'),
 (14,'nonresidential','Дюртюли','Павильон для фермерской лавки','Торговля сельхозпродукцией',32,240000,'year','Холодильники арендатора'),
 (15,'nonresidential','Мелеуз','Склад упаковки','Оптовая торговля',128,4100000,'sale','Только сухое хранение'),
 (16,'nonresidential','Уфа','Студия фотографии','Культура и творческие услуги',64,37000,'month','Без изменения фасада'),
 (17,'nonresidential','Стерлитамак','Ателье ремонта одежды','Пошив одежды и услуги',27,168000,'year','Дневной режим работы'),
 (18,'nonresidential','Учалы','Мастерская столяра','Деревообработка',108,39500,'month','Необходима аспирация'),
 (19,'nonresidential','Белебей','Офис управляющей компании','ЖКХ и коммунальные услуги',84,3250000,'sale','Приём посетителей в рабочие дни'),
 (20,'nonresidential','Уфа','Помещение для мастерской','Бытовые услуги',NULL,21000,'month','Площадь уточняется'),
 (21,'land','Уфа','Участок под теплицы','Сельское хозяйство',2400,144000,'year','Без жилой застройки'),
 (22,'land','Стерлитамак','Участок под склад','Транспорт и логистика',5000,6900000,'sale','Нужен проект подъезда'),
 (23,'land','Бирск','Земля для питомника','Выращивание сельхозкультур',12000,19000,'month','Сохранить плодородный слой'),
 (24,'land','Белорецк','Участок для кемпинга','Туризм',7600,312000,'year','Только сезонные сооружения'),
 (25,'land','Ишимбай','Площадка под мастерскую','Производство',1650,2150000,'sale','Ограничение по шуму'),
 (26,'land','Мелеуз','Поле для овощеводства','Сельское хозяйство',45000,96000,'year','Сельскохозяйственное использование'),
 (27,'land','Туймазы','Площадка для автосервиса','Транспорт и сервис',2100,42000,'month','Требуется водоотведение'),
 (28,'land','Салават','Земля для сборочного цеха','Промышленное производство',8200,9800000,'sale','В границах промышленной зоны'),
 (29,'land','Сибай','Участок для пасеки','Сельское хозяйство',30000,72000,'year','Без капитального строительства'),
 (30,'land','Октябрьский','Участок под торговый павильон','Розничная торговля',430,27000,'month','Только сборные конструкции'),
 (31,'land','Нефтекамск','Земля под распределительный центр','Логистика',18000,16500000,'sale','Требуется план движения грузов'),
 (32,'land','Учалы','Площадка для лесопилки','Лесное хозяйство и деревообработка',6400,264000,'year','Обязательна пылезащита'),
 (33,'land','Дюртюли','Участок под ягодную ферму','Фермерское хозяйство',23500,124000,'year','Только для выращивания ягод'),
 (34,'land','Кумертау','Площадка для стройматериалов','Строительство',3500,3100000,'sale','Без опасных веществ'),
 (35,'land','Уфа','Земля под гостевой комплекс','Туризм',4800,61000,'month','Проект согласуется отдельно'),
 (36,'grant','Уфа','Грант на оборудование кофейни','trade_services',NULL,300000,'starting','Только ИП'),
 (37,'grant','Стерлитамак','Субсидия на обновление станков','manufacturing',NULL,1500000,'expanding','Только юридические лица'),
 (38,'grant','Бирск','Грант на творческую мастерскую','culture',NULL,450000,'operating','Только некоммерческие организации'),
 (39,'grant','Уфа','Грант на цифровую доступность','it',NULL,700000,'starting','Только социально ориентированные НКО'),
 (40,'grant','Белорецк','Субсидия на туристическое снаряжение','tourism',NULL,280000,'operating','ИП и юридические лица'),
 (41,'grant','Мелеуз','Грант на капельный полив','agriculture',NULL,820000,'expanding','Только ИП'),
 (42,'grant','Уфа','Грант для общественной студии','culture',NULL,350000,'starting','Только НКО'),
 (43,'grant','Белебей','Субсидия на швейные машины','light_industry',NULL,210000,'starting','Только ИП'),
 (44,'grant','Салават','Субсидия на энергоаудит','housing_services',NULL,NULL,'operating','Только юридические лица'),
 (45,'grant','Туймазы','Грант на логистический прототип','transport',NULL,950000,'idea','ИП и юридические лица'),
 (46,'tax_benefit','Уфа','Льгота для начинающих разработчиков','it',NULL,NULL,'starting','Только ИП'),
 (47,'tax_benefit','Нефтекамск','Льгота при модернизации производства','manufacturing',NULL,NULL,'expanding','Только юридические лица'),
 (48,'tax_benefit','Бирск','Льгота для сельских мастерских','light_industry',NULL,NULL,'operating','Только ИП'),
 (49,'tax_benefit','Белорецк','Льгота для гостевых домов','tourism',NULL,NULL,'operating','ИП и юридические лица'),
 (50,'tax_benefit','Стерлитамак','Льгота для переработчиков сырья','agriculture',NULL,NULL,'expanding','Только юридические лица'),
 (51,'credit_guarantee','Уфа','Льготный заём на открытие магазина','trade_services',NULL,1200000,'starting','Только ИП'),
 (52,'credit_guarantee','Сибай','Гарантия на покупку техники','agriculture',NULL,3500000,'expanding','Только юридические лица'),
 (53,'credit_guarantee','Салават','Заём на оборотные средства','manufacturing',NULL,4500000,'operating','ИП и юридические лица'),
 (54,'credit_guarantee','Октябрьский','Микрозаём для ремонтной бригады','construction',NULL,750000,'starting','Только ИП'),
 (55,'credit_guarantee','Учалы','Финансирование сушильной камеры','forestry',NULL,2800000,'expanding','Только юридические лица'),
 (56,'consulting','Уфа','Консультация по бизнес-плану','trade_services',NULL,NULL,'idea','ИП и юридические лица'),
 (57,'consulting','Стерлитамак','Разбор себестоимости продукции','manufacturing',NULL,NULL,'operating','Только ИП'),
 (58,'consulting','Уфа','Консультация по социальному проекту','culture',NULL,NULL,'starting','Только НКО'),
 (59,'consulting','Белорецк','Подготовка маршрута экскурсии','tourism',NULL,NULL,'expanding','ИП и юридические лица'),
 (60,'consulting','Нефтекамск','Разбор заявки на цифровой сервис','it',NULL,NULL,'idea','Только юридические лица')
 ) AS x(n,code,town,label,sector,area,cost,period,rule) LOOP
   uid := ('10000000-0000-4000-8000-'||lpad((CASE r.n WHEN 36 THEN 2 WHEN 2 THEN 36 ELSE r.n END)::text,12,'0'))::uuid;
   ext := CASE r.n WHEN 1 THEN 'demo-property-rent' WHEN 36 THEN 'demo-support-grant' ELSE 'demo60-'||r.n END;
   SELECT id,kind INTO STRICT cat,typ FROM categories WHERE code=r.code;
   state := CASE WHEN r.n IN (12,44,49,60) THEN 'unknown' WHEN r.n IN (7,20,25,33,45,55) THEN 'published' ELSE 'open' END;
   about := 'Учебный пример. Предложение вымышлено, заявки не принимаются. ' || r.rule || '.';
   INSERT INTO opportunities AS o(id,source_id,category_id,external_id,kind,title,description,region_code,city,status,source_status,source_url,published_at,deadline_at,raw_data)
   VALUES(uid,src,cat,ext,typ,'[ДЕМО] '||r.label||' · '||r.town,about,'02',r.town,state,'demo','urn:uuid:'||uid,
     anchor - (r.n*17%61)*interval '3 hours',
     CASE WHEN state<>'unknown' THEN anchor + (14+r.n*19%61)*interval '1 day' END,
     jsonb_build_object('synthetic',true,'dataset','demo60-v1','slot',r.n))
   ON CONFLICT(id) DO UPDATE SET source_id=excluded.source_id, category_id=excluded.category_id,
    title=excluded.title,description=excluded.description,region_code=excluded.region_code,city=excluded.city,
    status=excluded.status,source_status=excluded.source_status,source_url=excluded.source_url,
    published_at=excluded.published_at,deadline_at=excluded.deadline_at,raw_data=excluded.raw_data
   WHERE o.external_id=ext AND o.kind=typ AND o.raw_data @> '{"synthetic":true}' AND
     ((o.source_id=src AND o.raw_data->>'dataset'='demo60-v1') OR
      (r.n IN (1,36) AND o.source_status='demo' AND o.source_id=(SELECT id FROM sources WHERE code=CASE r.n WHEN 1 THEN 'torgi' ELSE 'investrb' END)));
   IF NOT FOUND THEN RAISE EXCEPTION 'Conflicting UUID in slot %',r.n; END IF;
   IF typ='property' THEN
     INSERT INTO property_details(opportunity_id,transaction_type,price,price_period,payment_frequency,monthly_price,
       currency,vat_status,area_m2,address,intended_use,restrictions,images)
     VALUES(uid,CASE WHEN r.period='sale' THEN 'sale' ELSE 'rent' END,r.cost,
       CASE WHEN r.period='sale' THEN 'one_time' ELSE r.period END,
       CASE r.period WHEN 'sale' THEN 'Единовременно' WHEN 'month' THEN 'Ежемесячно' WHEN 'year' THEN 'Ежеквартально' END,
       CASE r.period WHEN 'month' THEN r.cost WHEN 'year' THEN round(r.cost/12.0,2) END,
       CASE WHEN r.cost IS NOT NULL THEN 'RUB' END,
       CASE WHEN r.cost IS NULL THEN 'unknown' WHEN r.n%5=0 THEN 'excluded' ELSE 'included' END,
       r.area,r.town||', учебная площадка № '||r.n,r.sector,r.rule,'{}')
     ON CONFLICT(opportunity_id) DO UPDATE SET transaction_type=excluded.transaction_type,price=excluded.price,
       price_period=excluded.price_period,payment_frequency=excluded.payment_frequency,monthly_price=excluded.monthly_price,
       currency=excluded.currency,vat_status=excluded.vat_status,area_m2=excluded.area_m2,address=excluded.address,
       intended_use=excluded.intended_use,restrictions=excluded.restrictions,images=excluded.images;
   ELSE
     allowed := CASE r.code WHEN 'grant' THEN 'Смета и план расходования средств'
       WHEN 'tax_benefit' THEN 'Расчёт налоговой базы и подтверждение деятельности'
       WHEN 'credit_guarantee' THEN 'Финансовая модель и график погашения'
       ELSE 'Краткое описание вопроса для эксперта' END;
     INSERT INTO support_details(opportunity_id,support_type,amount_max,industries,recipients,conditions,requirements,
       business_stages,application_procedure,documents,legal_basis,operator,category_codes,territory)
     VALUES(uid,r.code,r.cost,ARRAY[r.sector],r.rule,
       'Учебный сценарий для бизнеса в Республике Башкортостан. '||r.rule||'.',allowed,
       ARRAY[r.period],'Демонстрация без подачи заявки.',allowed,NULL,'Учебный каталог',ARRAY[r.code],'Республика Башкортостан')
     ON CONFLICT(opportunity_id) DO UPDATE SET support_type=excluded.support_type,amount_max=excluded.amount_max,
       industries=excluded.industries,recipients=excluded.recipients,conditions=excluded.conditions,requirements=excluded.requirements,
       business_stages=excluded.business_stages,application_procedure=excluded.application_procedure,documents=excluded.documents,
       legal_basis=excluded.legal_basis,operator=excluded.operator,category_codes=excluded.category_codes,territory=excluded.territory;
   END IF;
 END LOOP;
 IF (SELECT count(*) FROM opportunities WHERE source_id=src AND raw_data->>'dataset'='demo60-v1')<>60 THEN
   RAISE EXCEPTION 'Expected 60 demo records';
 END IF;
END $demo$;
COMMIT;
