# Restart-AutoHoneycomb.ps1
# Restarts the installed HoneycombAuto watcher without changing Windows desktop icon visibility.
# Use this after updating the watcher script or when the scheduled task is stale.

$ErrorActionPreference = 'Stop'
$taskName = 'HoneycombAuto'

Write-Host 'Restarting HoneycombAuto watcher...'

try { Stop-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue } catch { }
Start-Sleep -Milliseconds 300

try {
    $processes = Get-CimInstance Win32_Process -ErrorAction SilentlyContinue |
        Where-Object {
            $_.Name -in @('powershell.exe','pwsh.exe') -and
            $_.CommandLine -and
            $_.CommandLine -match '(?i)HoneycombAuto\.ps1'
        }

    foreach ($process in @($processes)) {
        try {
            Write-Host "Stopping watcher PID $($process.ProcessId)..."
            Stop-Process -Id ([int]$process.ProcessId) -Force -ErrorAction SilentlyContinue
        } catch { }
    }
} catch { }

Start-Sleep -Milliseconds 700

try {
    Start-ScheduledTask -TaskName $taskName -ErrorAction Stop
    Write-Host 'HoneycombAuto restarted successfully.'
    Write-Host 'The watcher will now follow the Windows Show desktop icons toggle.'
} catch {
    Write-Error "Could not start scheduled task '$taskName': $($_.Exception.Message)"
    exit 1
}
