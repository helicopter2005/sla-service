"""End-to-end tests for isolated Compose databases only."""
from check import call,sql
from datetime import datetime,timedelta,timezone
from uuid import uuid4
import json,os
assert os.environ.get('COMPOSE_PROJECT_NAME','').startswith(('slabooking','sla_ci_'))
def db(query):return sql('dispatch_db',query)
def api(path,data,status=200,role='dispatcher'):
 return json.loads(call(1,'v1/'+path,role,status,data))
def create(kind,**data):
 return api('create',dict(kind=kind,**data),role='admin')['id']
def edit(kind,id,status=200,**changes):
 return api('edit',dict(kind=kind,id=id,changes=changes),status,'admin')
branch=create('branch',name=str(uuid4()),address='Test',latitude=57.1522,longitude=65.5272)
skill=create('skill',name=str(uuid4()))
item=create('equipment',name=str(uuid4()),consumable=True)
srv=create('service',name=str(uuid4()),minutes=45,skills=[skill],equipment={item:1})
edit('service',srv,minutes=30,name=str(uuid4()))
edit('service',srv,400,minutes=0)
edit('service',srv,400,unknown='x')
assert db(f"select duration_minutes from services where id='{srv}'")=='30'
tomorrow=(datetime.now(timezone(timedelta(hours=5)))+timedelta(days=1)).replace(hour=9,minute=0,second=0,microsecond=0)
def at(minutes):return (tomorrow+timedelta(minutes=minutes)).isoformat()
def shift():
 eng=create('engineer',name='Test',branch=branch,skills=[skill])
 return create('shift',branch=branch,engineer=eng,start=at(0),end=at(360),minutes=10,equipment={item:4})
def book(minutes):
 return api('book',dict(branch=branch,service=srv,days=5,address='Фикстура',window=at(minutes),key=str(uuid4()),name='Demo',contact='000'),role='')['order']
day=dict(branch=branch,day=tomorrow.date().isoformat())
def plan(action='schedule',status=200,**changes):return api(action,dict(day,**changes),status)
def assignments(result):
 return {j['ID']:s['ID'] for s in result['routes'] for j in s['Jobs']}
a=shift()
one=book(60)
b=shift()
two=book(150)
edit('service',srv,409,minutes=60)
# Make two feasible but needlessly separate routes to exercise the optimizer.
db(f"""begin;
insert into courier_plans values(gen_random_uuid(),'{b}',1,now(),now()) on conflict do nothing;
update plan_items set plan_id=(select id from courier_plans where shift_id='{b}'),sequence=1 where order_id='{two}';
update shift_equipment set reserved_quantity=1 where shift_id in ('{a}','{b}');
commit;""")
assert assignments(plan())=={one:a,two:b}
optimized=plan('optimize')
assert optimized['status']=='OPTIMAL' and optimized['moved']==1,optimized
current=assignments(optimized)
assert current[one]==current[two]
busy=current[one]
free=b if busy==a else a
print('Global consolidation OK, travel seconds',optimized['seconds'])
delayed=plan('delay',shift=busy,until=at(200))
assert assignments(delayed)=={one:free,two:free}
before=plan()
conflict=plan('delay',409,shift=free,until=at(200))
assert conflict['conflict'] and one in conflict['notify']
assert plan()==before
print('Delay reassignment and conflict rollback OK')
cancelled=plan('cancel',order=one)
assert assignments(cancelled)=={two:free}
assert db(f"select reserved_quantity from shift_equipment where shift_id='{free}'")=='1'
assert db(f"select new_status,changed_by is not null from order_status_history where order_id='{one}' order by id desc limit 1")=='cancelled|t'
assert db(f"select time_window_start='{at(150)}' from orders where id='{two}'")=='t'
print('Cancellation, author, reserve release and fixed window OK')
