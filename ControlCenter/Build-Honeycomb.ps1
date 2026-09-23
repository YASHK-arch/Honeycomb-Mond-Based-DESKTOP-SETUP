# Build-Honeycomb.ps1
# Builds Honeycomb.exe from ControlCenter/main.go
# Requires Go to be installed: https://go.dev/dl/
#
# Usage:
#   .\Build-Honeycomb.ps1
#   .\Build-Honeycomb.ps1 -GoPath "C:\Program Files\Go\bin\go.exe"

param(
    [string]$GoPath = "go"
)

$ErrorActionPreference = "Stop"
$RepoRoot = Split-Path -Parent $PSScriptRoot
$SourceDir = Join-Path $RepoRoot "ControlCenter"
$OutputExe = Join-Path $RepoRoot "Honeycomb.exe"

Write-Host "=== Honeycomb Control Center Builder ===" -ForegroundColor Cyan
Write-Host "Source : $SourceDir"
Write-Host "Output : $OutputExe"

# Verify Go is available
try {
    $goVer = & $GoPath version 2>&1
    Write-Host "Go     : $goVer" -ForegroundColor Green
} catch {
    Write-Host ""
    Write-Host "ERROR: Go not found at '$GoPath'" -ForegroundColor Red
    Write-Host "Download Go from: https://go.dev/dl/" -ForegroundColor Yellow
    Write-Host "After installing, run this script again." -ForegroundColor Yellow
    exit 1
}

# Build with:
#   -H windowsgui   : Windows GUI subsystem - no console window attached to the EXE itself
#   -s -w           : strip debug symbols for a smaller binary
$env:GOOS   = "windows"
$env:GOARCH = "amd64"

Write-Host ""
Write-Host "Building..." -ForegroundColor Cyan
Push-Location $SourceDir
try {
    & $GoPath build -ldflags "-H windowsgui -s -w" -o $OutputExe .
    if ($LASTEXITCODE -ne 0) {
        Write-Host "Build FAILED (exit code $LASTEXITCODE)" -ForegroundColor Red
        exit $LASTEXITCODE
    }
} finally {
    Pop-Location
}

$size = (Get-Item $OutputExe).Length / 1MB
Write-Host "Build SUCCESS: $OutputExe ($([Math]::Round($size,1)) MB)" -ForegroundColor Green
Write-Host ""
Write-Host "Key flags applied:" -ForegroundColor DarkCyan
Write-Host "  -H windowsgui  -> EXE runs as a GUI app (no console window)" -ForegroundColor DarkCyan
Write-Host "  -s -w          -> debug symbols stripped (smaller binary)" -ForegroundColor DarkCyan
