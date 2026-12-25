$ErrorActionPreference='Stop'
$env:GOOS='linux'
$env:CGO_ENABLED='0'
New-Item -ItemType Directory -Force bin | Out-Null
foreach ($service in 'auth','dispatch','geo','tracking') {
 go build -o "./bin/$service-service" "./microservices/$service/cmd/app"
 if ($LASTEXITCODE) {throw 'Build failed'}
}
docker compose up -d --build --wait
if ($LASTEXITCODE) {throw 'Compose failed'}
