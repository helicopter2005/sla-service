BEGIN;
ALTER TABLE courier_shifts ADD COLUMN kit_revision bigint NOT NULL DEFAULT 0;
COMMENT ON SCHEMA public IS 'sla:011';
COMMIT;
