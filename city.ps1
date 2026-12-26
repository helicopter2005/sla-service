$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot
$env:GRAPH = 'tyumen'
$env:MOCK = 'false'
foreach ($file in 'addresses.json','roads.json','tyumen.osrm.cell_metrics','metadata.json') {
    if (!(Test-Path -LiteralPath "graphs/tyumen/$file")) { throw "Missing $file. See docs/city.md" }
}
$meta = Get-Content -Raw -Encoding utf8 graphs/tyumen/metadata.json | ConvertFrom-Json
if ((Get-FileHash graphs/tyumen/addresses.json).Hash -ne $meta.index -or
    (Get-FileHash graphs/tyumen/tyumen.osm.pbf).Hash -ne $meta.clip -or
    (Get-FileHash graphs/tyumen/roads.json).Hash -ne $meta.map) {throw 'Graph metadata mismatch'}
python tools/realm.py
if ($LASTEXITCODE) {throw "Realm setup failed"}
$files=@('-f','compose.yaml','-f','compose.sso.yaml')
if ($env:SLA_WEB_ORIGIN) {
    $files+=@('-f','compose.tls.yaml')
}
docker compose @files --profile roads up -d --wait --build
if ($LASTEXITCODE) {throw 'Compose failed'}
$result = Invoke-RestMethod -Method Post -Uri "http://127.0.0.1:8102/v1/suggest" -ContentType 'application/json' -Body '{"query":"12"}'
if ($result.source -ne 'osm') {throw 'City address index unavailable'}
