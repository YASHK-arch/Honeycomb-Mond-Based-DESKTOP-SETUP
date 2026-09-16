# Fix file encoding
$targetPath = "C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1"
$content = Get-Content $targetPath -Raw
$content | Set-Content -Path $targetPath -Encoding UTF8
Write-Host "File encoding fixed"
