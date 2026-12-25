BEGIN;
ALTER TABLE orders ADD COLUMN original_shift_id uuid REFERENCES courier_shifts(id),
 ADD COLUMN corrected boolean NOT NULL DEFAULT false;
UPDATE orders o SET original_shift_id=p.shift_id,corrected=i.manual
 FROM plan_items i JOIN courier_plans p ON p.id=i.plan_id WHERE o.id=i.order_id;
CREATE INDEX orders_window ON orders(time_window_start);
CREATE INDEX events_by_order ON order_status_history(order_id,new_status,changed_at);
COMMENT ON SCHEMA public IS 'sla:007';
COMMIT;
