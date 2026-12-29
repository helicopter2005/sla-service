param([switch]$Offline)
$ErrorActionPreference = 'Stop'

$repositoryRoot = Split-Path -Parent $PSScriptRoot
$originalLocation = Get-Location
$temporaryDrive = $null
$environmentNames = @('JAVA_HOME', 'ANDROID_HOME', 'ANDROID_USER_HOME', 'GRADLE_USER_HOME')
$previousEnvironment = @{}
foreach ($name in $environmentNames) { $previousEnvironment[$name] = [Environment]::GetEnvironmentVariable($name, 'Process') }

try {
    # Gradle's Java 17 test worker cannot read its classpath on some Windows paths containing Cyrillic.
    if ($repositoryRoot -match '[^\x00-\x7F]') {
        $usedDrives = (Get-PSDrive -PSProvider FileSystem).Name
        $letter = @('S','T','U','V','W','X','Y','Z') | Where-Object { $_ -notin $usedDrives } | Select-Object -First 1
        if (!$letter) { throw 'No free drive letter for the temporary build path' }
        $drive = "${letter}:"
        & subst.exe $drive $repositoryRoot
        if ($LASTEXITCODE -ne 0) { throw 'Unable to create temporary ASCII build path' }
        $temporaryDrive = $drive
        $repositoryRoot = "$drive\"
    }
    $project = Join-Path $repositoryRoot 'android'
    Set-Location -LiteralPath $repositoryRoot
    $localTools = Join-Path $repositoryRoot '.deps\android'
    $localJdk = Get-ChildItem -LiteralPath $localTools -Directory -Filter 'jdk-*' -ErrorAction SilentlyContinue |
        Where-Object { Test-Path (Join-Path $_.FullName 'bin\jlink.exe') } |
        Sort-Object Name -Descending | Select-Object -First 1
    if ($localJdk) { $env:JAVA_HOME = $localJdk.FullName }
    if (Test-Path (Join-Path $localTools 'sdk\platforms\android-35\android.jar')) {
        $env:ANDROID_HOME = Join-Path $localTools 'sdk'
        $env:ANDROID_USER_HOME = Join-Path $localTools 'user'
        $env:GRADLE_USER_HOME = Join-Path $localTools 'gradle-home'
    }
    $gradle = Join-Path $localTools 'gradle-8.9\bin\gradle.bat'
    if (!(Test-Path -LiteralPath $gradle)) { $gradle = Join-Path $project 'gradlew.bat' }
    $arguments = @('-p', $project, '--no-daemon', '--console=plain', ':app:assembleDebug', ':app:testDebugUnitTest')
    if ($Offline) { $arguments += '--offline' }
    & $gradle @arguments
    if ($LASTEXITCODE -ne 0) { throw 'Android build failed' }
} finally {
    Set-Location -LiteralPath $originalLocation.Path
    foreach ($name in $environmentNames) { [Environment]::SetEnvironmentVariable($name, $previousEnvironment[$name], 'Process') }
    if ($temporaryDrive) { & subst.exe $temporaryDrive /d }
}
Get-Item (Join-Path $PSScriptRoot 'app\build\outputs\apk\debug\app-debug.apk')
