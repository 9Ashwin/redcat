param([string]$PreviousVersion = '0.2.2')

$ErrorActionPreference = 'Stop'
$repo = Split-Path -Parent $PSScriptRoot
$version = (Get-Content -Raw -LiteralPath (Join-Path $repo 'package.json') | ConvertFrom-Json).version
$package = Join-Path $repo "build/windows-amd64/redcat-setup-$version-amd64.exe"
$root = Join-Path ([IO.Path]::GetTempPath()) ('redcat-windows-smoke-' + [guid]::NewGuid())
New-Item -ItemType Directory -Path $root | Out-Null
$env:REDCAT_STATE_DIR = Join-Path $root 'state'
$key = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\app.redcat.desktop'

function Wait-Desktop([string]$Exe) {
    $deadline = (Get-Date).AddSeconds(45)
    do {
        foreach ($app in (Get-Process redcat -ErrorAction SilentlyContinue | Where-Object Path -eq $Exe)) {
            if ($app.MainWindowHandle -ne 0 -and $app.Responding -and
                (Get-CimInstance Win32_Process -Filter "ParentProcessId=$($app.Id) AND Name='msedgewebview2.exe'")) {
                return $app
            }
        }
        Start-Sleep -Milliseconds 400
    } while ((Get-Date) -lt $deadline)
    throw "RedCat did not open its WebView2 window: $Exe"
}

function Invoke-Update([System.Diagnostics.Process]$App, [string]$ExpectedVersion, [int]$ExitCode) {
    $copy = Join-Path $root "staged-$ExpectedVersion.exe"
    Copy-Item -LiteralPath $package -Destination $copy
    $env:REDCAT_INSTALLER = $copy
    $env:REDCAT_UPDATE_PID = [string]$App.Id
    $env:REDCAT_UPDATE_EXE = $exe
    $env:REDCAT_UPDATE_VERSION = $ExpectedVersion
    $script = Get-Content -Raw -LiteralPath (Join-Path $repo 'internal/updater/install_windows.ps1')
    $encoded = [Convert]::ToBase64String([Text.Encoding]::Unicode.GetBytes($script))
    $helper = Start-Process powershell.exe -ArgumentList '-NoProfile', '-NonInteractive', '-EncodedCommand', $encoded -WindowStyle Hidden -PassThru
    if (-not $App.CloseMainWindow() -or -not $App.WaitForExit(15000)) {
        throw 'RedCat did not close normally'
    }
    if (-not $helper.WaitForExit(150000) -or $helper.ExitCode -ne $ExitCode) {
        throw "Unexpected result from updater for $ExpectedVersion"
    }
    return Wait-Desktop $exe
}

$previousName = "redcat-setup-$PreviousVersion-amd64.exe"
$previous = Join-Path $root $previousName
$base = "https://github.com/9Ashwin/redcat/releases/download/v$PreviousVersion"
Invoke-WebRequest "$base/$previousName" -OutFile $previous
$checksumFile = Join-Path $root 'SHA256SUMS.txt'
Invoke-WebRequest "$base/SHA256SUMS.txt" -OutFile $checksumFile
$entry = Get-Content -LiteralPath $checksumFile | Where-Object { $_.TrimEnd().EndsWith($previousName) }
if (-not $entry -or (Get-FileHash -LiteralPath $previous).Hash -ne ($entry -split '\s+')[0]) {
    throw 'Previous installer checksum mismatch'
}
$setup = Start-Process -FilePath $previous -ArgumentList '/S' -WindowStyle Hidden -Wait -PassThru
if ($setup.ExitCode -ne 0) { throw 'Previous installer failed' }
$exe = Join-Path (Get-ItemProperty -LiteralPath $key).InstallLocation 'redcat.exe'
try {
    Start-Process -FilePath $exe
    $app = Wait-Desktop $exe
    $oldHash = (Get-FileHash -LiteralPath $exe).Hash
    $app = Invoke-Update $app '99.99.99' 1
    if ((Get-FileHash -LiteralPath $exe).Hash -ne $oldHash -or
        (Get-ItemProperty -LiteralPath $key).DisplayVersion -ne $PreviousVersion) {
        throw 'Failed install did not restore the previous version'
    }
    Write-Output 'Rollback reopened the previous WebView2 app.'
    $app = Invoke-Update $app $version 0
    if ((Get-Item -LiteralPath $exe).VersionInfo.ProductVersion -ne $version) {
        throw 'Update did not reopen the new version'
    }
    Write-Output "Updated to $version and reopened WebView2."
}
finally {
    Get-Process redcat -ErrorAction SilentlyContinue | Where-Object Path -eq $exe |
        ForEach-Object { [void]$_.CloseMainWindow() }
}
