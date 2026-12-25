"""Read the real plan, optionally submit one event for a selected test order."""
import argparse,base64,json,os
from datetime import datetime,timezone
from pathlib import Path
from urllib.request import Request,urlopen
from uuid import uuid4
parser=argparse.ArgumentParser()
parser.add_argument('--order')
parser.add_argument('--status',choices=['en_route','arrived','in_progress','completed'])
parser.add_argument('--event-id',default=str(uuid4()))
parser.add_argument('--recorded-at',default=datetime.now(timezone.utc).isoformat())
parser.add_argument('--gps',action='store_true')
parser.add_argument('--shift')
parser.add_argument('--lat',type=float,default=57.16)
parser.add_argument('--lon',type=float,default=65.53)
args=parser.parse_args()
env=dict(l.split('=',1) for l in Path('.env').read_text('utf8').splitlines() if '=' in l)
token=base64.b64encode(('engineer:'+env['TEST_PASSWORD']).encode()).decode()
def send(port,path,data):
 url='http://127.0.0.1:'+os.getenv('PORT_PREFIX','81')+port+'/v1/'+path
 req=Request(url,json.dumps(data).encode(),{'Authorization':'Basic '+token,'Content-Type':'application/json'})
 with urlopen(req,timeout=6) as r:return json.load(r)
plan=send('01','plan',{})
print(json.dumps(plan,ensure_ascii=False,indent=2))
event=dict(eventId=args.event_id,recordedAt=args.recorded_at)
if args.status:
 shifts=[s for s in plan['shifts'] if any(j['order']==args.order for j in s['orders'])]
 if not shifts:parser.error('Select an assigned --order')
 shift=shifts[0]
 print(send('01','status',dict(**event,order=args.order,status=args.status,version=shift['version'],shift=shift['shift'])))
if args.gps:
 active=[s for s in plan['shifts'] if s['status']=='active' and (not args.shift or args.shift==s['shift'])]
 if len(active)!=1:parser.error('Select one active --shift')
 print(send('03','gps',dict(**event,shift=active[0]['shift'],latitude=args.lat,longitude=args.lon)))
