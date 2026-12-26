"""Run against an empty, isolated city project on 8900 after auth seed."""
from check import call,sql,password,prefix
from playwright.sync_api import sync_playwright,expect
from datetime import datetime,timezone,timedelta
from uuid import uuid4
import os,json

if not os.environ.get('COMPOSE_PROJECT_NAME','').startswith('sla_roles_ui') or prefix!='89':
    raise SystemExit('Use sla_roles_ui and PORT_PREFIX=89')

def resources():
    return json.loads(call(1,'v1/resources','dispatcher'))
def btn(p,label):
    return p.get_by_role('button',name=label,exact=True)
def save(p):
    btn(p,'Сохранить').click()
    expect(p.get_by_role('dialog')).to_have_count(0,timeout=9000)
    p.get_by_text('Изменения сохранены').wait_for()

data=resources()
r=data['resources']
assert {b['name'] for b in data['branches']}=={'Центральное отделение','Восточное отделение','Заречное отделение'}
assert {e['name']:e['is_consumable'] for e in r['equipment']}=={'Роутер':True,'Коннектор RJ-45':True,'Перфоратор':False,'Тестер сети':False}
assert len(r['skills'])==4
print('Seeds OK')
branch=next(b['id'] for b in data['branches'] if b['name']=='Центральное отделение')
for path,body,role in [('create',dict(kind='shift'),'admin'),('edit',dict(kind='shift',id=branch,changes=dict(minutes=1)),'admin'),('issue',{},'admin'),('assign',{},'admin'),('release',{},'admin'),('create',dict(kind='skill',name='Denied'),'dispatcher'),('edit',dict(kind='branch',id=branch,changes=dict(name='Denied')),'dispatcher')]:
    call(1,'v1/'+path,role,403,body)
tomorrow=(datetime.now(timezone(timedelta(hours=5)))+timedelta(days=1)).date().isoformat()
with sync_playwright() as pw:
    browser=pw.chromium.launch(channel='chrome',headless=True)
    def login(role):
        p=browser.new_page(locale='ru-RU')
        p.set_default_timeout(10000)
        p.goto('http://127.0.0.1:8900/'+role)
        p.get_by_label('Пароль').fill(password)
        btn(p,'Войти').click()
        p.get_by_label('Отделение').select_option(branch)
        return p
    a=login('admin')
    expect(btn(a,'Смены')).to_have_count(0)
    expect(btn(a,'Назначения')).to_have_count(0)
    expect(btn(a,'Склад')).to_have_count(0)
    btn(a,'Отделения').click()
    btn(a,'Добавить').click()
    a.get_by_role('combobox',name='Адрес отделения в Тюмени').fill('Республики 12')
    a.get_by_role('option',name='улица Республики, 12',exact=True).click()
    expect(a.get_by_role('dialog').get_by_label('Широта')).to_have_count(0)
    btn(a,'Назад').click()
    for tab,name in [('Инженеры','Тестов'),('Услуги','Тест монтажа')]:
        btn(a,tab).click()
        if not a.locator('.resource').count():
            btn(a,'Добавить').click()
            a.get_by_label('Название или имя').fill(name)
            a.get_by_label('Монтаж оборудования').check()
            save(a)
        btn(a,'Изменить').click()
        expect(a.get_by_label('Монтаж оборудования')).to_be_checked()
        a.get_by_label('Настройка интернета').check()
        if tab=='Услуги':
            for item,n in [('Роутер','1'),('Коннектор RJ-45','3')]:
                a.get_by_role('checkbox',name=item).check()
                a.get_by_label('Количество '+item).fill(n)
        save(a)
        btn(a,'Изменить').click()
        expect(a.get_by_label('Настройка интернета')).to_be_checked()
        if tab=='Услуги':
            expect(a.get_by_label('Количество Коннектор RJ-45')).to_have_value('3')
            expect(a.get_by_label('Количество Роутер')).to_have_value('1')
        btn(a,'Назад').click()
    print('Edit multiple skills and supplies OK')
    d=login('dispatcher')
    btn(d,'Склад').click()
    expect(d.get_by_role('columnheader',name='На складе')).to_be_visible()
    expect(d.get_by_role('columnheader',name='На руках')).to_be_visible()
    for item in ['Роутер','Коннектор RJ-45']:
        d.get_by_label("Позиция",exact=True).select_option(next(e["id"] for e in r["equipment"] if e["name"]==item))
        d.get_by_label("Количество",exact=True).fill("10")
        with d.expect_response("**/v1/warehouse") as response:
            btn(d,"Провести").click()
        assert response.value.ok
    btn(d,"План смен").click()
    d.get_by_label('Дата смены').fill(tomorrow)
    btn(d,'Смены').click()
    btn(d,'Добавить').wait_for()
    def shift(start,end,ok):
        btn(d,'Добавить').click()
        d.get_by_label('Начало',exact=True).fill(start)
        d.get_by_label('Конец',exact=True).fill(end)
        if ok:
            for item in ['Роутер','Коннектор RJ-45']:
                d.get_by_role('checkbox',name=item).check()
                d.get_by_label('Количество '+item).fill('5')
            save(d)
        else:
            btn(d,'Сохранить').click()
            d.get_by_text('уже занят',exact=False).wait_for()
            btn(d,'Назад').click()
    if not d.locator('.resource').count():shift('09:00','13:00',True)
    for start,end in [('09:00','13:00'),('10:00','11:00'),('08:00','14:00'),('12:00','14:00')]:
        shift(start,end,False)
    if d.locator('.resource').count()==1:shift('13:00','18:00',True)
    expect(d.locator('.resource')).to_have_count(2)
    btn(d.locator('.resource').filter(has_text='13:00 – 18:00'),'Изменить').click()
    d.get_by_label('Начало',exact=True).fill('12:59')
    btn(d,'Сохранить').click()
    d.get_by_text('уже занят',exact=False).wait_for()
    btn(d,'Назад').click()
    data=resources()
    shifts=data['resources']['shifts']
    assert len(shifts)==2
    s=max(shifts,key=lambda x:x['start_at'])
    call(1,'v1/edit','dispatcher',409,dict(id=s['id'],kind='shift',changes=dict(start=tomorrow+'T12:59:00+05:00')))
    call(1,'v1/create','dispatcher',409,dict(kind='shift',branch=branch,engineer=s['courier_id'],start=s['start_at'],end=s['end_at']))
    print('Overlaps rejected on create/edit, adjacent shifts accepted')
    c=browser.new_page(viewport=dict(width=390,height=900))
    c.set_default_timeout(10000)
    c.goto('http://127.0.0.1:8900/')
    c.get_by_role('combobox').fill('Республики 12')
    c.get_by_role('option',name='улица Республики, 12',exact=True).click()
    with c.expect_response('**/v1/windows') as result:
        btn(c,'Найти время').click()
    c.locator('.times button').first.click()
    btn(c,'Продолжить').click()
    payload=dict(key=str(uuid4()),window=result.value.json()['windows'][0],days=5,address='улица Республики, 12',service=data['services'][0]['id'],name='Иван',contact='+79991234567')
    submit=btn(c,'Подтвердить запись')
    for key,bad in [('contact','+799912345678'),('contact','12345'),('contact','+7999abcdefgh'),('contact','+7999999999999999999999999999'),('name','   '),('name','123')]:
        fields={**payload,key:bad}
        c.get_by_label('Имя',exact=True).fill(fields['name'])
        c.get_by_label('Телефон',exact=True).fill(fields['contact'])
        expect(submit).to_be_disabled()
        call(1,'v1/book',expected=400,data=fields)
    assert sql('dispatch_db','select count(*) from orders')=='0'
    c.get_by_label('Имя',exact=True).fill('Анна-Мария')
    c.get_by_label('Телефон',exact=True).fill('+7 (999) 123-45-67')
    submit.click()
    c.locator('code').wait_for()
    print('Name and phone validation OK')
    btn(d,'Назначения').click()
    btn(d,'Назначить').click()
    btn(d,'Снять закрепление').click()
    expect(btn(d,'Снять закрепление')).to_have_count(0,timeout=9000)
    print('Dispatcher manual pin and release OK')
    btn(d,'Смены').click()
    start=datetime.now(timezone(timedelta(hours=5)))-timedelta(minutes=10)
    d.get_by_label('Дата смены').fill(start.date().isoformat())
    btn(d,'Добавить').click()
    d.get_by_label('Начало',exact=True).fill(start.strftime('%H:%M'))
    d.get_by_label('Дата окончания',exact=True).fill((start+timedelta(hours=2)).date().isoformat())
    d.get_by_label('Конец',exact=True).fill((start+timedelta(hours=2)).strftime('%H:%M'))
    d.get_by_role('checkbox',name='Роутер').check()
    d.get_by_label('Количество Роутер').fill('2')
    save(d)
    btn(d,'Выдать комплект').click()
    btn(d,'Выдать').click()
    d.get_by_text('На смене',exact=True).wait_for()
    assert sql('dispatch_db','select sum(issued_quantity) from shift_equipment')=='2'
    expect(d.get_by_role('columnheader',name='Выдано').first).to_be_visible()
    print('Dispatcher issue OK')
    browser.close()
