BEGIN;
CREATE TABLE scheduling_policy(
 singleton boolean PRIMARY KEY DEFAULT true CHECK(singleton),
 factor numeric NOT NULL CHECK(factor BETWEEN 1 AND 5),
 horizon integer NOT NULL CHECK(horizon BETWEEN 1 AND 14),
 step integer NOT NULL CHECK(step IN (10,15,20,30,60)),
 preparation integer NOT NULL CHECK(preparation BETWEEN 0 AND 240),
 target integer NOT NULL CHECK(target BETWEEN 1 AND 100));
INSERT INTO scheduling_policy VALUES(true,1.8,5,30,30,95);
ALTER TABLE orders ADD COLUMN access_code uuid NOT NULL DEFAULT gen_random_uuid(), ADD COLUMN details jsonb NOT NULL DEFAULT '{}';
CREATE TABLE inventory(
 branch_id uuid REFERENCES branches, equipment_id uuid REFERENCES equipment,
 quantity int NOT NULL CHECK(quantity>=0),PRIMARY KEY(branch_id,equipment_id));
CREATE TABLE movements(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, branch_id uuid REFERENCES branches,
 equipment_id uuid REFERENCES equipment,shift_id uuid REFERENCES courier_shifts,delta int NOT NULL,
 reason text NOT NULL,actor uuid,at timestamptz NOT NULL DEFAULT now());
CREATE TABLE activity(
 id bigint GENERATED ALWAYS AS IDENTITY PRIMARY KEY, actor uuid,entity text NOT NULL,
 subject text NOT NULL,action text NOT NULL,at timestamptz NOT NULL DEFAULT now());
CREATE INDEX activity_subject ON activity(subject,at);
CREATE FUNCTION record_activity() RETURNS trigger LANGUAGE plpgsql AS $$
DECLARE label text:=TG_OP; ref text; who uuid:=nullif(current_setting('sla.actor',true),'')::uuid;
BEGIN
 IF TG_TABLE_NAME='plan_items' THEN
   ref:=new.order_id::text;
   IF TG_OP='UPDATE' AND (new.plan_id,new.manual,new.planned_start_at) IS NOT DISTINCT FROM (old.plan_id,old.manual,old.planned_start_at) THEN RETURN new; END IF;
   SELECT CASE WHEN new.manual THEN 'Закрепление' ELSE 'Назначение' END||' · '||c.full_name||' · '||to_char(new.planned_start_at AT TIME ZONE 'Asia/Yekaterinburg','DD.MM.YYYY HH24:MI')
    INTO label FROM courier_plans p JOIN courier_shifts s ON s.id=p.shift_id JOIN couriers c ON c.id=s.courier_id WHERE p.id=new.plan_id;
 ELSIF TG_TABLE_NAME='scheduling_policy' THEN ref:='policy';
 ELSE ref:=new.id::text;
 END IF;
 INSERT INTO activity(actor,entity,subject,action) VALUES(who,TG_TABLE_NAME,ref,label);
 RETURN new;
END $$;
DO $$ DECLARE t text; BEGIN
 FOREACH t IN ARRAY ARRAY['branches','couriers','courier_shifts','services','skills','equipment','orders','plan_items','scheduling_policy'] LOOP
 EXECUTE format('CREATE TRIGGER audit_change AFTER INSERT OR UPDATE ON %I FOR EACH ROW EXECUTE FUNCTION record_activity()',t);
 END LOOP;
END $$;
COMMENT ON SCHEMA public IS 'sla:009';
COMMIT;
