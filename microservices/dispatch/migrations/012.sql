BEGIN;
CREATE FUNCTION tyumen_zone_sites()
RETURNS TABLE(id uuid, latitude double precision, longitude double precision)
LANGUAGE sql IMMUTABLE AS $$
 SELECT * FROM (VALUES
 ('2983190f-fb58-574b-b64d-e9a76336e099'::uuid,57.1522::double precision,65.5272::double precision),
 ('60000000-0000-4000-8000-000000000002'::uuid,57.1112133,65.5788919),
 ('60000000-0000-4000-8000-000000000003'::uuid,57.1752299,65.5507209)
 ) sites(id,latitude,longitude)
$$;
CREATE OR REPLACE FUNCTION tyumen_zone(lat double precision,lon double precision)
RETURNS uuid LANGUAGE sql IMMUTABLE AS $$
 SELECT id FROM tyumen_zone_sites()
 ORDER BY sin(radians(latitude-lat)/2)^2+
 cos(radians(lat))*cos(radians(latitude))*sin(radians(longitude-lon)/2)^2,id LIMIT 1
$$;
COMMENT ON SCHEMA public IS 'sla:012';
COMMIT;
