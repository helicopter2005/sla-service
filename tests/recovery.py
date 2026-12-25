"""Destructive operations are excluded. Restore only to unique test databases."""
from check import run,sql,prefix,call
from pathlib import Path
import os,json,time
from uuid import uuid4

if not (prefix=='87' and os.getenv('GRAPH')=='tyumen' and os.getenv('COMPOSE_PROJECT_NAME','').startswith('slaload_city')):
    raise SystemExit('Use isolated slaload_city')
tag=uuid4().hex[:12]
tables=json.loads(Path('tests/tables.json').read_text('utf8'))

def snapshot(name,expected):
    names=sql(name,"select tablename from pg_tables where schemaname='public' order by 1").splitlines()
    assert sorted(expected)==names
    query=" union all ".join(f"""select '{t}',count(*),md5(coalesce(string_agg(row_to_json(r)::text,chr(10) order by row_to_json(r)::text),'')) from {t} r""" for t in names)
    return sql(name,query+" order by 1"),sql(name,"select obj_description('public'::regnamespace,'pg_namespace')")

def switch(graph):
    os.environ['GRAPH']=graph
    run('--profile','roads','up','-d','--wait','--no-deps','osrm','geo','web')
    time.sleep(3)
    points=[dict(latitude=57.1522,longitude=65.5272),dict(latitude=57.16,longitude=65.53)]
    result=json.loads(call(2,'v1/matrix',data=dict(points=points)))
    source=json.loads(call(2,'v1/suggest',data=dict(query='Респ')))['source']
    print(graph,source,result['distances'][0][1])
    assert source==('osm' if graph=='tyumen' else 'fixture')
    return result

before=switch('tyumen')
try:
    synthetic=switch('synthetic')
    assert before!=synthetic
finally:
    restored=switch('tyumen')
assert restored==before
print('Graph rollback OK')
run('stop','-t','2','web','dispatch','geo','tracking','auth')
try:
    for source,expected in tables.items():
        name=source+'_'+tag
        path='/tmp/'+name+'.dump'
        run('exec','-T','db','pg_dump','-U','postgres','-Fc','-f',path,source)
        run('cp','db:'+path,'bin/'+name+'.dump')
        run('cp','bin/'+name+'.dump','db:'+path+'.copy')
        run('exec','-T','db','createdb','-U','postgres','-O',source.split('_')[0],name)
        sql('postgres','revoke connect on database '+name+' from public')
        run('exec','-T','db','pg_restore','-U','postgres','-e','-1','-d',name,path+'.copy')
        assert snapshot(source,expected)==snapshot(name,expected)
        print(source,len(expected),'tables restored OK')
finally:
    run('--profile','roads','up','-d','--wait')
print('Recovery rehearsal OK')
