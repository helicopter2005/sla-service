BEGIN;
CREATE TABLE users(id UUID PRIMARY KEY, login TEXT UNIQUE NOT NULL, password_hash TEXT NOT NULL, role TEXT NOT NULL CHECK(role IN ('admin','dispatcher','engineer')), is_active BOOLEAN NOT NULL);
COMMENT ON SCHEMA public IS 'sla:001';
COMMIT;
