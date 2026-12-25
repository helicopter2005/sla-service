"""Seed only local demo resources. Never creates customer bookings."""
from pathlib import Path
import os,subprocess
from datetime import datetime,timedelta,timezone
from uuid import uuid5,NAMESPACE_URL
env=dict(s.split('=',1) for s in Path('.env').read_text('utf8').splitlines() if '=' in s)
if os.getenv('APP_ENV',env['APP_ENV']) not in ('development','test'):raise SystemExit('test only')
def uid(label):return str(uuid5(NAMESPACE_URL,'sla-local-demo/'+label))
b=uid('branch')
sql=['begin;',f"insert into branches values('{b}','Центральное отделение','База',57.1522,65.5272,'Asia/Yekaterinburg',true) on conflict do nothing;"]
for title,n in [('Диагностика',30),('Установка оборудования',60),('Техническое обслуживание',45)]:
 sql.append(f"insert into services values('{uid(title)}','{title}',null,{n},true) on conflict do nothing;")
today=datetime.now(timezone(timedelta(hours=5))).replace(hour=9,minute=0,second=0,microsecond=0)
for i,name in enumerate(['Инженер 01','Инженер 02']):
 emp="'00000000-0000-4000-8000-000000000003'" if not i else 'null'
 empid=uid(name)
 sql.append(f"insert into couriers values('{empid}','{b}','{name}','',true,now(),{emp}) on conflict do nothing;")
 for day in range(5):
  start=today+timedelta(days=day,hours=i)
  end=start+timedelta(hours=9)
  sid=uid(name+str(start.date()))
  sql.append(f"""insert into courier_shifts select '{sid}','{empid}','{b}','{start.isoformat()}','{end.isoformat()}',15,null,null,'planned'
  where exists(select from couriers where id='{empid}') and not exists(select from courier_shifts where courier_id='{empid}' and start_at<'{end.isoformat()}' and end_at>'{start.isoformat()}') on conflict do nothing;""")
sql.append('commit;')
subprocess.run(['docker','compose','exec','-T','db','psql','-v','ON_ERROR_STOP=1','-U','postgres','-d','dispatch_db'],input='\n'.join(sql).encode(),check=True)
