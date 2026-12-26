$ErrorActionPreference='Stop'
Set-Location $PSScriptRoot
$dest=New-Item -ItemType Directory -Path (Join-Path '.local-sla' (Get-Date -Format 'yyyyMMdd-HHmmss'))
foreach ($db in 'dispatch_db','auth_db','tracking_db','geo_db') {
  $dump="/tmp/$($dest.Name)-$db.dump"
  docker compose exec -T db pg_dump -Fc -U postgres -f $dump $db
  if ($LASTEXITCODE) {throw "Dump failed for $db"}
  docker compose exec -T db pg_restore --list $dump | Out-Null
  if ($LASTEXITCODE) {throw "Invalid dump $db"}
  docker compose cp "db:$dump" "$($dest.FullName)/$db.dump"
  if ($LASTEXITCODE) {throw "Copy failed for $db"}
  docker compose exec -T db unlink $dump
}
Write-Output $dest.FullName
