# Extract the part of the script before the problematic icon extraction
$targetPath = "C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1"
$content = Get-Content $targetPath

# Find the problematic Add-Type line
$problematicLine = 0
for ($i = 0; $i -lt $content.Count; $i++) {
    if ($content[$i] -match "Add-Type -TypeDefinition") {
        $problematicLine = $i
        break
    }
}

Write-Host "Problematic Add-Type found at line $($problematicLine + 1)"
Write-Host "Line content: $($content[$problematicLine])"

# Check the context
Write-Host "Context:"
$content[($problematicLine - 5)..($problematicLine + 5)] | ForEach-Object { Write-Host $_ }
