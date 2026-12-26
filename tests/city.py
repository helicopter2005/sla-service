"""K1–K3 acceptance rehearsal. Run after load_day on an isolated city project."""
import json, os, time
from uuid import uuid4
from check import call, run, prefix, sql
from playwright.sync_api import sync_playwright, expect
from load_day import addresses

if not (prefix=='87' and os.getenv('GRAPH')=='tyumen' and os.getenv('COMPOSE_PROJECT_NAME','').startswith('slaload_city')):
    raise SystemExit('Use slaload_city on port 8700')

def geo(path,code=200,**body):
    return json.loads(call(2,'v1/'+path,expected=code,data=body))

def search(code=200):
    return json.loads(call(1,'v1/windows',data=q,expected=code))

def count():
    return sql('dispatch_db','select count(*) from orders')

geo('suggest',400,query='а')
geo('geocode',400,address='Фикстура')
geo('geocode',400,address='Республики')
assert geo('suggest',query='НетТакойУлицы999')['addresses']==[]
reply=geo('suggest',query='г. Тюмень, ул. РЕСПУБЛИКИ д. 12')
assert reply['source']=='osm' and reply['addresses'][0]==addresses[0]
points=[geo('geocode',address=a) for a in addresses]
def raw(endpoint,pts,params):
    coords=';'.join(f"{p['longitude']:.7f},{p['latitude']:.7f}" for p in pts)
    return json.loads(run('exec','-T','geo','wget','-qO-',f'http://osrm:5000/{endpoint}/v1/driving/{coords}?{params}'))

matrix=geo('matrix',points=points)
table=raw('table',points,'annotations=duration,distance')
assert all(table[k]==matrix[k] for k in ('distances','durations'))
for i in range(4):
    j=(i+1)%4
    route=geo('route',points=[points[i],points[j]])['routes'][0]
    assert route['geometry']['type']=='LineString' and len(route['geometry']['coordinates'])>2
    original=raw('route',[points[i],points[j]],'geometries=geojson&overview=full&steps=false')['routes'][0]
    assert original==route
    assert abs(route['duration']-matrix['durations'][i][j])<=0.2
    for key in ('distance','duration'):
        print(key,route[key],matrix[key+'s'][i][j])
        assert route[key]>0 and matrix[key+'s'][i][j]>0
    print(addresses[i],addresses[j],route['distance'],route['duration'])
catalog=json.loads(call(1,'v1/catalog'))
q=dict(service=catalog['services'][0]['id'],address=addresses[0],days=5)
result=search()
assert result['branch']==next(b['id'] for b in catalog['branches'] if b['name']=='Центральное отделение')
payload=dict(q,window=result['windows'][0],key=str(uuid4()),name='QA',contact='+70000000000')
before=count()
call(1,'v1/windows',data=dict(q,address='Фикстура'),expected=400)
call(1,'v1/book',data=dict(payload,address='Республики'),expected=400)
assert count()==before
geo('matrix',points=points)
try:
    run('--profile','roads','stop','-t','1','osrm')
    assert geo('geocode',address=addresses[0])==points[0]
    assert geo('suggest',query='Респ')['addresses']
    geo('matrix',503,points=points)
    search(503)
    call(1,'v1/book',expected=503,data=payload)
    assert count()==before
finally:
    run('--profile','roads','up','-d','--wait','osrm')
for attempt in range(20):
    try:
        assert search()['windows']
        break
    except AssertionError:
        if attempt==19:raise
        time.sleep(1)
print('OSRM outage and recovery OK')
with sync_playwright() as pw:
    browser=pw.chromium.launch(channel='chrome',headless=True,args=['--enable-unsafe-swiftshader'])
    for width in (390,1280):
        page=browser.new_page(viewport=dict(width=width,height=920),locale='ru-RU')
        page.set_default_timeout(12000)
        page.goto('http://127.0.0.1:8700/')
        field=page.get_by_role('combobox')
        button=page.get_by_role('button',name='Найти время',exact=True)
        expect(button).to_be_disabled()
        field.fill('респ')
        expect(page.get_by_role('option').first).to_be_visible()
        field.fill('Республики 12')
        expect(page.get_by_role('option').first).to_have_text(addresses[0])
        field.press('ArrowDown')
        field.press('Enter')
        expect(button).to_be_enabled()
        field.fill('неттакогодома999')
        expect(button).to_be_disabled()
        page.get_by_text('Дом не найден',exact=False).wait_for()
        field.fill('Республики 36')
        page.get_by_role('option',name=addresses[3],exact=True).click()
        with page.expect_response('**/roads.json') as response:
            button.click()
        assert response.value.ok
        page.locator('.times button').first.wait_for()
        marker=page.locator('.maplibregl-marker')
        marker.wait_for()
        page.wait_for_function("""() => {
            const m=document.querySelector('.maplibregl-marker').getBoundingClientRect()
            const c=document.querySelector('.maplibregl-canvas').getBoundingClientRect()
            return Math.abs(m.x+m.width/2-c.x-c.width/2)<4 && Math.abs(m.bottom-c.y-c.height/2)<6
        }""")
        assert page.evaluate('document.documentElement.scrollWidth <= innerWidth')
        assert not page.get_by_text('Карта недоступна').count()
        print('UI, address reset, keyboard and map OK',width)
        page.close()
    browser.close()
