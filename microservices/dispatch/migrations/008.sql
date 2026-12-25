BEGIN;
-- Keep the existing demo branch identity and its shifts.
UPDATE branches SET name='Центральное отделение'
WHERE id='2983190f-fb58-574b-b64d-e9a76336e099' AND name='Тюмень · Центральное'
AND NOT EXISTS (SELECT FROM branches WHERE name='Центральное отделение');
INSERT INTO branches(id,name,address,latitude,longitude,timezone,is_active)
SELECT id::uuid,label,addr,lat,lon,'Asia/Yekaterinburg',true FROM (VALUES
 ('2983190f-fb58-574b-b64d-e9a76336e099','Центральное отделение','Тюмень, центр',57.1522,65.5272),
 ('60000000-0000-4000-8000-000000000002','Восточное отделение','Широтная улица, 100',57.1112133,65.5788919),
 ('60000000-0000-4000-8000-000000000003','Заречное отделение','улица Газовиков, 20',57.1752299,65.5507209)
) b(id,label,addr,lat,lon) WHERE NOT EXISTS(SELECT FROM branches WHERE name=b.label) ON CONFLICT DO NOTHING;
INSERT INTO skills(id,name) SELECT gen_random_uuid(),label FROM (VALUES
 ('Монтаж оборудования'),('Настройка интернета'),('Диагностика сети'),('Работа с оптоволокном')) v(label) ON CONFLICT DO NOTHING;
INSERT INTO equipment(id,name,is_consumable) SELECT gen_random_uuid(),label,consumable FROM (VALUES
 ('Роутер',true),('Коннектор RJ-45',true),('Перфоратор',false),('Тестер сети',false)) v(label,consumable) ON CONFLICT DO NOTHING;
COMMENT ON SCHEMA public IS 'sla:008';
COMMIT;
