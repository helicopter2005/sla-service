$ErrorActionPreference='Stop'
$env:GOOS='linux'
$env:CGO_ENABLED='0'
New-Item -ItemType Directory -Force bin | Out-Null
go build -o ./bin/ ./services/...
if ($LASTEXITCODE) {throw 'Build failed'}
docker compose up -d --wait
if ($LASTEXITCODE) {throw 'Compose failed'}
