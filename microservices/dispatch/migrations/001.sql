BEGIN;
CREATE DOMAIN order_status AS TEXT;
CREATE DOMAIN shift_status AS TEXT;
CREATE TABLE branches (
  id UUID NOT NULL,
  name VARCHAR(150) NOT NULL,
  address TEXT NOT NULL,
  latitude DOUBLE PRECISION NOT NULL,
  longitude DOUBLE PRECISION NOT NULL,
  timezone VARCHAR(100) NOT NULL,
  is_active BOOLEAN NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE couriers (
  id UUID NOT NULL,
  branch_id UUID NOT NULL REFERENCES branches(id),
  full_name VARCHAR(200) NOT NULL,
  phone VARCHAR(32) NOT NULL,
  is_active BOOLEAN NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE courier_shifts (
  id UUID NOT NULL,
  courier_id UUID NOT NULL REFERENCES couriers(id),
  branch_id UUID NOT NULL REFERENCES branches(id),
  start_at TIMESTAMPTZ NOT NULL,
  end_at TIMESTAMPTZ NOT NULL,
  preparation_minutes INTEGER NOT NULL,
  actual_start_at TIMESTAMPTZ,
  actual_end_at TIMESTAMPTZ,
  status shift_status NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE skills (
  id UUID NOT NULL,
  name VARCHAR(150) NOT NULL UNIQUE,
  description TEXT,
  PRIMARY KEY (id)
);
CREATE TABLE courier_skills (
  courier_id UUID NOT NULL REFERENCES couriers(id),
  skill_id UUID NOT NULL REFERENCES skills(id),
  PRIMARY KEY (courier_id, skill_id)
);
CREATE TABLE services (
  id UUID NOT NULL,
  name VARCHAR(150) NOT NULL UNIQUE,
  description TEXT,
  duration_minutes INTEGER NOT NULL,
  is_active BOOLEAN NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE service_required_skills (
  service_id UUID NOT NULL REFERENCES services(id),
  skill_id UUID NOT NULL REFERENCES skills(id),
  PRIMARY KEY (service_id, skill_id)
);
CREATE TABLE equipment (
  id UUID NOT NULL,
  name VARCHAR(150) NOT NULL UNIQUE,
  description TEXT,
  is_consumable BOOLEAN NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE service_equipment (
  service_id UUID NOT NULL REFERENCES services(id),
  equipment_id UUID NOT NULL REFERENCES equipment(id),
  quantity INTEGER NOT NULL,
  PRIMARY KEY (service_id, equipment_id)
);
CREATE TABLE shift_equipment (
  shift_id UUID NOT NULL REFERENCES courier_shifts(id),
  equipment_id UUID NOT NULL REFERENCES equipment(id),
  reserved_quantity INTEGER NOT NULL,
  issued_quantity INTEGER NOT NULL,
  used_quantity INTEGER NOT NULL,
  returned_quantity INTEGER NOT NULL,
  PRIMARY KEY (shift_id, equipment_id)
);
CREATE TABLE orders (
  id UUID NOT NULL,
  service_id UUID NOT NULL REFERENCES services(id),
  client_name VARCHAR(200) NOT NULL,
  client_phone VARCHAR(32) NOT NULL,
  comment TEXT,
  time_window_start TIMESTAMPTZ NOT NULL,
  time_window_end TIMESTAMPTZ NOT NULL,
  duration_minutes INTEGER NOT NULL,
  status order_status NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE order_addresses (
  order_id UUID NOT NULL REFERENCES orders(id),
  address TEXT NOT NULL,
  entrance INTEGER,
  apartment INTEGER,
  floor SMALLINT,
  latitude DOUBLE PRECISION NOT NULL,
  longitude DOUBLE PRECISION NOT NULL,
  PRIMARY KEY (order_id)
);
CREATE TABLE order_status_history (
  id BIGINT NOT NULL,
  order_id UUID NOT NULL REFERENCES orders(id),
  old_status order_status,
  new_status order_status NOT NULL,
  changed_by UUID,
  changed_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE courier_plans (
  id UUID NOT NULL,
  shift_id UUID NOT NULL UNIQUE REFERENCES courier_shifts(id),
  version INTEGER NOT NULL,
  created_at TIMESTAMPTZ NOT NULL,
  updated_at TIMESTAMPTZ NOT NULL,
  PRIMARY KEY (id)
);
CREATE TABLE plan_items (
  id UUID NOT NULL,
  plan_id UUID NOT NULL REFERENCES courier_plans(id),
  order_id UUID NOT NULL UNIQUE REFERENCES orders(id),
  sequence INTEGER NOT NULL,
  planned_start_at TIMESTAMPTZ NOT NULL,
  planned_end_at TIMESTAMPTZ NOT NULL,
  travel_seconds INTEGER NOT NULL,
  PRIMARY KEY (id)
);
COMMENT ON SCHEMA public IS 'sla:001';
COMMIT;
