"""Disposable Compose project only. Uses real HTTP and PostgreSQL."""
from check import call,sql,prefix,run
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime,timedelta,timezone
from urllib.request import Request,urlopen
from urllib.error import HTTPError
from uuid import uuid4
import json,os,time
assert os.environ.get('COMPOSE_PROJECT_NAME','').startswith(('slabooking','sla_ci_'))
def db(query):return sql('dispatch_db',query)
def create(kind,**data):
 return json.loads(call(1,'v1/create','dispatcher' if kind=='shift' else 'admin',data=dict(kind=kind,**data)))['id']
branch=create('branch',name=str(uuid4()),address='Test',latitude=57.1522,longitude=65.5272)
skill=create('skill',name=str(uuid4()))
item=create('equipment',name=str(uuid4()),consumable=True)
call(1,'v1/warehouse','dispatcher',data=dict(branch=branch,action='adjust',equipment=item,delta=100))
srv=create('service',name=str(uuid4()),minutes=30,skills=[skill],equipment={item:1})
eng=create('engineer',name='Test',branch=branch,skills=[skill])
tomorrow=(datetime.now(timezone(timedelta(hours=5)))+timedelta(days=1)).replace(hour=9,minute=0,second=0,microsecond=0)
shift=create('shift',branch=branch,engineer=eng,start=tomorrow.isoformat(),end=(tomorrow+timedelta(minutes=80)).isoformat(),minutes=10,equipment={item:1})
q=dict(branch=branch,service=srv,days=5,address='Фикстура')
call(1,'v1/windows',expected=400,data=dict(q,days=6))
call(1,'v1/windows',expected=400,data=dict(q,address='unknown'))
def windows():
 start=time.monotonic()
 data=json.loads(call(1,'v1/windows',data=q))
 print('search ms',round((time.monotonic()-start)*1000))
 assert set(data)=={'windows','branch'} and data['branch']==branch
 return data['windows']
slots=windows()
assert len(slots)==1 and datetime.fromisoformat(slots[0])==tomorrow+timedelta(minutes=30),slots
payload=dict(q,window=slots[0],name='Test',contact='+70000000000',key=str(uuid4()))
def state():
 return db(f"""select (select count(*) from orders where service_id='{srv}'),
 (select count(*) from courier_plans where shift_id='{shift}'),
 (select reserved_quantity from shift_equipment where shift_id='{shift}'),
 (select count(*) from plan_items i join orders o on o.id=i.order_id where service_id='{srv}'),
 (select count(*) from order_addresses a join orders o on o.id=a.order_id where service_id='{srv}'),
 (select count(*) from order_status_history h join orders o on o.id=h.order_id where service_id='{srv}')""")
# Force a failure on the final stock update for this test shift only.
constraint='test_'+uuid4().hex
db(f"alter table shift_equipment add constraint {constraint} check(shift_id<>'{shift}' or reserved_quantity=0)")
try:
 call(1,'v1/book',expected=503,data=payload)
 assert state()=='0|0|0|0|0|0'
 print('rollback OK')
finally:db(f'alter table shift_equipment drop constraint {constraint}')
def book(b):
 req=Request(f'http://127.0.0.1:{prefix}01/v1/book',json.dumps(b).encode(),{'Content-Type':'application/json'})
 try:res=urlopen(req,timeout=6)
 except HTTPError as e:res=e
 return res.status,json.load(res),b
with ThreadPoolExecutor(2) as pool:
 results=list(pool.map(book,[payload,dict(payload,key=str(uuid4()))]))
print('race',sorted(r[0] for r in results))
assert sorted(r[0] for r in results)==[200,409],results
_,receipt,winner=next(r for r in results if r[0]==200)
assert book(winner)[:2]==(200,receipt)
assert book(dict(winner,contact='+71111111111'))[0]==409
assert state()=='1|1|1|1|1|1'
assert not windows()
print('idempotency, history, reservation and assignment OK')
assert run('exec','-T','dispatch','python','-c','from solve import assign; print(assign([[9,1,3],[7,7],[0,-2]]))')=='[1, 0, 1]'
print('OR-Tools minimum and stable tie OK')
# Add a second shift with a free consumable and sufficient time to insert another visit.
eng2=create('engineer',name='Test2',branch=branch,skills=[skill])
def another_shift(engineer):
 return create('shift',branch=branch,engineer=engineer,start=tomorrow.isoformat(),end=(tomorrow+timedelta(hours=5)).isoformat(),minutes=10,equipment={item:4})
shift2=another_shift(eng2)
later=windows()[4]
assert book(dict(payload,key=str(uuid4()),window=later))[0]==200
eng3=create('engineer',name='Test3',branch=branch,skills=[skill])
shift3=another_shift(eng3)
# Same address before the later visit adds no driving for shift2.
earlier=windows()[0]
code,result,_=book(dict(payload,key=str(uuid4()),window=earlier))
assert code==200
assert db(f"""select p.shift_id,i.sequence,p.version from plan_items i
 join courier_plans p on p.id=i.plan_id where i.order_id='{result["order"]}'""")==shift2+'|1|2'
assert db(f"""select string_agg(sequence::text,',' order by planned_start_at) from plan_items i
 join courier_plans p on p.id=i.plan_id where p.shift_id='{shift2}'""")=='1,2'
print('Two eligible shifts: minimum extra driving, insertion order and version OK')
# One remaining engineer, new address after the existing visits.
db(f"update courier_shifts set status='closed' where id='{shift3}'")
other=dict(q,address='Фикстура 2')
options=json.loads(call(1,'v1/windows',data=other))['windows']
assert later not in options and earlier not in options
choice=next(t for t in options if t>later)
code,result,_=book(dict(payload,**other,key=str(uuid4()),window=choice))
assert code==200
assert db(f"""select i.travel_seconds>0 and a.longitude=65.54 from plan_items i
 join order_addresses a on a.order_id=i.order_id where i.order_id='{result["order"]}'""")=='t'
print('K3 different address and nonzero inter-visit travel OK')
