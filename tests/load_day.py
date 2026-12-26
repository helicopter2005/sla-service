"""Run in a fresh slaload Compose project after auth seed."""
from check import call, sql, prefix, run
from datetime import datetime, timedelta, timezone
from concurrent.futures import ThreadPoolExecutor
from uuid import uuid4
import json, os, sys, time, math

assert os.getenv('COMPOSE_PROJECT_NAME','').split('_')[0]=='slaload' and prefix=='87'
addresses=['улица Республики, 12','улица Ленина, 10','улица Республики, 24','улица Республики, 36'] if os.getenv('GRAPH')=='tyumen' else ['Фикстура']
def db(q):
    return sql('dispatch_db',q)

def create(kind,**values):
    return json.loads(call(1,'v1/create','dispatcher' if kind=='shift' else 'admin',data=dict(kind=kind,**values)))['id']

def populate():
    assert db("select count(*) from courier_shifts")=='0','Use a fresh project'
    branch='2983190f-fb58-574b-b64d-e9a76336e099' if os.getenv('GRAPH')=='tyumen' else create('branch',name='Load',address='Test',latitude=57.1522,longitude=65.5272)
    skill=create('skill',name='Load')
    item=create('equipment',name='Load',consumable=True)
    call(1,'v1/warehouse','dispatcher',data=dict(branch=branch,action='adjust',equipment=item,delta=240))
    service=create('service',name='Load',minutes=30,skills=[skill],equipment={item:1})
    day=(datetime.now(timezone(timedelta(hours=5)))+timedelta(days=1)).replace(hour=9,minute=0,second=0,microsecond=0)
    for n in range(30):
        engineer=create('engineer',name=f'Engineer {n+1:02}',branch=branch,skills=[skill])
        create('shift',branch=branch,engineer=engineer,start=day.isoformat(),end=(day+timedelta(hours=9)).isoformat(),minutes=15,equipment={item:8})
    def book(i):
        window=day+timedelta(hours=1+2*(i//30))
        body=dict(service=service,days=5,address=addresses[i%len(addresses)],window=window.isoformat(),name='Test',contact='+70000000000',key=str(uuid4()))
        return json.loads(call(1,'v1/book',data=body))['order']
    start=time.monotonic()
    with ThreadPoolExecutor(2) as pool:
        ids=[]
        for i in range(0,120,20):
            ids.extend(pool.map(book,[i,i+1]))
            ids.extend(book(j) for j in range(i+2,i+20))
    print('booking seconds',time.monotonic()-start)
    assert len(set(ids))==120
    assert db("""select count(*),sum(n),min(n),max(n) from
    (select plan_id,count(*) n from plan_items group by plan_id) t""")=='30|120|4|4'
    assert db('select sum(reserved_quantity) from shift_equipment')=='120'
    date=day.date().isoformat()
    report=json.loads(call(1,'v1/reports','dispatcher',data=dict(branch=branch,**{'from':date,'to':date})))
    assert report['total']==report['pending']==120 and report['sla'] is None
    assert len(report['engineers'])==30 and all(e['jobs']==4 and e['available']==31500 for e in report['engineers'])
    print(report['engineers'][0],date)

def benchmark():
    from playwright.sync_api import sync_playwright
    assert db("select count(*) from orders where status='confirmed' and time_window_start>now()")=='120'
    samples={'cold':[], 'warm':[]}
    errors=[]
    with sync_playwright() as pw:
        browser=pw.chromium.launch(channel='chrome',headless=True,args=['--enable-unsafe-swiftshader'])
        print('Chrome',browser.version)
        for trial in range(3):
            run('--profile','roads','restart','-t','1','geo','dispatch','osrm')
            run('--profile','roads','up','-d','--wait','web','osrm')
            time.sleep(2)
            page=browser.new_page(locale='ru-RU')
            page.set_default_timeout(12000)
            for n in range(11):
                group='warm' if n else 'cold'
                page.goto('http://127.0.0.1:8700/')
                page.locator('.option').filter(has_text='Load').click()
                address=addresses[(n+trial)%len(addresses)]
                page.get_by_role('combobox').fill(address)
                page.get_by_role('option',name=address,exact=True).click()
                button=page.get_by_role('button',name='Найти время',exact=True)
                button.wait_for()
                start=time.perf_counter()
                try:
                    with page.expect_response('**/v1/windows') as response:
                        button.click()
                    page.locator('.times button').first.wait_for()
                    page.evaluate('() => new Promise(ok=>requestAnimationFrame(()=>requestAnimationFrame(()=>ok(true))))')
                    ms=round((time.perf_counter()-start)*1000,2)
                    assert response.value.ok and response.value.json()['windows']
                    samples[group].append(ms)
                except Exception as exc:
                    errors.append((trial,n,str(exc)[:100]))
            page.close()
        browser.close()
    print(samples,'errors',errors)
    for group,values in samples.items():
        ordered=sorted(values)
        if ordered:
            print(group,len(values),[ordered[math.ceil(p*len(values))-1] for p in (.5,.95,.99,1)],'over5',sum(x>5000 for x in values))
    assert not errors and max(samples['cold']+samples['warm'])<=5000

if __name__=='__main__':
    if 'bench' not in sys.argv:
        populate()
    benchmark()
