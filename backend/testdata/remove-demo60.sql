-- Unpublish bookmarked cards while retaining their IDs and all favorites.
\set ON_ERROR_STOP on
BEGIN;
SET LOCAL lock_timeout='3s';
DO $guard$
BEGIN
 IF current_database() NOT IN ('torga_demo','release_test') THEN RAISE EXCEPTION 'demo database required'; END IF;
 PERFORM pg_advisory_xact_lock(604016);
END $guard$;
LOCK TABLE favorites IN SHARE ROW EXCLUSIVE MODE;
UPDATE opportunities SET status='unavailable',updated_at=now()
WHERE source_id=(SELECT id FROM sources WHERE code='demo60' AND base_url='urn:torga:demo60')
 AND raw_data @> '{"synthetic":true,"dataset":"demo60-v1"}';
DELETE FROM opportunities o
WHERE o.source_id=(SELECT id FROM sources WHERE code='demo60' AND base_url='urn:torga:demo60')
 AND o.raw_data @> '{"synthetic":true,"dataset":"demo60-v1"}'
 AND NOT EXISTS(SELECT FROM favorites f WHERE f.opportunity_id=o.id);
COMMIT;
