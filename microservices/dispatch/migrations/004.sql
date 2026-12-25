BEGIN;
ALTER TABLE courier_shifts ADD COLUMN available_after timestamptz;
ALTER TABLE plan_items ADD COLUMN forecast_end timestamptz CHECK(forecast_end>=planned_end_at);
COMMENT ON SCHEMA public IS 'sla:004';
COMMIT;
