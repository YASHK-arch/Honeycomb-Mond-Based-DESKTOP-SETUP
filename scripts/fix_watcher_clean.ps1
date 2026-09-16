# Replace the entire Start-DesktopWatcher function with a clean version
$targetPath = "C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1"

# Read the current file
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

Write-Host "Start-DesktopWatcher function found at line $($startLine + 1)"
Write-Host "Next function starts at line $($endLine + 1)"

# Get the parts
$head = $content[0..($startLine - 1)]
$tail = $content[$endLine..($content.Count - 1)]

# Read the clean watcher function
$newWatcher = Get-Content "C:\Users\yashk\Documents\Rainmeter\scripts\clean_watcher.ps1"

# Combine
$combined = $head + $newWatcher + $tail
Set-Content -Path $targetPath -Value $combined -Encoding UTF8

Write-Host "File updated with clean watcher function"
