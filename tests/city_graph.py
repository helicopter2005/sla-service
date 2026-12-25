"""Prepare a fresh OSRM directory from graphs/region.osm.pbf."""
from pathlib import Path
import osmium as osm
import hashlib, json, subprocess, sys, tempfile
from shapely import from_wkb, Point, Polygon, prepare

if __name__ != '__main__':
    raise ImportError('Run city_graph.py as a standalone command')

source=Path('graphs/region.osm.pbf')
folder=Path(tempfile.mkdtemp(prefix='verify-',dir='graphs') if 'verify' in sys.argv else 'graphs/tyumen').resolve()
if 'refresh' in sys.argv:
    folder=Path('graphs/refreshed').resolve()
folder.mkdir(exist_ok=True)
clip=folder/'tyumen.osm.pbf'
if 'refresh' in sys.argv:
    source=Path('graphs/latest.osm.pbf')
    clip=Path('graphs/tyumen/tyumen.osm.pbf')
    old=json.loads(Path('graphs/tyumen/metadata.json').read_text('utf8'))
    if 'index' not in sys.argv or hashlib.sha256(source.read_bytes()).hexdigest()!=old['sha256'] or hashlib.sha256(clip.read_bytes()).hexdigest()!=old['clip']:
        raise SystemExit('Source changed. Rebuild the entire graph in a fresh directory.')
bbox=[65.20,56.98,65.95,57.36]
image='ghcr.io/project-osrm/osrm-backend:v5.27.1'

def digest(path):
    with path.open('rb') as f:
        return hashlib.file_digest(f,'sha256').hexdigest()

if 'index' not in sys.argv:
    if clip.exists():
        raise SystemExit('Use a fresh graph directory')
    ids=osm.IdTracker()
    for node in osm.FileProcessor(source,osm.osm.NODE):
        if bbox[0]<=node.location.lon<=bbox[2] and bbox[1]<=node.location.lat<=bbox[3]:
            ids.add_node(node.id)
    ids.complete_forward_references(source)
    ids.add_relation(2049854)
    ids.complete_backward_references(source)
    with osm.SimpleWriter(str(clip)) as writer:
        osm.apply(str(source),ids.id_filter(),writer)
    print('clip',digest(clip))

factory=osm.geom.WKBFactory()
city=None
for a in osm.FileProcessor(clip).with_areas():
    if a.is_area() and not a.from_way() and a.orig_id()==2049854:
        city=from_wkb(factory.create_multipolygon(a))
assert city is not None
prepare(city)
points={}
ambiguous=set()
for obj in osm.FileProcessor(clip).with_areas():
    if 'addr:housenumber' not in obj.tags:
        continue
    street=obj.tags.get('addr:street')
    if not street or obj.tags.get('addr:city','Тюмень')!='Тюмень':
        continue
    label=' '.join((street+', '+obj.tags['addr:housenumber']).split())
    if obj.is_node():
        p=Point(obj.location.lon,obj.location.lat)
    elif obj.is_area() and not obj.from_way():
        p=from_wkb(factory.create_multipolygon(obj)).representative_point()
    elif obj.is_way() and obj.is_closed() and len(obj.nodes)>=4:
        p=Polygon([(n.lon,n.lat) for n in obj.nodes]).representative_point()
    else:
        continue
    if not city.contains(p):
        continue
    if label in points and p.distance(points[label])>0.001:
        ambiguous.add(label)
    points[label]=p
data={k:dict(longitude=round(p.x,7),latitude=round(p.y,7)) for k,p in sorted(points.items()) if k not in ambiguous}
assert len(data)>1000
(folder/'addresses.json').write_text(json.dumps(data,ensure_ascii=False),'utf8')
print('houses',len(data),'ambiguous',len(ambiguous))
roads=[]
for way in osm.FileProcessor(clip).with_locations().with_filter(osm.filter.KeyFilter('highway')):
    if not way.is_way() or way.tags['highway'] not in {'motorway','primary','secondary','trunk','tertiary','residential','unclassified','living_street','service'}:
        continue
    line=[(round(n.lon,5),round(n.lat,5)) for n in way.nodes]
    if len(line)>1:
        roads.append(line)
(folder/'roads.json').write_text(json.dumps(dict(type='MultiLineString',coordinates=roads),separators=(',',':')))
print('roads',len(roads))
if 'index' not in sys.argv:
    for args in [['extract','-p','/opt/car.lua','/data/tyumen.osm.pbf'],['partition','/data/tyumen.osrm'],['customize','/data/tyumen.osrm']]:
        subprocess.run(['docker','run','--rm','--network','none','-v',str(folder)+':/data',image,'osrm-'+args[0],'-t','2',*args[1:]],check=True,stdin=subprocess.DEVNULL,timeout=300)
meta=dict(source='https://download.openstreetmap.fr/extracts/russia/ural_federal_district/tyumen_oblast-latest.osm.pbf',sha256=digest(source),clip=digest(clip),bbox=bbox,osrm=image,
          profile='car.lua',map=digest(folder/'roads.json'),roads=len(roads),houses=len(data),ambiguous=len(ambiguous),index=digest(folder/'addresses.json'),
          attribution='© OpenStreetMap contributors, ODbL 1.0, https://www.openstreetmap.org/copyright')
(folder/'metadata.json').write_text(json.dumps(meta,indent=2,ensure_ascii=False),'utf8')

if 'verify' in sys.argv:
    expected=json.loads(Path('docs/tyumen-graph.json').read_text('utf8'))
    if meta!=expected:
        raise ValueError('Graph source, clipping or local index differs from reference')
    print('Manifest reproduced',folder)
# Windows + pyosmium 4.4.0 can hang during interpreter teardown after IdTracker.
# All writers are closed, OSRM has exited and metadata has been persisted.
if sys.platform=='win32' and 'index' not in sys.argv:
    sys.stdout.flush()
    sys.stderr.flush()
    # ExitProcess also waits on DLL teardown. Only end this standalone worker.
    import _winapi
    _winapi.TerminateProcess(_winapi.GetCurrentProcess(),0)
