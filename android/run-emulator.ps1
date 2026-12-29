$ErrorActionPreference = 'Stop'
$repositoryRoot = Split-Path -Parent $PSScriptRoot
$tools = Join-Path $repositoryRoot '.deps\android'
$sdk = Join-Path $tools 'sdk'
$image = 'system-images;android-35;google_apis;x86_64'
$avdName = 'SLA_PC'
$serial = 'emulator-5556'
$apk = Join-Path $PSScriptRoot 'app\build\outputs\apk\debug\app-debug.apk'
if (!(Test-Path $apk)) { $apk = Join-Path $PSScriptRoot 'sla-engineer-debug.apk' }
$adb = Join-Path $sdk 'platform-tools\adb.exe'
$emulator = Join-Path $sdk 'emulator\emulator.exe'
$avdManager = Join-Path $sdk 'cmdline-tools\latest\bin\avdmanager.bat'

if (!(Test-Path $apk)) { throw 'Build the APK first using android/build.ps1.' }
if (!(Test-Path $emulator) -or !(Test-Path "$sdk\system-images\android-35\google_apis\x86_64\system.img")) {
    throw 'Install the Android Emulator and the Android 35 Google APIs x86_64 system image in the local SDK.'
}

$localJdk = Get-ChildItem -LiteralPath $tools -Directory -Filter 'jdk-*' -ErrorAction SilentlyContinue | Sort-Object Name -Descending | Select-Object -First 1
if ($localJdk) { $env:JAVA_HOME = $localJdk.FullName }
$env:ANDROID_HOME = $sdk
$env:ANDROID_USER_HOME = Join-Path $tools 'user'
$env:ANDROID_AVD_HOME = Join-Path $tools 'avd'
New-Item -ItemType Directory -Force -Path $env:ANDROID_AVD_HOME | Out-Null

if (!(Test-Path "$env:ANDROID_AVD_HOME\$avdName.ini")) {
    'no' | & $avdManager create avd --name $avdName --package $image --device pixel_6
    if ($LASTEXITCODE -ne 0) { throw 'Unable to create the SLA virtual phone.' }
}

$null = & $adb start-server
$devices = & $adb devices
$started = $null
if (!($devices -match "^$serial\s")) {
    $started = Start-Process -FilePath $emulator -ArgumentList @('-avd', $avdName, '-port', '5556', '-memory', '2560', '-cores', '2', '-gpu', 'host', '-no-audio', '-no-snapshot', '-no-boot-anim', '-skip-adb-auth', '-adb-path', ('"' + $adb + '"'), '-no-direct-adb') -WindowStyle Normal -PassThru -RedirectStandardOutput (Join-Path $tools 'emulator-output.log') -RedirectStandardError (Join-Path $tools 'emulator-error.log')
}

$deadline = (Get-Date).AddMinutes(5)
do {
    Start-Sleep -Seconds 3
    $boot = & $adb -s $serial shell getprop sys.boot_completed 2>$null
    if ($started -and $started.HasExited) { throw 'Emulator exited. Check the emulator logs in .deps/android.' }
} while ($boot -ne '1' -and (Get-Date) -lt $deadline)
if ($boot -ne '1') { throw 'The emulator has not booted. Check the emulator logs in .deps/android.' }
$actualAvd = (& $adb -s $serial emu avd name | Select-Object -First 1).Trim()
if ($actualAvd -ne $avdName) { throw "Port 5556 is occupied by a different emulator: $actualAvd" }

& $adb -s $serial reverse tcp:8100 tcp:8100
& $adb -s $serial reverse tcp:8105 tcp:8105
& $adb -s $serial install -r $apk
if ($LASTEXITCODE -ne 0) { throw 'Unable to install the SLA APK.' }
& $adb -s $serial shell am start -n ru.sla.engineer/.MainActivity
