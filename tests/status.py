from check import call,sql
from datetime import datetime,timezone,timedelta
from uuid import uuid4
import json,os
assert os.environ.get('COMPOSE_PROJECT_NAME','').startswith(('slabooking','sla_ci_'))
def db(q):return sql('dispatch_db',q)
def api(path,role='',status=200,**body):
 return json.loads(call(4 if path=='login' else 1,'v1/'+path,role,status,body))
def create(kind,**body):
 return api('create','dispatcher' if kind=='shift' else 'admin',kind=kind,**body)['id']
uid=api('login','engineer')['ID']
branch=create('branch',name=str(uuid4()),address='Test',latitude=57.1522,longitude=65.5272)
item=create('equipment',name=str(uuid4()),consumable=True)
call(1,'v1/warehouse','dispatcher',data=dict(branch=branch,action='adjust',equipment=item,delta=100))
skill=create('skill',name=str(uuid4()))
srv=create('service',skills=[skill],name=str(uuid4()),minutes=30,equipment={item:1})
eng=create('engineer',skills=[skill],name='Test',employee=uid,branch=branch)
try:
 now=datetime.now(timezone.utc)
 shift=create('shift',branch=branch,engineer=eng,start=(now-timedelta(hours=1)).isoformat(),end=(now+timedelta(hours=6)).isoformat(),minutes=0,equipment={item:2})
 api('issue','dispatcher',shift=shift,quantities={item:2})
 q=dict(service=srv,branch=branch,address='Фикстура',days=2)
 slot=api('windows',**q)['windows'][0]
 order=api('book',**q,key=str(uuid4()),window=slot,name='Test',contact='+70000000000')['order']
 plan=api('plan','engineer')['shifts']
 assert len(plan)==1 and plan[0]['orders'][0]['order']==order
 def event(state,code=200,**kwargs):
  body=dict(order=order,shift=shift,version=plan[0]['version'],eventId=str(uuid4()),recordedAt=datetime.now(timezone.utc).isoformat(),status=state)
  body.update(kwargs)
  result=json.loads(call(1,'v1/status','engineer',code,body))
  if code==200:assert result['accepted'] and not result['duplicate']
  return body
 event('arrived',409)
 event('en_route',403,shift=str(uuid4()))
 event('en_route',409,version=99)
 sent=event('en_route')
 event('arrived',409,recordedAt=now.isoformat())
 event('arrived',409,eventId=sent['eventId'])
 arrival=event('arrived')
 event('in_progress')
 done=event('completed')
 assert json.loads(call(1,'v1/status','engineer',200,done))['duplicate']
 assert db(f"select count(*),bool_and(changed_by='{uid}' and received_at>=changed_at) from order_status_history where order_id='{order}' and event_id is not null")=='4|t'
 assert db(f"select changed_at='{arrival['recordedAt']}' from order_status_history where order_id='{order}' and new_status='arrived'")=='t'
 assert db(f"select reserved_quantity,used_quantity from shift_equipment where shift_id='{shift}'")=='0|1'
 print('K4 identity, sequence, version, timestamps, duplicate and consumption OK')
finally:
 db(f"update couriers set employee_id=null where id='{eng}'")

