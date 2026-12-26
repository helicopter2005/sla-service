"""Isolated real graph stock and service territory checks."""
from check import call,prefix
from datetime import datetime,timezone,timedelta
from uuid import uuid4
import os,json
assert os.environ["COMPOSE_PROJECT_NAME"].startswith("sla_roles_ui") and prefix=="89"
def api(path,payload,role="dispatcher",status=200):
    return json.loads(call(1,"v1/"+path,role,status,payload))
def create(kind,**data):
    return api("create",dict(kind=kind,**data),"dispatcher" if kind=="shift" else "admin")["id"]
central="2983190f-fb58-574b-b64d-e9a76336e099"
east="60000000-0000-4000-8000-000000000002"
north="60000000-0000-4000-8000-000000000003"
address="улица Республики, 12"
name=str(uuid4())
api("create",dict(kind="branch",name=name,address="несуществующий дом"),"admin",400)
create("branch",name=name,address=address)
item=create("equipment",name=name,consumable=True)
skill=create("skill",name=name)
service=create("service",name=name,minutes=30,skills=[skill],equipment={item:1})
q=dict(address=address,service=service,days=3,branch=east)
def stock(**args):
    return next(i for i in api("warehouse",dict(branch=central,**args))["items"] if i["id"]==item)
now=datetime.now(timezone(timedelta(hours=5)))
day=(now+timedelta(days=1)).replace(hour=9,minute=0,second=0,microsecond=0)
def shift(b,start,field=True):
    engineer=create("engineer",name=str(uuid4()),branch=b,skills=[skill])
    return create("shift",branch=b,engineer=engineer,start=start.isoformat(),end=(start+timedelta(hours=6)).isoformat(),finishOnSite=field,equipment={item:2})
other=shift(east,day)
api("warehouse",dict(branch=east,action="adjust",equipment=item,delta=2))
for a,b in [(address,central),("Широтная улица, 100",east),("улица Газовиков, 20",north)]:
    result=api("windows",dict(q,address=a),"")
    assert result["branch"]==b and bool(result["windows"])==(b==east),result
sid=shift(central,day)
assert not api("windows",q,"")["windows"]
assert stock(action="adjust",equipment=item,delta=1)["quantity"]==1
window=api("windows",q,"")["windows"][0]
receipt=api("book",dict(q,window=window,name="Тест",contact="+79991234567",key=str(uuid4())),"")
assert stock()["reserved"]==1
api("edit",dict(kind="shift",id=sid,changes=dict(equipment={})),status=409)
api("edit",dict(kind="shift",id=sid,changes=dict(equipment={item:3})))
assert stock()["reserved"]==1
assert not api("windows",q,"")["windows"]
api("warehouse",dict(branch=central,action="adjust",equipment=item,delta=-1),status=409)
r=api("schedule",dict(branch=central,day=day.date().isoformat()))
route=next(x for x in r["routes"] if x["ID"]==sid)
assert route["FinishOnSite"] and not route.get("ReturnSeconds")
new_shift=shift(central,day)
assign=dict(branch=central,day=day.date().isoformat(),order=receipt["order"],version=route["Version"],**{"from":sid})
api("assign",dict(assign,shift=other),status=409)
api("assign",dict(assign,shift=new_shift))
assert stock()["reserved"]==1
api("manage",dict(order=receipt["order"],code=receipt["code"],action="cancel"),"")
assert stock()["reserved"]==0
active=shift(central,now-timedelta(minutes=30))
api("issue",dict(shift=active,quantities={item:2}),status=409)
api("issue",dict(shift=active,quantities={item:1}))
assert stock(action="close",shift=active)["held"]==1
assert stock()["quantity"]==0
assert stock(action="return",shift=active)["quantity"]==1
api("warehouse",dict(branch=central,action="return",shift=active),status=409)
print("Zones, stock, reservations, field closure and later return OK")

# A depot visit exchanges multiple pieces without closing the shift.
active=shift(central,now-timedelta(minutes=40),field=False)
api("issue",dict(shift=active,quantities={item:0}))
tool=create("equipment",name=str(uuid4()),consumable=False)
api("warehouse",dict(branch=central,action="adjust",equipment=tool,delta=2))
def exchange(revision,deltas,status=200):
    return api("warehouse",dict(branch=central,action="exchange",shift=active,kitRevision=revision,deltas=deltas),status=status)
exchange(0,{item:1,tool:2})
exchange(0,{item:1},409)
exchange(1,{item:-1,tool:3},409)
assert stock()["quantity"]==0 and stock()["held"]==1
exchange(1,{tool:-1})
window=api("windows",q,"")["windows"][0]
receipt=api("book",dict(q,window=window,name="Тест",contact="+79991234567",key=str(uuid4())),"")
exchange(2,{item:-1},409)
api("warehouse",dict(branch=central,action="close",shift=active,cancelExpired=True),status=409)
from check import sql
sql("dispatch_db",f"update orders set time_window_start=now()-interval '31 minutes',time_window_end=now()-interval '1 minute' where id='{receipt['order']}'")
api("warehouse",dict(branch=central,action="close",shift=active),status=409)
assert stock(action="close",shift=active,cancelExpired=True)["held"]==0
assert stock()["quantity"]==1
assert api("manage",dict(order=receipt["order"],code=receipt["code"]),"")["Status"]=="cancelled"
tools=api("warehouse",dict(branch=central))["items"]
assert next(x["quantity"] for x in tools if x["id"]==tool)==2
print("Depot exchange, rollback, reserved kit, expired closure and partial return OK")

# A completed shift stays in history but frees its scheduled interval.
from check import sql
engineer=sql("dispatch_db",f"select courier_id from courier_shifts where id='{active}'")
start=now-timedelta(minutes=40)
span=dict(kind="shift",branch=central,engineer=engineer,start=start.isoformat(),end=(start+timedelta(hours=6)).isoformat())
replacement=api("create",span)["id"]
api("create",span,status=409)
api("edit",dict(kind="shift",id=replacement,changes=dict(minutes=5)))
api("issue",dict(shift=replacement,quantities={}))
api("create",span,status=409)
api("warehouse",dict(branch=central,shift=replacement,action="close"))
print("Closed shift frees the interval on create and edit; planned and active overlaps rejected")
