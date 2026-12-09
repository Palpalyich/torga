-- Synthetic development fixtures only. These records are NOT real offers.
-- Apply after migrations: psql "$DATABASE_URL" -f testdata/seed.sql
BEGIN;

INSERT INTO opportunities
    (id, source_id, category_id, external_id, kind, title, description,
     region_code, city, status, source_status, source_url, raw_data)
SELECT
    '10000000-0000-4000-8000-000000000001'::uuid, s.id, c.id,
    'demo-property-rent', 'property',
    '[ТЕСТ] Нежилое помещение для аренды, Уфа',
    'Синтетическая запись для проверки фильтров и рекомендаций. Не является реальным предложением.',
    '02', 'Уфа', 'open', 'demo', 'https://example.test/torga-demo/property-rent',
    '{"synthetic":true}'::jsonb
FROM sources s CROSS JOIN categories c
WHERE s.code='torgi' AND c.code='nonresidential'
ON CONFLICT (source_id, external_id) DO UPDATE SET
    title=EXCLUDED.title, description=EXCLUDED.description,
    region_code=EXCLUDED.region_code, city=EXCLUDED.city,
    status=EXCLUDED.status, source_url=EXCLUDED.source_url, raw_data=EXCLUDED.raw_data;

INSERT INTO property_details
    (opportunity_id, transaction_type, price, price_period, monthly_price,
     currency, vat_status, area_m2, address, intended_use, restrictions, images)
SELECT id, 'rent', 30000.00, 'month', 30000.00,
       'RUB', 'unknown', 24.00, 'Тестовый адрес, Уфа',
       'Торговля и услуги', 'Синтетические данные для разработки',
       ARRAY[]::text[]
FROM opportunities WHERE external_id='demo-property-rent'
ON CONFLICT (opportunity_id) DO UPDATE SET
    transaction_type=EXCLUDED.transaction_type, price=EXCLUDED.price,
    price_period=EXCLUDED.price_period, monthly_price=EXCLUDED.monthly_price,
    currency=EXCLUDED.currency, vat_status=EXCLUDED.vat_status,
    area_m2=EXCLUDED.area_m2, address=EXCLUDED.address,
    intended_use=EXCLUDED.intended_use, restrictions=EXCLUDED.restrictions,
    images=EXCLUDED.images;

INSERT INTO opportunities
    (id, source_id, category_id, external_id, kind, title, description,
     region_code, city, status, source_status, source_url, raw_data)
SELECT
    '10000000-0000-4000-8000-000000000002'::uuid, s.id, c.id,
    'demo-support-grant', 'support',
    '[ТЕСТ] Грант для субъектов МСП',
    'Синтетическая запись для проверки подбора мер поддержки. Не является реальной программой.',
    '02', 'Уфа', 'open', 'demo', 'https://example.test/torga-demo/support-grant',
    '{"synthetic":true}'::jsonb
FROM sources s CROSS JOIN categories c
WHERE s.code='investrb' AND c.code='grant'
ON CONFLICT (source_id, external_id) DO UPDATE SET
    title=EXCLUDED.title, description=EXCLUDED.description,
    region_code=EXCLUDED.region_code, city=EXCLUDED.city,
    status=EXCLUDED.status, source_url=EXCLUDED.source_url, raw_data=EXCLUDED.raw_data;

INSERT INTO support_details
    (opportunity_id, support_type, amount_max, industries, recipients,
     conditions, requirements, business_stages, application_procedure,
     documents, legal_basis, operator)
SELECT id, 'grant', 300000.00, ARRAY['trade_services','agriculture'],
       'ИП и субъекты малого и среднего предпринимательства',
       'Тестовые условия. Проверить по реальному источнику перед использованием.',
       'Синтетические требования для интеграционных тестов.',
       ARRAY['starting','operating'],
       'Тестовая процедура подачи заявки.',
       'Тестовый перечень документов.',
       'Не применимо: синтетическая запись.',
       'Тестовый оператор'
FROM opportunities WHERE external_id='demo-support-grant'
ON CONFLICT (opportunity_id) DO UPDATE SET
    support_type=EXCLUDED.support_type, amount_max=EXCLUDED.amount_max,
    industries=EXCLUDED.industries, recipients=EXCLUDED.recipients,
    conditions=EXCLUDED.conditions, requirements=EXCLUDED.requirements,
    business_stages=EXCLUDED.business_stages,
    application_procedure=EXCLUDED.application_procedure,
    documents=EXCLUDED.documents, legal_basis=EXCLUDED.legal_basis,
    operator=EXCLUDED.operator;

COMMIT;
