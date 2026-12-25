BEGIN;
CREATE TABLE geocode_cache (
  id UUID NOT NULL,
  normalized_address TEXT NOT NULL,
  provider VARCHAR(50) NOT NULL,
  latitude DOUBLE PRECISION NOT NULL,
  longitude DOUBLE PRECISION NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE travel_time_cache (
  id UUID NOT NULL,
  origin_cell_id VARCHAR(32) NOT NULL,
  destination_cell_id VARCHAR(32) NOT NULL,
  departure_time_bucket TIME NOT NULL,
  day_of_week SMALLINT NOT NULL,
  timezone VARCHAR(100) NOT NULL,
  transport_mode VARCHAR(30) NOT NULL,
  provider VARCHAR(50) NOT NULL,
  duration_seconds INTEGER NOT NULL,
  distance_meters INTEGER NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id)
);
COMMENT ON SCHEMA public IS 'sla:001';
COMMIT;
