$errors = $null
$null = [System.Management.Automation.PSParser]::Tokenize((Get-Content 'C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1' -Raw), [ref]$errors)
if ($errors) { 
    Write-Host "Syntax errors found:"
    $errors | Format-Table -AutoSize
} else { 
    Write-Host "No syntax errors" 
}
