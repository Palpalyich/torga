INSERT INTO categories(code,name,kind) VALUES
  ('rent_benefit','Льготы по аренде','support'),
  ('credit_guarantee','Льготное кредитование и гарантии','support'),
  ('training','Обучение','support'),
  ('leasing','Лизинг','support'),
  ('export','Поддержка экспорта','support'),
  ('certification','Аккредитация и сертификация','support')
ON CONFLICT(code) DO NOTHING;

-- Repair legacy imports using evidence from the source payload or detail row.
UPDATE opportunities o SET category_id = c.id
FROM sources s, categories c
WHERE s.id = o.source_id AND s.code = 'investrb' AND o.kind = 'support'
  AND c.kind = o.kind
  AND c.code = CASE COALESCE(NULLIF(o.raw_data->>'support_type', ''),
                              (SELECT d.support_type FROM support_details d WHERE d.opportunity_id=o.id))
    WHEN '692' THEN 'grant' WHEN '694' THEN 'tax_benefit' WHEN '2990' THEN 'rent_benefit'
    WHEN '693' THEN 'credit_guarantee' WHEN '679' THEN 'consulting'
    WHEN '2987' THEN 'training' WHEN '2988' THEN 'leasing' WHEN '2989' THEN 'export'
    WHEN '2991' THEN 'certification'
  END;

UPDATE opportunities o SET category_id = c.id
FROM sources s, categories c
WHERE s.id = o.source_id AND s.code = 'torgi' AND o.kind = 'property'
  AND c.kind = o.kind AND c.code = CASE
    WHEN o.raw_data#>>'{category,code}' = '11' THEN 'nonresidential'
    WHEN o.raw_data#>>'{category,code}' IN ('301','302','303','304','305','306','307','308','309') THEN 'land'
  END;

UPDATE opportunities o SET category_id = fallback.id
FROM categories previous, categories fallback
WHERE previous.id = o.category_id AND previous.kind <> o.kind
  AND fallback.kind = o.kind AND fallback.code = 'other_' || o.kind;

ALTER TABLE categories ADD CONSTRAINT categories_id_kind_key UNIQUE(id,kind);
ALTER TABLE opportunities ADD CONSTRAINT opportunities_category_kind_fkey
  FOREIGN KEY(category_id,kind) REFERENCES categories(id,kind);
ALTER TABLE support_details
  ADD COLUMN category_codes TEXT[] NOT NULL DEFAULT '{}',
  ADD COLUMN territory TEXT;
ALTER TABLE sync_runs ADD COLUMN error_count INTEGER NOT NULL DEFAULT 0 CHECK(error_count >= 0);
