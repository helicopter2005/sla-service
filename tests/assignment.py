from check import call,sql
from datetime import datetime,timezone,timedelta
from uuid import uuid4
import json,os
assert os.environ.get('COMPOSE_PROJECT_NAME','').startswith(('slabooking','sla_ci_'))
def api(path,data,role='dispatcher',expected=200):
 return json.loads(call(1,'v1/'+path,role,expected,data))
def create(kind,**data):return api('create',dict(kind=kind,**data),'dispatcher' if kind=='shift' else 'admin')['id']
skill=create('skill',name=str(uuid4()))
srv=create('service',name=str(uuid4()),minutes=30,skills=[skill])
date=(datetime.now(timezone(timedelta(hours=5)))+timedelta(days=1)).replace(hour=9,minute=0,second=0,microsecond=0)
def shift(branch,skills):
 eng=create('engineer',name='Test',branch=branch,skills=skills)
 return create('shift',branch=branch,engineer=eng,start=date.isoformat(),end=(date+timedelta(hours=6)).isoformat(),minutes=10)
def branch(lon):
 b=create('branch',name=str(uuid4()),address='Test',latitude=57.16,longitude=lon)
 return b,shift(b,[skill])
a,x=branch(65.53)
b,y=branch(65.54)
other=shift(a,[skill])
bad=shift(a,[])
q=dict(service=srv,address='Фикстура',days=3)
w=api('windows',dict(q,branch=b),'')
assert w['branch']==a and api('windows',dict(q,address='Фикстура 2'),'')['branch']==b
order=api('book',dict(q,window=w['windows'][1],key=str(uuid4()),name='Demo',contact='+70000000000',branch=b),'')['order']
day=dict(branch=a,day=date.date().isoformat())
def current():
 return next(r for r in api('schedule',day)['routes'] if r['Jobs'])
def grant():
 return json.loads(call(3,'v1/tracking-link','dispatcher',200,dict(order=order)))['token']
def gone(token):
 assert set(json.loads(call(3,'v1/position','',410,dict(token=token))))=={'error'}
src=current()
old=grant()
target=other if src['ID']==x else x
req=dict(day,order=order,version=src['Version'],**{'from':src['ID']})
api('assign',dict(req,shift=bad),expected=409)
api('assign',dict(req,shift=target),'admin',403)
assert current()==src
api('assign',dict(req,shift=target))
gone(old)
api('assign',dict(req,shift=x),expected=409)
api('optimize',day,'dispatcher')
moved=current()
assert moved['ID']==target and moved['Jobs'][0]['Manual']
api('release',dict(day,order=order,version=moved['Version'],**{'from':target}))
assert not current()['Jobs'][0]['Manual']
print('Address selection, override rejection, skill, role, stale plan, pin and release OK')

current_link=grant()
api('cancel',dict(day,order=order),'dispatcher')
gone(current_link)
print('Links closed after reassignment and cancellation OK')
