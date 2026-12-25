import base64,json
from pathlib import Path
from urllib.request import Request,urlopen
env=dict(l.split('=',1) for l in Path('.env').read_text('utf8').splitlines() if '=' in l)
token=base64.b64encode(('engineer:'+env['TEST_PASSWORD']).encode()).decode()
for path,item in json.loads(Path('contracts/openapi/v1/sla.json').read_text('utf8'))['paths'].items():
 op=item['post']
 if path.endswith('login') or op['x-role']!='engineer':continue
 data=op.get('requestBody',{}).get('content',{}).get('application/json',{}).get('example',{})
 req=Request('http://127.0.0.1:810'+str(op['x-port'])+path,json.dumps(data).encode(),{'Authorization':'Basic '+token,'Content-Type':'application/json'})
 with urlopen(req,timeout=6) as r:
  assert r.headers.get('X-Mock')=='true'
  print(path,json.load(r))
