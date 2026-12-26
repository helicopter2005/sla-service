"""Disposable database integration checks for K5/K6. Never print tokens."""
from check import call,sql,run
from datetime import datetime,timezone,timedelta
from uuid import uuid4
import json,os,time
assert os.environ.get('COMPOSE_PROJECT_NAME','').startswith(('slabooking','sla_ci_'))
def db(q):return sql('dispatch_db',q)
def api(path,body,role='',expected=200):
 port=3 if path in ('fleet-position','gps','tracking-link','position','revoke') else 1
 return json.loads(call(port,'v1/'+path,role,expected,body))
def create(kind,**body):
 return api('create',dict(kind=kind,**body),'dispatcher' if kind=='shift' else 'admin')['id']
def now():return datetime.now(timezone.utc)
def link(order):return api('tracking-link',dict(order=order),'dispatcher')['token']
def position(token,state):
 code=410 if state=='closed' else 503 if state=='offline' else 200
 data=api('position',dict(token=token),'',code)
 if code==200:assert data['state']==state
 if state!='live':assert set(data)<=({'state'} if code==200 else {'error'})
 return data
def setup(role,who):
 b=create('branch',name=str(uuid4()),address='Test',latitude=57.1522,longitude=65.5272)
 skill=create('skill',name=str(uuid4()))
 service=create('service',name=str(uuid4()),minutes=30,skills=[skill])
 engineer=create('engineer',name='Test',branch=b,skills=[skill],employee=who)
 shift=create('shift',branch=b,engineer=engineer,start=(now()-timedelta(hours=1)).isoformat(),end=(now()+timedelta(hours=5)).isoformat(),minutes=0)
 api('issue',dict(shift=shift,quantities={}),'dispatcher')
 q=dict(service=service,days=2,address='Фикстура')
 orders=[]
 for slot in api('windows',q)['windows'][:2]:
  orders.append(api('book',dict(q,window=slot,name='Demo',contact='+70000000000',key=str(uuid4())))['order'])
 def event(order,state):
  api('status',dict(eventId=str(uuid4()),shift=shift,order=order,status=state,version=2,recordedAt=now().isoformat()),role)
 def gps(lat,when=None):
  point=dict(shift=shift,eventId=str(uuid4()),latitude=lat,longitude=65.53,recordedAt=(when or now()).isoformat())
  assert not api('gps',point,role)['duplicate']
  return point
 return orders,event,gps
def restart(name):
 run('start',name)
 time.sleep(2)
user=sql('auth_db',"select id from users where login='engineer'")
assert db(f"select count(*) from couriers where employee_id='{user}'")=='0'
peer=str(uuid4())
login='demo'+peer[:8]
sql('auth_db',f"insert into users select '{peer}','{login}',password_hash,role,true from users where id='{user}'")
try:
 (one,two),event,gps=setup('engineer',user)
 (other,_),event2,gps2=setup(login,peer)
 first,second,parallel=link(one),link(two),link(other)
 position(first,'pending');position('invalid','closed')
 early=gps(55)
 event(one,'en_route')
 position(first,'stale')
 point=gps(57)
 assert api('gps',point,'engineer')['duplicate']
 api('gps',dict(point,latitude=56),'engineer',409)
 api('gps',point,login,403)
 gps(56,datetime.fromisoformat(early['recordedAt']))
 event2(other,'en_route');gps2(58)
 assert api('fleet-position',dict(order=one),'dispatcher')['position']['latitude']==57
 api('fleet-position',dict(order=one),'engineer',403)
 assert position(first,'live')['position']['latitude']==57
 assert sql('tracking_db',f"select latitude from courier_locations where shift_id='{point['shift']}'")=='57'
 assert position(parallel,'live')['position']['latitude']==58
 position(second,'pending')
 run('stop','-t','1','dispatch')
 try:position(first,'offline')
 finally:restart('dispatch')
 run('stop','-t','1','tracking')
 try:event(one,'arrived')
 finally:restart('tracking')
 position(first,'closed')
 event(one,'in_progress');event(one,'completed')
 event(two,'en_route')
 position(second,'stale')
 gps(59)
 assert position(second,'live')['position']['latitude']==59
 api('revoke',dict(order=two),'dispatcher')
 position(second,'closed')
 fresh=link(two)
 sql('tracking_db',f"update tracking_access_tokens set expires_at=now() where order_id='{two}'")
 position(fresh,'closed')
 db(f"update courier_shifts set status='closed',actual_end_at=now() where id in (select shift_id from courier_plans where id in (select plan_id from plan_items where order_id='{other}'))")
 position(parallel,'closed')
 print('Two consecutive trips, parallel engineer, GPS replay, wrong identity, outage, arrival, revocation and expiry OK')
finally:
 db(f"update couriers set employee_id=null where employee_id in ('{peer}','{user}') and full_name='Test'")
 sql('auth_db',f"delete from users where id='{peer}'")
