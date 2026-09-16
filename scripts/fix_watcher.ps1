$head = Get-Content 'C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1.backup' -TotalCount 907
$tail = Get-Content 'C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1.backup' | Select-Object -Skip 1047
$newFunc = Get-Content 'C:\Users\yashk\Documents\Rainmeter\scripts\new_watcher.ps1'
$combined = $head + $newFunc + $tail
Set-Content 'C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1' -Value $combined
Write-Host "File updated successfully"
