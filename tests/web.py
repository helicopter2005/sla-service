"""Local Chrome smoke test. Use a disposable slawebtest project."""
import os
from pathlib import Path
from playwright.sync_api import sync_playwright,expect
from check import password,prefix
assert (os.environ.get('COMPOSE_PROJECT_NAME'),prefix) in [('slawebtest','84'),('slawebtestgps','85'),('slawebtestfinal','86')]
url=f'http://127.0.0.1:{prefix}00'
Path('bin').mkdir(exist_ok=True)
with sync_playwright() as pw:
 browser=pw.chromium.launch(channel='chrome',headless=True,args=['--enable-unsafe-swiftshader'])
 errors=[]
 def page(width):
  p=browser.new_page(viewport=dict(width=width,height=950),locale='ru-RU')
  p.set_default_timeout(12000)
  p.on('pageerror',lambda e: errors.append(str(e)))
  return p
 client=page(390)
 desk=page(1280)
 def button(p,t):p.get_by_role('button',name=t,exact=True).click()
 def enter(p):
  p.goto(url)
  p.locator('.option').first.wait_for()
  assert not p.get_by_label('Отделение').count()
  p.screenshot(path=f"bin/start{p.viewport_size['width']}.png",full_page=True)
  assert p.evaluate('document.documentElement.scrollWidth <= innerWidth')
  p.get_by_role('combobox').fill('Фи')
  p.get_by_role('option',name='Фикстура',exact=True).click()
  with p.expect_response('**/v1/windows') as response:button(p,'Найти время')
  window=response.value.json()['windows'][0]
  p.locator('.times button').first.click()
  button(p,'Продолжить')
  p.get_by_label('Имя').fill('Тест')
  p.get_by_label('Телефон').fill('+70000000000')
  return window
 slot=enter(client)
 assert slot==enter(desk)
 button(client,'Подтвердить запись')
 client.get_by_text('Заявка оформлена').wait_for()
 order=client.locator('code').inner_text()
 print('Mobile booking OK')
 button(desk,'Подтвердить запись')
 desk.get_by_text('Это время уже занято.',exact=False).wait_for()
 desk.locator('.times button').first.click()
 button(desk,'Продолжить')
 expect(desk.get_by_label('Телефон')).to_have_value('+7 (000) 000-00-00')
 print('Conflict and contact preservation OK')
 desk.goto(url+'/dispatcher')
 desk.get_by_label('Пароль').fill(password)
 button(desk,'Войти')
 from datetime import datetime,timezone,timedelta
 date=datetime.fromisoformat(slot).astimezone(timezone(timedelta(hours=5))).date().isoformat()
 desk.get_by_label('Отделение').select_option(label='Центральное отделение')
 desk.get_by_label('Дата смены').fill(date)
 job=desk.locator('.job').filter(has_text=order)
 job.wait_for()
 admin=page(1280)
 admin.goto(url+'/admin')
 admin.get_by_label('Пароль').fill(password)
 button(admin,'Войти')
 button(desk,'Назначения')
 entry=desk.locator('.job').filter(has_text=order[:8])
 button(entry,'Назначить')
 expect(entry).to_contain_text('Закреплено')
 button(entry,'Снять закрепление')
 expect(entry).not_to_contain_text('Закреплено')
 button(desk,'План смен')
 button(admin,'Услуги')
 expect(admin.locator('.resource')).to_have_count(3)
 print('Administrator login, assignment, unpin and services OK')
 desk.screenshot(path='bin/desk.png',full_page=True)
 button(desk,'Оптимизировать')
 desk.get_by_text('План рассчитан.',exact=False).wait_for()
 button(job,'Отменить')
 button(desk,'Подтвердить')
 desk.get_by_text('Заявка отменена.',exact=False).wait_for()
 expect(job).to_have_count(0)
 print('Dispatcher assignment, optimization and cancellation OK')
 # On this disposable project, create an active shift fixture through the issue API.
 from check import call,sql
 import json,uuid
 def api(path,body,role=''):
  return json.loads(call(1,'v1/'+path,role,data=body))
 def db(q):return sql('dispatch_db',q)
 engineer=api('plan',{},'engineer')['shifts']
 own=next(s for s in engineer if s['status']=='planned' and not s['orders'] and datetime.fromisoformat(s['end'])>datetime.now(timezone.utc))
 sid=own['shift']
 prev=db(f"select start_at from courier_shifts where id='{sid}'")
 try:
  db(f"update courier_shifts set start_at=now()-interval '1 hour' where id='{sid}'")
  api('issue',dict(shift=sid,quantities={}),'dispatcher')
  catalog=api('catalog',{})
  q=dict(branch=catalog['branches'][0]['id'],service=catalog['services'][0]['id'],days=5,address='Фикстура')
  slot=api('windows',q)['windows'][0]
  new=api('book',dict(q,window=slot,key=str(uuid.uuid4()),name='Demo',contact='+70000000000'))
  plan=next(s for s in api('plan',{},'engineer')['shifts'] if s['shift']==sid)
  assert any(j['order']==new['order'] for j in plan['orders'])
  dt=datetime.fromisoformat(plan['start']).astimezone(timezone(timedelta(hours=5))).date().isoformat()
  if dt==date:button(desk,'Обновить')
  else:desk.get_by_label('Дата смены').fill(dt)
  card=desk.locator('.job').filter(has_text=new['order'])
  card.locator('summary').click()
  button(card,'Новая ссылка')
  link=card.get_by_label('Ссылка на поездку').input_value()
  public=page(390)
  public.goto(link)
  public.get_by_text('Инженер ещё не выехал').wait_for()
  for state in ['en_route','arrived']:
   if state=='arrived':
    call(3,'v1/gps','engineer',200,dict(shift=sid,eventId=str(uuid.uuid4()),recordedAt=datetime.now(timezone.utc).isoformat(),latitude=57.16,longitude=65.53))
    button(public,'Обновить')
    public.get_by_text('Инженер в пути').wait_for()
    public.get_by_text('57.16000, 65.53000').wait_for()
   api('status',dict(eventId=str(uuid.uuid4()),shift=sid,order=new['order'],status=state,version=plan['version'],recordedAt=datetime.now(timezone.utc).isoformat()),'engineer')
  button(desk,'Обновить')
  button(public,'Обновить')
  public.get_by_text('Доступ к поездке закрыт').wait_for()
  assert not public.locator('.maplibregl-marker').count()
  assert '57.16000' not in public.locator('body').inner_text()
  print('Private tracking pending, live, marker cleared on arrival OK')
  arrived=desk.locator('.job').filter(has_text=new['order'])
  expect(arrived).to_contain_text('Прибыл в')
  expect(arrived).to_contain_text('На месте')
  expect(arrived.get_by_role('button',name='Отменить')).to_have_count(0)
  print('K4 actual arrival displayed on dispatcher screen OK')
 finally:
  db(f"update courier_shifts set start_at='{prev}',status='closed',actual_end_at=now() where id='{sid}'")
 assert not errors,errors
 browser.close()
