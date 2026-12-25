param([Parameter(Mandatory)][ValidatePattern('^[a-zA-Z0-9_-]+$')][string]$Version,
[Parameter(Mandatory)][string]$Source,[Parameter(Mandatory)][string]$Bounds,[Parameter(Mandatory)][string]$Date)
$ErrorActionPreference='Stop'
$dir=(Resolve-Path "./graphs/$Version").Path
$file=Join-Path $dir 'tyumen.osm.pbf'
$image='ghcr.io/project-osrm/osrm-backend:v5.27.1'
if (Get-ChildItem $dir -Filter 'tyumen.osrm*'){throw 'Use a fresh directory'}
$hash=(Get-FileHash $file).Hash
$timer=[Diagnostics.Stopwatch]::StartNew()
foreach ($step in 'osrm-extract -p /opt/car.lua /data/tyumen.osm.pbf','osrm-partition /data/tyumen.osrm','osrm-customize /data/tyumen.osrm'){
 $arguments=$step.Split(' ')
 docker run --rm --network none -v "${dir}:/data" $image @arguments
 if ($LASTEXITCODE){throw $step}
}
@{source=$Source;bounds=$Bounds;date=$Date;sha256=$hash;image=$image;profile='car.lua';seconds=$timer.Elapsed.TotalSeconds;bytes=(Get-ChildItem $dir | Measure-Object Length -Sum).Sum;credit='© OpenStreetMap contributors ODbL'} | ConvertTo-Json | Set-Content "$dir/manifest.json"
