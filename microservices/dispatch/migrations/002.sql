BEGIN;
ALTER TABLE shift_equipment
 ADD COLUMN planned_quantity INTEGER,
 ADD CONSTRAINT valid_stock CHECK (
   reserved_quantity >= 0 AND issued_quantity >= 0 AND used_quantity >= 0 AND returned_quantity >= 0
   AND used_quantity::bigint + returned_quantity <= issued_quantity
   AND (planned_quantity IS NULL OR planned_quantity >= greatest(reserved_quantity,issued_quantity))
 );
ALTER TABLE service_equipment ADD CHECK(quantity > 0);
ALTER TABLE services ADD CHECK(duration_minutes > 0);
ALTER TABLE courier_shifts ADD CHECK(preparation_minutes >= 0 AND end_at > start_at + preparation_minutes * interval '1 minute');
COMMENT ON SCHEMA public IS 'sla:002';
COMMIT;
