BEGIN;
ALTER TABLE courier_shifts ADD COLUMN finish_on_site boolean NOT NULL DEFAULT false;
CREATE INDEX IF NOT EXISTS kit_reserve ON shift_equipment(equipment_id,shift_id) WHERE reserved_quantity>0;
CREATE FUNCTION reserved_stock(b uuid,item uuid,except_shift uuid DEFAULT NULL)
RETURNS bigint LANGUAGE sql STABLE AS $$
 SELECT coalesce(sum(k.reserved_quantity),0)
 FROM shift_equipment k JOIN courier_shifts s ON k.shift_id=s.id
 WHERE s.branch_id=b AND s.status='planned' AND s.end_at>now() AND k.equipment_id=item
 AND k.reserved_quantity>0 AND s.id IS DISTINCT FROM except_shift
$$;
CREATE FUNCTION kit_limit(b uuid,item uuid,sid uuid,planned integer)
RETURNS integer LANGUAGE sql STABLE AS $$
 SELECT least(planned,greatest(0,coalesce((select quantity from inventory where branch_id=b and equipment_id=item),0)-reserved_stock(b,item,sid)))::int
$$;
CREATE FUNCTION tyumen_zone(lat double precision,lon double precision)
RETURNS uuid LANGUAGE sql IMMUTABLE AS $$
 SELECT id FROM (VALUES
 ('2983190f-fb58-574b-b64d-e9a76336e099'::uuid,57.1522,65.5272),
 ('60000000-0000-4000-8000-000000000002'::uuid,57.1112133,65.5788919),
 ('60000000-0000-4000-8000-000000000003'::uuid,57.1752299,65.5507209)
 ) z(id,y,x) ORDER BY sin(radians(y-lat)/2)^2+
 cos(radians(lat))*cos(radians(y))*sin(radians(x-lon)/2)^2,id LIMIT 1
$$;
COMMENT ON SCHEMA public IS 'sla:010';
COMMIT;
