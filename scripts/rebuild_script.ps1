# Rebuild the script with clean watcher function
$targetPath = "C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1"
$content = Get-Content $targetPath

# Find the function boundaries
$startLine = 0
$endLine = 0

for ($i = 0; $i -lt $content.Count; $i++) {
    if ($content[$i] -match "^function Start-DesktopWatcher") {
        $startLine = $i
    }
    if ($startLine -gt 0 -and $content[$i] -match "^function " -and $i -gt $startLine) {
        $endLine = $i
        break
    }
}

Write-Host "Start-DesktopWatcher at line $($startLine + 1), ends at line $endLine"

# Get parts
$head = $content[0..($startLine - 1)]
$tail = $content[$endLine..($content.Count - 1)]

# Read clean watcher
$cleanWatcher = Get-Content "C:\Users\yashk\Documents\Rainmeter\scripts\clean_watcher.ps1"

# Combine and save
$combined = $head + $cleanWatcher + $tail
$combined | Set-Content -Path $targetPath -Encoding UTF8

Write-Host "Script rebuilt. Total lines: $($combined.Count)"
