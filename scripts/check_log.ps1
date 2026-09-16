$logPath = Join-Path $env:TEMP "HoneycombAuto.log"
if (Test-Path $logPath) {
    Get-Content $logPath -Tail 50
} else {
    Write-Host "Log file not found at: $logPath"
}
