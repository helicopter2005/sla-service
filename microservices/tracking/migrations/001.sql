BEGIN;
CREATE TABLE courier_locations (
  courier_id UUID NOT NULL,
  shift_id UUID NOT NULL,
  latitude DOUBLE PRECISION NOT NULL,
  longitude DOUBLE PRECISION NOT NULL,
  accuracy_meters REAL,
  recorded_at TIMESTAMPTZ NOT NULL,
  received_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (courier_id)
);
CREATE TABLE courier_location_history (
  id BIGINT NOT NULL,
  courier_id UUID NOT NULL,
  shift_id UUID NOT NULL,
  latitude DOUBLE PRECISION NOT NULL,
  longitude DOUBLE PRECISION NOT NULL,
  accuracy_meters REAL,
  recorded_at TIMESTAMPTZ NOT NULL,
  received_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE tracking_sessions (
  id UUID NOT NULL,
  order_id UUID NOT NULL,
  courier_id UUID NOT NULL,
  shift_id UUID NOT NULL,
  started_at TIMESTAMPTZ NOT NULL,
  ended_at TIMESTAMPTZ,
  PRIMARY KEY (id)
);
CREATE TABLE tracking_access_tokens (
  id UUID NOT NULL,
  order_id UUID NOT NULL,
  token_hash TEXT NOT NULL UNIQUE,
  created_at TIMESTAMPTZ NOT NULL,
  expires_at TIMESTAMPTZ NOT NULL,
  revoked_at TIMESTAMPTZ,
  PRIMARY KEY (id)
);
CREATE TABLE processed_events (
  event_id UUID NOT NULL,
  processed_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (event_id)
);
COMMENT ON SCHEMA public IS 'sla:001';
COMMIT;
