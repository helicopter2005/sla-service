import json,sys,subprocess,time
from pathlib import Path
from urllib.request import Request,urlopen
image='ghcr.io/project-osrm/osrm-backend:v5.27.1'
folder=Path('graphs/synthetic').resolve()
if 'prepare' in sys.argv:
 folder.mkdir(parents=True,exist_ok=True)
 xml=['<osm version="0.6">']
 for i,(y,x) in enumerate([(57.1522,65.5272),(57.16,65.53),(57.16,65.54),(57.1522,65.54)],1):
  xml.append(f'<node id="{i}" version="1" lat="{y}" lon="{x}"/>')
 xml.append('<way id="1" version="1"><nd ref="1"/><nd ref="2"/><nd ref="3"/><nd ref="4"/><nd ref="1"/><tag k="highway" v="residential"/><tag k="oneway" v="yes"/></way></osm>')
 (folder/'tyumen.osm').write_text('\n'.join(xml))
 for step in ['osrm-extract -p /opt/car.lua /data/tyumen.osm','osrm-partition /data/tyumen.osrm','osrm-customize /data/tyumen.osrm']:
  subprocess.run(['docker','run','--rm','--network','none','-v',str(folder)+':/data',image,*step.split()],check=True)
 sys.exit()
data=json.loads(Path('contracts/openapi/v1/sla.json').read_text('utf8'))['paths']['/v1/route']['post']['requestBody']['content']['application/json']['example']
def query(path):
 req=Request('http://127.0.0.1:8202/v1/'+path,json.dumps(data).encode(),{'Content-Type':'application/json'})
 with urlopen(req,timeout=6) as res:
  assert not res.headers.get('X-Mock')
  return json.load(res)
r=query('route')['routes'][0]
m=query('matrix')
print(r['geometry'],m)
assert r['geometry']['type']=='LineString'
for unit in ('duration','distance'):
 values=m[unit+'s']
 assert 0<values[0][1]<values[1][0] and abs(values[0][1]-r[unit])<=0.1
print('Route and Table OK')
