# Test basic PowerShell syntax
function Test-Function {
    $x = 1
    $y = 2
    return $x + $y
}

$result = Test-Function
Write-Host "Result: $result"
