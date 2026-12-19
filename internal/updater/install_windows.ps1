$ErrorActionPreference = 'Stop'
$installer = $env:REDCAT_INSTALLER
$exe = $env:REDCAT_UPDATE_EXE
$target = Split-Path -Parent $exe
$version = $env:REDCAT_UPDATE_VERSION
$updatingPid = [int]$env:REDCAT_UPDATE_PID
foreach ($name in 'REDCAT_INSTALLER', 'REDCAT_UPDATE_EXE', 'REDCAT_UPDATE_VERSION', 'REDCAT_UPDATE_PID') {
    Remove-Item -LiteralPath "Env:$name"
}
$key = 'HKCU\Software\Microsoft\Windows\CurrentVersion\Uninstall\app.redcat.desktop'
$reg = Join-Path ([Environment]::SystemDirectory) 'reg.exe'
$work = $null
$keepBackup = $false
$restart = $true
try {
    $app = Get-Process -Id $updatingPid -ErrorAction SilentlyContinue
    if ($app -and $app.Path -ieq $exe -and -not $app.WaitForExit(30000)) {
        throw 'RedCat did not exit before the update deadline.'
    }
    $target = (Resolve-Path -LiteralPath $target).Path
    $parent = Split-Path -Parent $target
    $work = Join-Path $parent ('.redcat-backup-' + [guid]::NewGuid())
    New-Item -ItemType Directory -Path $work | Out-Null
    $backup = Join-Path $work 'original'
    Copy-Item -LiteralPath $target -Destination $backup -Recurse
    $registryBackup = Join-Path $work 'uninstall.reg'
    & $reg export $key $registryBackup /y | Out-Null
    if ($LASTEXITCODE -ne 0) { throw 'Could not back up the RedCat uninstall entry.' }
    $keepBackup = $true
    try {
        # NSIS requires /D last and does not accept quotes around its value.
        $setup = Start-Process -FilePath $installer -ArgumentList "/S /D=$target" -WindowStyle Hidden -PassThru
        if (-not $setup.WaitForExit(120000)) {
            Stop-Process -Id $setup.Id -Force
            $setup.WaitForExit()
            throw 'The installer exceeded its time limit.'
        }
        if ($setup.ExitCode -ne 0 -or (Get-Item -LiteralPath $exe).VersionInfo.ProductVersion -ne $version) {
            throw "The installer failed or did not install version $version."
        }
        Start-Process -FilePath $exe -WorkingDirectory $target
        $restart = $false
        $keepBackup = $false
    }
    catch {
        if (Test-Path -LiteralPath $target) {
            Move-Item -LiteralPath $target -Destination (Join-Path $work 'failed')
        }
        Move-Item -LiteralPath $backup -Destination $target
        $keepBackup = $false
        & $reg import $registryBackup | Out-Null
        if ($LASTEXITCODE -ne 0) {
            throw 'Restored the previous app, but could not restore the uninstall entry.'
        }
        throw
    }
}
catch {
    if ($restart) {
        $fallback = $exe
        if ($keepBackup) {
            $fallback = Join-Path $backup 'redcat.exe'
        }
        if ((Test-Path -LiteralPath $fallback -PathType Leaf) -and
            -not (Get-Process redcat -ErrorAction SilentlyContinue | Where-Object Path -eq $fallback)) {
            $env:REDCAT_UPDATE_RECOVERED = '1'
            Start-Process -FilePath $fallback -WorkingDirectory (Split-Path -Parent $fallback)
        }
    }
    Write-Error $_ -ErrorAction Continue
    exit 1
}
finally {
    if ($work -and -not $keepBackup -and (Test-Path -LiteralPath $work)) {
        $resolvedWork = (Resolve-Path -LiteralPath $work).Path
        if ((Split-Path -Parent $resolvedWork) -ieq $parent -and
            (Split-Path -Leaf $resolvedWork) -like '.redcat-backup-*') {
            Remove-Item -LiteralPath $resolvedWork -Recurse -Force -ErrorAction SilentlyContinue
        }
    }
    Remove-Item -LiteralPath $installer -Force -ErrorAction SilentlyContinue
}
