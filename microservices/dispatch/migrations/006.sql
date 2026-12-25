BEGIN;
ALTER TABLE plan_items ADD COLUMN assignment_id uuid NOT NULL DEFAULT gen_random_uuid(), ADD COLUMN manual boolean NOT NULL DEFAULT false;
COMMENT ON SCHEMA public IS 'sla:006';
COMMIT;
