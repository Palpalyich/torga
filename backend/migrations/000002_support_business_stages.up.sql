ALTER TABLE support_details
    ADD COLUMN IF NOT EXISTS business_stages TEXT[] NOT NULL DEFAULT '{}';
