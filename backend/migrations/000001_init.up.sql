CREATE TABLE users (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), email VARCHAR(255) NOT NULL UNIQUE,
 password_hash TEXT NOT NULL, created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
CREATE TABLE business_profiles (
 user_id UUID PRIMARY KEY REFERENCES users(id) ON DELETE CASCADE,
 legal_form VARCHAR(30), industry TEXT, business_stage VARCHAR(30), region_code VARCHAR(10) NOT NULL DEFAULT '02', city TEXT,
 goals TEXT[] NOT NULL DEFAULT '{}', preferred_transaction VARCHAR(20), budget_monthly NUMERIC(14,2), purchase_budget NUMERIC(14,2),
 area_min NUMERIC(12,2), area_max NUMERIC(12,2), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 CHECK (budget_monthly IS NULL OR budget_monthly >= 0), CHECK (purchase_budget IS NULL OR purchase_budget >= 0),
 CHECK (area_min IS NULL OR area_min >= 0), CHECK (area_max IS NULL OR area_max >= 0),
 CHECK (area_min IS NULL OR area_max IS NULL OR area_min <= area_max),
 CHECK (preferred_transaction IS NULL OR preferred_transaction IN ('rent','sale','any'))
);
CREATE TABLE sources (id SMALLSERIAL PRIMARY KEY, code VARCHAR(50) NOT NULL UNIQUE, name TEXT NOT NULL, base_url TEXT NOT NULL, is_enabled BOOLEAN NOT NULL DEFAULT false);
CREATE TABLE categories (id SERIAL PRIMARY KEY, code TEXT NOT NULL UNIQUE, name TEXT NOT NULL, kind VARCHAR(20) NOT NULL CHECK(kind IN ('property','support')));
CREATE TABLE opportunities (
 id UUID PRIMARY KEY DEFAULT gen_random_uuid(), source_id SMALLINT NOT NULL REFERENCES sources(id), category_id INTEGER NOT NULL REFERENCES categories(id),
 external_id TEXT NOT NULL, kind VARCHAR(20) NOT NULL CHECK(kind IN ('property','support')), title TEXT NOT NULL, description TEXT,
 region_code VARCHAR(10), city TEXT, status VARCHAR(30) NOT NULL, source_status TEXT, source_url TEXT NOT NULL,
 published_at TIMESTAMPTZ, deadline_at TIMESTAMPTZ, raw_data JSONB, last_seen_at TIMESTAMPTZ NOT NULL DEFAULT now(), updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
 UNIQUE(source_id,external_id)
);
CREATE TABLE property_details (
 opportunity_id UUID PRIMARY KEY REFERENCES opportunities(id) ON DELETE CASCADE, transaction_type VARCHAR(30), price NUMERIC(14,2),
 price_period VARCHAR(20), payment_frequency TEXT, monthly_price NUMERIC(14,2), currency VARCHAR(3), vat_status VARCHAR(30),
 area_m2 NUMERIC(12,2), address TEXT, cadastral_number TEXT, intended_use TEXT, restrictions TEXT, images TEXT[] NOT NULL DEFAULT '{}', characteristics JSONB
);
CREATE TABLE support_details (
 opportunity_id UUID PRIMARY KEY REFERENCES opportunities(id) ON DELETE CASCADE, support_type VARCHAR(50), amount_max NUMERIC(14,2),
 industries TEXT[] NOT NULL DEFAULT '{}', recipients TEXT, conditions TEXT, requirements TEXT, application_procedure TEXT, documents TEXT,
 legal_basis TEXT, operator TEXT, contacts JSONB
);
CREATE TABLE favorites (user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE, opportunity_id UUID NOT NULL REFERENCES opportunities(id) ON DELETE CASCADE,
 created_at TIMESTAMPTZ NOT NULL DEFAULT now(), PRIMARY KEY(user_id,opportunity_id));
CREATE TABLE sync_runs (id BIGSERIAL PRIMARY KEY, source_id SMALLINT NOT NULL REFERENCES sources(id), scope TEXT NOT NULL, started_at TIMESTAMPTZ NOT NULL,
 finished_at TIMESTAMPTZ, status VARCHAR(20) NOT NULL CHECK(status IN ('running','success','partial','failed')),
 inserted_count INTEGER NOT NULL DEFAULT 0, updated_count INTEGER NOT NULL DEFAULT 0, skipped_count INTEGER NOT NULL DEFAULT 0, error_message TEXT);
CREATE TABLE refresh_sessions (id UUID PRIMARY KEY DEFAULT gen_random_uuid(), user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
 token_hash TEXT NOT NULL UNIQUE, expires_at TIMESTAMPTZ NOT NULL, revoked_at TIMESTAMPTZ, created_at TIMESTAMPTZ NOT NULL DEFAULT now());
CREATE INDEX opportunities_kind_status_region_idx ON opportunities(kind,status,region_code);
CREATE INDEX opportunities_category_idx ON opportunities(category_id);
CREATE INDEX opportunities_deadline_idx ON opportunities(deadline_at);
CREATE INDEX opportunities_published_idx ON opportunities(published_at DESC,id);
CREATE INDEX property_monthly_price_idx ON property_details(monthly_price);
CREATE INDEX property_area_idx ON property_details(area_m2);
CREATE INDEX favorites_opportunity_idx ON favorites(opportunity_id);
CREATE INDEX sync_runs_source_started_idx ON sync_runs(source_id,started_at);
CREATE INDEX refresh_sessions_user_idx ON refresh_sessions(user_id);
INSERT INTO sources(code,name,base_url) VALUES ('torgi','ГИС Торги','https://torgi.gov.ru/'),('investrb','ИнвестРБ','https://investrb.ru/ru/business/support/support/') ON CONFLICT(code) DO NOTHING;
INSERT INTO categories(code,name,kind) VALUES ('nonresidential','Нежилые помещения','property'),('land','Земельные участки','property'),('grant','Субсидии и гранты','support'),('tax_benefit','Налоговые льготы','support'),('consulting','Консультирование','support'),('other_property','Другое имущество','property'),('other_support','Другая поддержка','support') ON CONFLICT(code) DO NOTHING;
