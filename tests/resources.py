"""Run against the local test profile. Uses unique disposable records."""
from concurrent.futures import ThreadPoolExecutor
from datetime import datetime, timedelta, timezone
from uuid import uuid4
import json
from check import call,sql

uid=str(uuid4())
def db(statement):
 return sql('dispatch_db',statement.replace('@',uid))
at=datetime.now(timezone.utc)+timedelta(hours=1)
search=dict(service=uid,branch=uid,at=at.isoformat())
def candidates():
 return json.loads(call(1,'v1/candidates','dispatcher',data=search))['candidates']
def issue(n,status=200):
 return call(1,'v1/issue','dispatcher',status,dict(shift=uid,quantities={uid:n}))

db("""BEGIN;
insert into branches values('@','Test','Test',57,65,'Asia/Yekaterinburg',true);
insert into couriers values('@','@','Test','000',true,now());
insert into courier_shifts values('@','@','@',now()-interval '1 minute',now()+interval '8 hours',15,null,null,'planned');
insert into skills values('@','@');
insert into services values('@','@',null,30,true);
insert into service_required_skills values('@','@');
insert into equipment values('@','@',null,true);
insert into inventory values('@','@',10);
insert into service_equipment values('@','@',2);
insert into shift_equipment(shift_id,equipment_id,reserved_quantity,issued_quantity,used_quantity,returned_quantity,planned_quantity)
values('@','@',3,0,0,0,6);
COMMIT;""")
try:
 assert not candidates()
 db("insert into courier_skills values('@','@')")
 assert candidates()==[dict(shift=uid,engineer=uid,minutes=30,version=0)]
 for hours in (0,8):
  search['at']=(datetime.now(timezone.utc)+timedelta(hours=hours)).isoformat()
  assert not candidates()
 search['at']=at.isoformat()
 issue(-1,400)
 issue(2,409)
 issue(7,409)
 assert db("select issued_quantity from shift_equipment where shift_id='@'")=='0'
 def compete(_):
  from urllib.error import HTTPError
  from urllib.request import Request,urlopen
  from check import prefix,password,base64
  req=Request(f'http://127.0.0.1:{prefix}01/v1/issue',json.dumps(dict(shift=uid,quantities={uid:5})).encode(),{'Authorization':'Basic '+base64.b64encode(('dispatcher:'+password).encode()).decode(),'Content-Type':'application/json'})
  try:
   with urlopen(req,timeout=6) as res:return res.status
  except HTTPError as e:return e.code
 with ThreadPoolExecutor(2) as pool:
  codes=sorted(pool.map(compete,range(2)))
 print('Concurrent issue:',codes)
 assert codes==[200,409]
 assert candidates()
 db("update shift_equipment set used_quantity=1 where shift_id='@'")
 assert not candidates()
 print('US7 stock, skill and preparation filters OK')
finally:
 db("""BEGIN;
 delete from shift_equipment where shift_id='@';
 delete from service_equipment where service_id='@';
 delete from movements where branch_id='@';
 delete from inventory where branch_id='@';
 delete from equipment where id='@';
 delete from service_required_skills where service_id='@';
 delete from courier_skills where courier_id='@';
 delete from skills where id='@';
 delete from services where id='@';
 delete from courier_shifts where id='@';
 delete from couriers where id='@';
 delete from branches where id='@';
 COMMIT;""")
