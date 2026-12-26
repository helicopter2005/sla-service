"""Known-answer test. Only synthetic history, in the isolated load database."""
from check import call,sql,prefix
import json,os
from uuid import uuid4

assert os.getenv('COMPOSE_PROJECT_NAME','').split('_')[0]=='slaload' and prefix=='87'
branch,service=sql('dispatch_db',"select b.id,s.id from branches b,services s where b.id=(select branch_id from couriers where full_name='Engineer 01' limit 1) and s.name='Load'").split('|')
def report(day,role='dispatcher',expected=200,end=None):
    raw=call(1,'v1/reports',role,expected,{'branch':branch,'from':day,'to':end or day})
    if expected==200:
        return json.loads(raw)

day='2020-01-02'
report(day,'engineer',403)
report(day,'',401)
report(day,end='2020-01-01',expected=400)
report(day,end='2021-01-02',expected=400)
empty=report('2019-12-31')
assert empty['total']==0 and empty['sla'] is None and empty['deviation'] is None and not empty['engineers']
if not report(day)['total']:
    shift,idle,plan=[str(uuid4()) for _ in range(3)]
    sql('dispatch_db',f"""
    BEGIN;
    SET LOCAL TIME ZONE 'Asia/Yekaterinburg';
    INSERT INTO courier_shifts(id,courier_id,branch_id,start_at,end_at,preparation_minutes,status)
    SELECT CASE WHEN full_name='Engineer 01' THEN '{shift}'::uuid ELSE '{idle}'::uuid END,
    id,branch_id,'{day} 09:00','{day} 18:00',30,'planned' FROM couriers
    WHERE branch_id='{branch}' AND full_name IN ('Engineer 01','Engineer 02');
    INSERT INTO courier_plans VALUES('{plan}','{shift}',1,now(),now());
    CREATE TEMP TABLE fixture AS SELECT gen_random_uuid() id,n,'{day} 10:00'::timestamptz+n*interval '1 hour' t,
    (ARRAY[-5,0,30,40,NULL,NULL])[n+1] delta FROM generate_series(0,5) n;
    INSERT INTO orders(id,service_id,client_name,client_phone,time_window_start,time_window_end,duration_minutes,status,created_at,updated_at,original_shift_id,corrected)
    SELECT id,'{service}','Test','000',t,t+interval '30 minutes',30,
    CASE WHEN n=5 THEN 'cancelled' WHEN n=4 THEN 'confirmed' ELSE 'completed' END,t,t,'{shift}',n=2 FROM fixture;
    INSERT INTO plan_items SELECT gen_random_uuid(),'{plan}',id,n+1,t,t+interval '30 minutes',300 FROM fixture WHERE n<5;
    INSERT INTO order_status_history(order_id,new_status,changed_at)
    SELECT id,status,t+(delta+offset_min)*interval '1 minute' FROM fixture
    CROSS JOIN (VALUES('arrived',0),('in_progress',1),('completed',21)) e(status,offset_min) WHERE delta IS NOT NULL;
    COMMIT;""")
r=report(day)
assert {k:v for k,v in r.items() if k!='engineers'}==dict(total=6,cancelled=1,corrected=1,completed=4,early=1,late=1,onTime=2,missing=1,pending=0,sla=50,deviation=18.75),r
a,b=r['engineers']
assert (a['jobs'],a['available'],a['planned'],a['actual'],a['measured'],a['utilization'])==(5,30600,10500,4800,4,34.3),a
assert b['jobs']==b['utilization']==0 and b['actual'] is None
print('US12 OK',r)

from check import password
from playwright.sync_api import sync_playwright,expect
with sync_playwright() as pw:
    browser=pw.chromium.launch(channel='chrome',headless=True)
    for width in (390,1280):
        page=browser.new_page(viewport=dict(width=width,height=920))
        page.set_default_timeout(7000)
        page.goto('http://127.0.0.1:8700/dispatcher')
        page.get_by_label('Пароль').fill(password)
        page.get_by_role('button',name='Войти',exact=True).click()
        page.get_by_label('Отделение').select_option(branch)
        page.get_by_label('Дата смены').fill(day)
        page.locator('.report summary').click()
        page.get_by_role('button',name='Сформировать').click()
        expect(page.locator('.metrics strong').first).to_have_text('50%')
        expect(page.locator('.roster tbody tr')).to_have_count(2)
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth'),width
        print('report UI OK',width)
        page.close()
    browser.close()
