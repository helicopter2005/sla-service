import json
from pathlib import Path
spec={'openapi':'3.0.3','info':{'title':'SLA Service • Keycloak','version':'1.0.0'},'components':{'securitySchemes':{'employee':{'type':'http','scheme':'bearer','bearerFormat':'JWT'}}},'paths':{}, 'servers':[{'url':'/','description':'Текущий стенд SLA'}]}
def schema(v):
 if isinstance(v,dict):return dict(type='object',properties={k:schema(a) for k,a in v.items()},required=list(v))
 if isinstance(v,list):return dict(type='array',items=schema(v[0]))
 return dict(type='boolean' if isinstance(v,bool) else 'number' if isinstance(v,(float,int)) else 'string')
def content(v):return {'application/json':{'schema':schema(v),'example':v}}
sections=['','Заявки и диспетчеризация','Маршруты OSRM','Адреса Тюмени','План и статусы инженера','GPS инженера','Ссылки на поездку','Авторизация']
def op(k,n,path,req,res,role=''):
 responses={str(i):{'description':s,'content':content({'error':s})} for i,s in [(400,'Bad Request'),(401,'Unauthorized'),(403,'Forbidden'),(409,'Conflict'),(503,'Service Unavailable')]}
 if res:responses['200']={'description':'Успешный ответ','content':content(res)}
 obj={'tags':[sections[k]],'operationId':path,'x-port':n,'x-role':role,'security':[{'employee':[]}] if role else [],'description':f'Права {role or "публичный вызов"}. Владелец данных {["","Dispatch","Geo","Tracking","Auth"][n]}. Идентификаторы заявок выдаёт Dispatch, eventId создаёт Android. Время RFC3339, расстояния в метрах, длительности в секундах. Повтор чтения допустим. Для записи сохранять тот же ключ события.','responses':responses}
 if req:obj['requestBody']={'required':True,'content':content(req)}
 spec['paths']['/v1/'+path]={'post':obj}
t='2027-01-11T09:00:00+05:00'
p=dict(latitude=57.1522,longitude=65.5272)
q=dict(points=[p,dict(latitude=57.16,longitude=65.53)])
event=dict(eventId='00000000-0000-4000-8000-000000000001',recordedAt=t)
key='10000000-0000-4000-8000-000000000001'
query=dict(service=key,address='Фикстура',days=5)
op(1,1,'windows',query,dict(windows=[t],branch=key))
op(1,1,'book',dict(**query,key=key,window=t,name='Тест',contact='+70000000000'),dict(order=key,status='confirmed',window=t))
for action in ('windows','book'):
 item=spec['paths']['/v1/'+action]['post']
 item['description']='Dispatch. Публичный вызов. UUID услуги из catalog. Отделение определяет сервер по адресу. Выберите точную строку из suggest. В тестовом режиме доступны Фикстура, Фикстура 2 и Фикстура 3. Начала визитов RFC3339. Поиск повторяемый, бронь повторять с тем же ключом и содержимым. При конфликте окна 409 с массивом windows.'
 props=item['requestBody']['content']['application/json']['schema']['properties']
 props['days']=dict(type='integer',minimum=1,maximum=5)
 if action=='book':
  props['key']=dict(type='string',minLength=16,maxLength=128)
  item['responses']['409']['content']['application/json']['schema']['properties']['windows']=schema([t])
op(2,2,'route',q,dict(routes=[dict(duration=60,distance=500,legs=[dict(duration=60,distance=500)],geometry=dict(type='LineString',coordinates=[[65.5272,57.1522],[65.53,57.16]]))]))
op(2,2,'matrix',q,dict(durations=[[0,60],[75,0]],distances=[[0,500],[640,0]]))
op(3,2,'suggest',dict(query='Фи'),dict(addresses=['Фикстура'],source='fixture'))
spec['paths']['/v1/suggest']['post']['description']='От двух символов. До 8 вариантов. source равен osm или fixture. В geocode передать выбранную строку без изменений.'
op(3,2,'geocode',dict(address='Фикстура'),q['points'][1])
op(4,1,'plan',None,dict(shifts=[dict(shift=key,version=1,status='active',start=t,end=t,branch='Тюмень',depot=[65.53,57.16],orders=[dict(order=key,status='confirmed',address='Фикстура',service='Монтаж',point=[65.53,57.16],window=t,end=t,travelSeconds=60,sequence=1)])]),'engineer')
plan_api=spec['paths']['/v1/plan']['post']
plan_api['requestBody']={'required':False,'content':{'application/json':{'schema':{'type':'object'},'example':{}}}}
plan_visit=plan_api['responses']['200']['content']['application/json']['schema']['properties']['shifts']['items']['properties']['orders']['items']['properties']
plan_visit.update(name=dict(type='string'),contact=dict(type='string'),details=dict(type='object',properties={k:dict(type='string') for k in ('Apartment','Floor','Entrance','Intercom','Note')}))
op(4,1,'status',dict(**event,order=key,shift=key,version=1,status='en_route'),dict(accepted=True,duplicate=False),'engineer')
op(5,3,'gps',dict(**event,**p,shift=key),dict(accepted=True,duplicate=False),'engineer')
spec['paths']['/v1/gps']['post']['requestBody']['content']['application/json']['schema']['properties']['accuracyMeters']=dict(type='number',minimum=0,description='Точность координат, метры; необязательное поле.')
op(6,3,'tracking-link',dict(order=key),dict(token='example'),'dispatcher')
op(6,3,'revoke',dict(order=key),dict(revoked=True),'dispatcher')
op(6,3,'position',dict(token='invalid'),dict(state='live',position=dict(**p,recordedAt=t),ttlMs=60000))
for route in ('tracking-link','revoke','position','gps'):
 api=spec['paths']['/v1/'+route]['post']
 api['description']='Tracking. '+{'tracking-link':'Диспетчер. Новая ссылка отзывает предыдущую. UUID заявки из Dispatch.','revoke':'Диспетчер. Повторный отзыв допустим.','position':'Токен в теле POST. pending или stale без координат. live до ttlMs. Повтор раз в минуту. 410 прекратить опрос.','gps':'Инженер. UUID смены из Dispatch, координаты в градусах, recordedAt RFC3339. Повтор с неизменным eventId.'}[route]
api=spec['paths']['/v1/position']['post']
api['responses']['410']={'description':'Доступ закрыт'}
api['responses']['200']['content']['application/json']['schema']['required']=['state']

op(7,4,'login',None,dict(ID='00000000-0000-4000-8000-000000000003',Role='engineer'),'engineer')
spec['paths']['/v1/login']['post']['description']='Возвращает учетную запись и роль предъявленного токена. Допустимы admin, dispatcher и engineer.'
uid='10000000-0000-4000-8000-000000000001'
op(1,1,'candidates',dict(branch=uid,service=uid,at=t),dict(candidates=[dict(shift=uid,engineer=uid,version=0,minutes=30)]),'dispatcher')
op(1,1,'issue',dict(shift=uid,quantities={uid:1}),dict(status='active'),'dispatcher')
for path,desc in [('issue','Диспетчер. Полная выдача по UUID смены и оборудования, штуки. Повтор и дефицит возвращают 409 без изменений.'),('candidates','Диспетчер. UUID отделения и услуги, начало RFC3339. Повтор допустим. Длительность в минутах. Без проверки дороги.')]:
 item=spec['paths']['/v1/'+path]['post']
 item['description']='Dispatch. '+desc
 item['operationId']=path
 if path=='issue':
  item['requestBody']['content']['application/json']['schema']['properties']['quantities']=dict(type='object',additionalProperties=dict(type='integer',minimum=0))
matrix=spec['paths']['/v1/matrix']['post']
matrix['description']+=' Строки и столбцы соответствуют points. Два null на одной позиции означают недостижимую пару. Исключить её из подбора.'
for field in matrix['responses']['200']['content']['application/json']['schema']['properties'].values():
 field['items']['items']['nullable']=True
op(1,1,'catalog',None,dict(branches=[dict(id=uid,name='Тюмень',timezone='Asia/Yekaterinburg')],services=[dict(id=uid,name='Монтаж',minutes=30)]))
op(1,1,'resources',None,dict(branches=[dict(id=uid,name='Тюмень',timezone='Asia/Yekaterinburg')],services=[dict(id=uid,name='Монтаж',minutes=30)]),'admin')
op(1,1,'create',dict(kind='service',name='Монтаж',minutes=30,equipment={uid:1},skills=[uid],branch=uid,engineer=uid,address='Тюмень',latitude=57.16,longitude=65.53,start=t,end='2027-01-11T18:00:00+05:00',consumable=False),dict(id=uid),'admin')
create=spec['paths']['/v1/create']['post']
body=create['requestBody']['content']['application/json']['schema']
body['required']=['kind']
body['properties']['finishOnSite']=dict(type='boolean',description='Завершить смену у последнего клиента без обратного маршрута.')
body['properties']['kind']['enum']=['branch','skill','equipment','service','engineer','shift']
body['properties']['equipment']=dict(type='object',additionalProperties=dict(type='integer'))
for path in ('create','resources','catalog'):
 spec['paths']['/v1/'+path]['post']['description']='Dispatch. Справочники. Чтение повторяемо. Создание не повторять автоматически. UUID выдаёт сервер. Для отделения в профиле Тюмени указывайте дом из suggest. Координаты определяет сервер. Время RFC3339, длительность и подготовка в минутах.'
op(1,1,'edit',dict(kind='service',id=uid,changes=dict(minutes=45)),dict(id=uid),'admin')
item=spec['paths']['/v1/edit']['post']
item['description']='Dispatch. Администратор. Частичное изменение справочника по UUID. Повтор устанавливает те же значения. 409 при влиянии на действующий план.'
item['requestBody']['content']['application/json']['schema']['properties']['changes']=dict(type='object',minProperties=1)
for action in ('schedule','optimize','cancel','delay'):
 request=dict(branch=uid,day='2027-01-11')
 if action=='cancel':request.update(order=uid)
 if action=='delay':request.update(shift=uid,until=t)
 op(1,1,action,request,dict(status='current',routes=[dict(ID=uid,Engineer=uid,Version=1)],seconds=0,moved=0),'dispatcher')
 item=spec['paths']['/v1/'+action]['post']
 item['description']={
  'schedule':'Показать смены, визиты и версии плана по отделению и дате Тюмени.',
  'optimize':'Пересчитать план отделения с сохранением согласованных окон и закреплений. При конфликте изменения отклоняются.',
  'cancel':'Отменить будущий визит и освободить резерв. Укажите order.',
  'delay':'Передайте until в RFC3339 и ровно один идентификатор. shift означает время, с которого инженер снова доступен. order означает ожидаемое окончание текущего визита в статусе in_progress. Система попробует сохранить окна. При конфликте изменение отклоняется.'
 }[action]
 if action=='delay':
  req=item['requestBody']['content']['application/json']['schema']
  req['properties']['order']=dict(type='string')
  req['required'].remove('shift')
  req['oneOf']=[dict(required=['shift']),dict(required=['order'])]
body=create['requestBody']['content']['application/json']['schema']
body['properties']['employee']=dict(type='string',format='uuid',description='UUID сотрудника Auth для инженера')
for action in ('status','plan'):
 item=spec['paths']['/v1/'+action]['post']
 item['description']=(
  'Собственный план инженера. Скопируйте shift и version из активной смены, order из первого незавершённого визита. Передайте их в POST /v1/status.'
  if action=='plan' else
  'Для первого незавершённого визита активной смены. Порядок en_route → arrived → in_progress → completed. Используйте данные из plan, новый UUID eventId для каждого перехода и текущее recordedAt в RFC3339. Точный повтор с тем же eventId вернёт duplicate. При 409 сверяйте версию, последовательность, время и статус смены.'
 )
 if action=='status':
  props=item['requestBody']['content']['application/json']['schema']['properties']
  props['status']['enum']=['en_route','arrived','in_progress','completed']
  props['version']=dict(type='integer',minimum=1)
for action in ('assign','release'):
 payload=dict(branch=uid,day='2027-01-11')
 payload.update(order=uid,version=1,**{'from':uid})
 if action=='assign':payload['shift']=uid
 op(1,1,action,payload,dict(status='current',routes=[dict(ID=uid,Engineer=uid,Version=1)],seconds=0,moved=0),'dispatcher')
 spec['paths']['/v1/'+action]['post']['description']='Диспетчер Dispatch. UUID заявки и смен, версия исходного плана. При 409 перечитать schedule. Назначение закрепляет будущий визит, release снимает закрепление.'
op(1,1,'reports',{'branch':uid,'from':'2027-01-11','to':'2027-01-11'},dict(total=1,cancelled=0,corrected=0,completed=1,early=0,late=0,onTime=1,missing=0,pending=0,sla=100,deviation=2,engineers=[dict(id=uid,name='Test',jobs=1,planned=1800,available=3600,actual=1500,measured=1,utilization=50)]),'dispatcher')
report=spec['paths']['/v1/reports']['post']
report['description']='US12. Даты включительно по отделению, до 366 дней. deviation в минутах, sla и utilization в процентах, длительности в секундах.'
fields=report['responses']['200']['content']['application/json']['schema']['properties']
for k in ('sla','deviation'):fields[k]['nullable']=True
for k in ('actual','utilization'):fields['engineers']['items']['properties'][k]['nullable']=True
for action in ('resources','create','edit'):
 item=spec['paths']['/v1/'+action]['post']
 item['x-roles']=['admin','dispatcher']
 item['description']='resources читают обе роли. Для create/edit только dispatcher управляет shift, только admin остальными справочниками. skills — список UUID, equipment — объект UUID → положительное количество. В changes поля целиком заменяют соответствующие наборы.'
props=spec['paths']['/v1/book']['post']['requestBody']['content']['application/json']['schema']['properties']
props['contact']['pattern']=r'^(?:(?:\+7|8)[ -]?)?(?:\([0-9]{3}\)|[0-9]{3})[ -]?[0-9]{3}[ -]?[0-9]{2}[ -]?[0-9]{2}$'
props['name']['maxLength']=100
policy=dict(factor=1.8,horizon=5,step=30,preparation=30,target=95)
op(1,1,'policy',policy,policy,'admin')
op(1,1,'activity',None,[dict(id=1,action="update",at=t)],'admin')
op(1,1,'warehouse',dict(branch=uid),dict(items=[dict(name='Роутер',id=uid,quantity=1,reserved=0,held=0)],history=[dict(delta=1,at=t)]),'dispatcher')
op(1,4,'access',None,dict(issuer='http://127.0.0.1:8105/realms/sla'))
op(1,4,'employees',None,[dict(ID=uid,Username='engineer')],'admin')
op(5,3,'fleet-position',dict(order=uid),dict(state='stale'),'dispatcher')
fleet=spec['paths']['/v1/fleet-position']['post']['responses']['200']['content']['application/json']['schema']
fleet['properties'].update(position=schema(dict(**p,recordedAt=t)),ttlMs=dict(type='number',minimum=0))
for a in ('card','manage'):
 op(1,1,a,dict(order=uid,code=uid) if a=='manage' else dict(order=uid),dict(Status='confirmed',Window=t,Address='Тюмень'),'dispatcher' if a=='card' else '')
 body=spec['paths']['/v1/'+a]['post']['requestBody']['content']['application/json']['schema']
 body['properties'].update(action=dict(type='string',enum=['cancel','move']+(['edit'] if a=='card' else [])),until=dict(type='string',format='date-time'))
for a in ('access','employees','activity','plan'):
 spec['paths']['/v1/'+a]['post']['description']+=' POST с пустым объектом JSON.'
book=spec['paths']['/v1/book']['post']
book['responses']['200']['content']['application/json']['schema']['properties']['code']=dict(type='string',format='uuid')
props['details']=dict(type='object',properties={k:dict(type='string') for k in ('Apartment','Floor','Entrance','Intercom','Note')})
spec['paths']['/v1/warehouse']['post']['requestBody']['content']['application/json']['schema']['properties'].update(action=dict(type='string',enum=['adjust','close','return','exchange']),delta=dict(type='integer'),shift=schema(uid),equipment=schema(uid))
wh=spec['paths']['/v1/warehouse']['post']
wh['description']='Склад отделения. adjust проводит приход или списание. exchange меняет комплект активной смены атомарно. Укажите shift, kitRevision из resources и deltas с UUID позиций. Положительное число выдаёт со склада, отрицательное принимает обратно. close закрывает смену. cancelExpired явно отменяет просроченные подтверждённые визиты без выезда. return принимает остаток после закрытия смены на адресе.'
wh['requestBody']['content']['application/json']['schema']['properties'].update(
 kitRevision=dict(type='integer',minimum=0),
 deltas=dict(type='object',additionalProperties=dict(type='integer')),
 cancelExpired=dict(type='boolean'))
op(3,1,'service-zones',dict(address='улица Республики, 12'),
   dict(sites=[dict(id=uid,name='Центральное отделение',latitude=57.1522,longitude=65.5272)],
        match=dict(branch=uid,latitude=57.1522,longitude=65.5272)), 'admin')
zones=spec['paths']['/v1/service-zones']['post']
zones['description']='Карта Тюмени. Запрос {} возвращает исходные точки зон. При передаче точного адреса из suggest сервер также определяет отделение и координаты дома.'
del zones['requestBody']['content']['application/json']['schema']['required']
zones['responses']['200']['content']['application/json']['schema']['required']=['sites']
create_schema=create['requestBody']['content']['application/json']['schema']
create_schema['properties']['branch'].update(format='uuid',description='Для инженера обязательный UUID действующего отделения.')
create_schema['properties']['account']=dict(type='object',description='Создать и привязать аккаунт инженера в Keycloak. Для kind=engineer, без employee. Пароль временный.',
 required=['username','email','password'],properties=dict(username=dict(type='string',minLength=3,maxLength=64),
 email=dict(type='string',format='email'),password=dict(type='string',writeOnly=True,minLength=12,maxLength=128)))
Path('contracts/openapi/v1/sla.json').write_text(json.dumps(spec,indent=2,ensure_ascii=False),'utf8')
