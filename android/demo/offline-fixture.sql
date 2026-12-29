-- Run only in a dedicated training database. Creates a fresh active shift and a planned shift.
BEGIN;
INSERT INTO services(id,name,duration_minutes,is_active) VALUES
 ('94000000-0000-4000-8000-000000000001','Учебная диагностика',30,true),
 ('94000000-0000-4000-8000-000000000002','Учебная установка',45,true)
ON CONFLICT DO NOTHING;
INSERT INTO couriers(id,branch_id,full_name,phone,is_active,created_at,employee_id) VALUES
 ('91000000-0000-4000-8000-000000000001','2983190f-fb58-574b-b64d-e9a76336e099','Тестовый инженер','',true,now(),'00000000-0000-4000-8000-000000000003')
ON CONFLICT DO NOTHING;
INSERT INTO courier_shifts(id,courier_id,branch_id,start_at,end_at,preparation_minutes,actual_start_at,status) VALUES
 ('92000000-0000-4000-8000-000000000002','91000000-0000-4000-8000-000000000001','2983190f-fb58-574b-b64d-e9a76336e099',now()-interval '30 minutes',now()+interval '5 hours',0,now()-interval '30 minutes','active'),
 ('92000000-0000-4000-8000-000000000003','91000000-0000-4000-8000-000000000001','2983190f-fb58-574b-b64d-e9a76336e099',now()+interval '1 day',now()+interval '1 day 8 hours',0,null,'planned')
ON CONFLICT DO NOTHING;
INSERT INTO courier_plans(id,shift_id,version,created_at,updated_at) VALUES
 ('93000000-0000-4000-8000-000000000002','92000000-0000-4000-8000-000000000002',1,now(),now())
ON CONFLICT DO NOTHING;
INSERT INTO orders(id,service_id,client_name,client_phone,time_window_start,time_window_end,duration_minutes,status,created_at,updated_at,details,original_shift_id) VALUES
 ('95000000-0000-4000-8000-000000000003','94000000-0000-4000-8000-000000000001','Учебный клиент','+70000000000',now()+interval '15 minutes',now()+interval '45 minutes',30,'confirmed',now(),now(),'{"Entrance":"2","Floor":"3","Note":"Проверка офлайн-очереди"}','92000000-0000-4000-8000-000000000002'),
 ('95000000-0000-4000-8000-000000000004','94000000-0000-4000-8000-000000000002','Учебный клиент','+70000000000',now()+interval '1 hour',now()+interval '1 hour 45 minutes',45,'confirmed',now(),now(),'{}','92000000-0000-4000-8000-000000000002')
ON CONFLICT DO NOTHING;
INSERT INTO order_addresses(order_id,address,latitude,longitude) VALUES
 ('95000000-0000-4000-8000-000000000003','Учебный адрес № 3, Тюмень',57.16,65.53),
 ('95000000-0000-4000-8000-000000000004','Учебный адрес № 4, Тюмень',57.16,65.54)
ON CONFLICT DO NOTHING;
INSERT INTO plan_items(id,plan_id,order_id,sequence,planned_start_at,planned_end_at,travel_seconds)
SELECT ('96000000-0000-4000-8000-00000000000'||right(id::text,1))::uuid,'93000000-0000-4000-8000-000000000002',id,right(id::text,1)::integer-2,time_window_start,time_window_end,420
FROM orders WHERE id IN ('95000000-0000-4000-8000-000000000003','95000000-0000-4000-8000-000000000004')
ON CONFLICT (id) DO NOTHING;
INSERT INTO order_status_history(order_id,new_status,changed_at)
SELECT id,'confirmed',created_at FROM orders o
WHERE id IN ('95000000-0000-4000-8000-000000000003','95000000-0000-4000-8000-000000000004') AND NOT EXISTS (SELECT FROM order_status_history h WHERE h.order_id=o.id);
COMMIT;
