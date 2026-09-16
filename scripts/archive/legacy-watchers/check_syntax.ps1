$content = Get-Content 'C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1' -Raw
$errors = $null
$null = [System.Management.Automation.PSParser]::Tokenize($content, [ref]$errors)

if ($errors) {
    Write-Host "Syntax errors found:"
    $errors | Format-Table Line, Column, Message -AutoSize
} else {
    Write-Host "No syntax errors found"
}
