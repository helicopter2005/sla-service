"""Generate a local realm once. No credentials in Git."""
import secrets,json
from pathlib import Path
root=Path('.local-sla')
root.mkdir(exist_ok=True)
env=dict(line.split('=',1) for line in Path('.env').read_text('utf8').splitlines() if '=' in line)
if 'KC_SECRET' not in env:
    env['KC_SECRET']=secrets.token_urlsafe(36)
    with open('.env','a',encoding='utf8') as f:f.write('\nKC_SECRET='+env['KC_SECRET']+'\n')
roles=['admin','dispatcher','engineer']
realm=dict(realm='sla',enabled=True,sslRequired='none',registrationAllowed=False,bruteForceProtected=True,
           accessTokenLifespan=300,roles={'realm':[{'name':r} for r in roles]},clients=[],users=[])
for client,redirects in [('sla-web',['http://127.0.0.1:8100/admin','http://127.0.0.1:8100/dispatcher']),
                         ('sla-android',['ru.sla.engineer:/callback'])]:
    realm['clients'].append(dict(clientId=client,enabled=True,publicClient=True,protocol='openid-connect',
        standardFlowEnabled=True,directAccessGrantsEnabled=False,redirectUris=redirects,webOrigins=['http://127.0.0.1:8100'] if client=='sla-web' else [],
        attributes={'pkce.code.challenge.method':'S256','post.logout.redirect.uris':'http://127.0.0.1:8100/' if client=='sla-web' else 'ru.sla.engineer:/callback'},
        protocolMappers=[dict(name='sla audience',protocol='openid-connect',protocolMapper='oidc-audience-mapper',config={'included.client.audience':'sla-api','access.token.claim':'true','introspection.token.claim':'true'})]))
realm['clients'].append(dict(clientId='sla-api',protocol='openid-connect',secret=env['KC_SECRET'],publicClient=False,
    directAccessGrantsEnabled=False,standardFlowEnabled=False,serviceAccountsEnabled=False))

for i,r in enumerate(roles,1):
    realm['users'].append(dict(id='00000000-0000-4000-8000-%012d'%i,username=r,firstName=r,lastName='SLA',
       enabled=True,email=r+'@sla.invalid',emailVerified=True,realmRoles=[r,'default-roles-sla'],
       clientRoles={'realm-management':['manage-users','view-realm','query-users','query-clients']} if r=='admin' else {},
       credentials=[dict(type='password',value=env['TEST_PASSWORD'],temporary=False)]))
(root/'sla-realm.json').write_text(json.dumps(realm),'utf8')
