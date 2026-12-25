$ErrorActionPreference = "Stop"
$DriveRoot = Split-Path -Parent $MyInvocation.MyCommand.Path
$BinDir = Join-Path $DriveRoot ".tools\windows-amd64"
$KykloiBin = Join-Path $BinDir "kykloi.exe"
$PandocBin = Join-Path $BinDir "pandoc.exe"

if (-not (Test-Path $KykloiBin)) {
    Write-Error "Error: Kykloi binary for windows-amd64 not found in $BinDir"
    exit 1
}

if (Test-Path $PandocBin) {
    $env:KYKLOI_PANDOC = $PandocBin
}

if (-not $env:KYKLOI_VAULT) {
    $env:KYKLOI_VAULT = $DriveRoot
}

& $KykloiBin @args
