import base64,json,os,subprocess,sys
from pathlib import Path
from urllib.request import Request,urlopen
from urllib.error import HTTPError

def run(*args):
 return subprocess.check_output(['docker','compose',*args],text=True).strip()
def sql(db,q):
 return run('exec','-T','db','psql','-U','postgres','-d',db,'-Atc',q)
def call(port,path,user='',expected=200,data=None):
 req=Request(f'http://127.0.0.1:{prefix}{port:02d}/'+path,None if path=='ready' else json.dumps(data or {}).encode(),headers={'Content-Type':'application/json'})
 if user:req.add_header('Authorization','Basic '+base64.b64encode((user+':'+password).encode()).decode())
 try:resp=urlopen(req,timeout=6)
 except HTTPError as e:resp=e
 assert resp.status==expected,(path,resp.status,expected)
 print(path,user,resp.status)
 return resp.read()
env=dict(l.split('=',1) for l in Path('.env').read_text('utf8').splitlines() if '=' in l)
password=env['TEST_PASSWORD']
prefix=os.getenv('PORT_PREFIX','81')
if __name__=='__main__':
 for i in range(1,5):assert call(i,'ready')==b'ready'
 assert run('exec','-T','redis','redis-cli','ping')=='PONG'
 good=True
 for db,tables in json.loads(Path('tests/tables.json').read_text('utf8')).items():
  expected={'public.'+t for t in tables}
  found=set(sql(db,"select schemaname||'.'||tablename from pg_tables where schemaname !~ '^pg_' and schemaname <> 'information_schema'").splitlines())
  print(db,len(found),'missing',sorted(expected-found),'extra',sorted(found-expected))
  good &= found==expected
 assert good
 
 for role in ('admin','dispatcher','engineer'):assert json.loads(call(4,'v1/login',role))['Role']==role
 call(1,'v1/plan','dispatcher',403)
 call(3,'v1/position',expected=410)
 sql('auth_db',"update users set is_active=false where login='engineer'")
 try:call(4,'v1/login','engineer',401)
 finally:sql('auth_db',"update users set is_active=true where login='engineer'")
 call(2,'v1/route',expected=400)
 for path,op in json.loads(Path('contracts/openapi/v1/sla.json').read_text('utf8'))['paths'].items():
  spec=op['post']
  assert spec['operationId'] and '503' in spec['responses']
  example=spec.get('requestBody',{}).get('content',{}).get('application/json',{}).get('example')
  if path.endswith(('/activity','/warehouse','/card','/policy','/employees','/fleet-position','/service-zones')):
   call(spec['x-port'],path[1:],'engineer',403,example)
   continue
  if path.endswith('/manage'):
   call(1,path[1:],expected=400,data={})
   continue
  if path.endswith('/position'):
   call(3,'v1/position',expected=410,data=example)
   continue
  if path.endswith(('/gps','/tracking-link','/revoke')):
   call(3,path[1:],'dispatcher' if path.endswith('/gps') else 'engineer',403,example)
   continue
  if path.endswith('/status'):
   call(1,'v1/status','engineer',403,example)
   continue
  if path.endswith('/book'):
   call(1,'v1/book',expected=409,data=example)
   continue
  if path.endswith(('/create','/edit','/optimize','/cancel','/delay','/schedule','/assign','/release')):
   call(1,path[1:],'engineer',403,example)
   continue
  if path.endswith('/issue'):
   call(1,'v1/issue','engineer',403,example)
   continue
  result=json.loads(call(spec['x-port'],path[1:],spec['x-role'],503 if path.endswith('position') else 200,example))
  if '200' in spec['responses']:assert set(spec['responses']['200']['content']['application/json']['schema']['required'])<=result.keys()
 unsafe=subprocess.run(['docker','compose','run','--rm','--no-deps','-e','APP_ENV=production','-e','MOCK=false','auth'],capture_output=True,timeout=15)
 assert unsafe.returncode and b'unsafe profile' in unsafe.stderr
 print('Production local rejected')
