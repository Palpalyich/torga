ALTER TABLE sync_runs DROP COLUMN error_count;
ALTER TABLE support_details DROP COLUMN territory, DROP COLUMN category_codes;
ALTER TABLE opportunities DROP CONSTRAINT opportunities_category_kind_fkey;
ALTER TABLE categories DROP CONSTRAINT categories_id_kind_key;
-- Retain any categories and assignments in use to preserve existing records.
