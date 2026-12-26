"""Run in isolated Compose with synthetic Geo."""
from check import call,sql
from datetime import datetime,timezone,timedelta
from uuid import uuid4
import json,os
assert os.environ.get('COMPOSE_PROJECT_NAME','').startswith('sla_ci_')
def api(path,body,role='dispatcher',status=200):
 return json.loads(call(1,'v1/'+path,role,status,body))
def make(kind,**args):
 return api('create',dict(kind=kind,**args),'dispatcher' if kind=='shift' else 'admin')['id']
def stock(**args):
 return api('warehouse',dict(branch=b,**args))
name=str(uuid4())
b=make('branch',name=name,address='Test',latitude=57.1522,longitude=65.5272)
item=make('equipment',name=name,consumable=True)
skill=make('skill',name=name)
srv=make('service',name=name,minutes=30,skills=[skill])
eng=make('engineer',branch=b,name=name,skills=[skill])
now=datetime.now(timezone(timedelta(hours=5)))
s=make('shift',branch=b,engineer=eng,start=(now-timedelta(hours=1)).isoformat(),end=(now+timedelta(hours=1)).isoformat(),equipment={item:4})
def balance():
 return next(i['quantity'] for i in stock()['items'] if i['id']==item)
stock(action='adjust',equipment=item,delta=2)
api('issue',dict(shift=s,quantities={item:4}),status=409)
assert balance()==2
stock(action='adjust',equipment=item,delta=2)
api('issue',dict(shift=s,quantities={item:4}))
assert balance()==0
stock(action='close',shift=s)
assert balance()==4
api('warehouse',dict(branch=b,action='close',shift=s),status=409)
assert balance()==4
print('Warehouse, shortage rollback, return, double close OK')
day=(now+timedelta(days=1)).replace(hour=9,minute=0,second=0,microsecond=0)
for i in [0,1]:
 start=day+timedelta(days=i)
 make('shift',branch=b,engineer=eng,start=start.isoformat(),end=(start+timedelta(hours=8)).isoformat())
q=dict(service=srv,address='Фикстура',days=4)
window=api('windows',q,'')['windows'][0]
booking=api('book',dict(q,window=window,name='Иван',contact='9991234567',key=str(uuid4()),details=dict(Note='A')),'')
order=booking['order']
token=dict(order=order,code=booking['code'])
api('manage',dict(token,code=str(uuid4())),'',403)
api('manage',dict(token,action='edit'),'',403)
assert api('manage',token,'')['Details']['Note']=='A'
api('card',dict(order=order,name='Олег',contact='+79991234567',details=dict(Note='B'),action='edit'))
new=day+timedelta(days=1,hours=2)
api('manage',dict(token,action='move',until=(new+timedelta(hours=9)).isoformat()),'',409)
assert datetime.fromisoformat(api('card',dict(order=order))['Window'])==datetime.fromisoformat(window)
card=api('manage',dict(token,action='move',until=new.isoformat()),'')
assert datetime.fromisoformat(card['Window'])==new and card['Name']=='Олег'
assert api('manage',dict(token,action='cancel'),'')['Status']=='cancelled'
print('Private card, edit, failed move rollback, move to next day, cancellation OK')
p=api('catalog',{},'')['policy']
api('policy',p,status=403)
api('policy',dict(p,factor=0),'admin',400)
assert api('activity',{},'admin')
print('Settings permissions and audit OK')
