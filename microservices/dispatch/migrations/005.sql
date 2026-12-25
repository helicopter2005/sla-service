BEGIN;
ALTER TABLE couriers ADD COLUMN employee_id uuid UNIQUE;
ALTER TABLE order_status_history ADD COLUMN event_id uuid UNIQUE,
 ADD COLUMN received_at timestamptz DEFAULT clock_timestamp(),
 ADD COLUMN source_shift uuid REFERENCES courier_shifts(id),
 ADD COLUMN source_version integer;
UPDATE order_status_history SET received_at=NULL WHERE event_id IS NULL;
COMMENT ON SCHEMA public IS 'sla:005';
COMMIT;
