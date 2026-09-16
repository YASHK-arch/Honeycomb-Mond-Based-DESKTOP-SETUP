# Restore the working script and add enhanced features carefully
$backupPath = "C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1.backup"
$targetPath = "C:\Users\yashk\Documents\Rainmeter\scripts\HoneycombAuto.ps1"

# Find the line numbers
$content = Get-Content $backupPath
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

# Create the new watcher function
$newWatcher = @'
function Start-DesktopWatcher {
    Write-Log "Starting desktop watcher with fast polling (1 second)..."
    
    # Use fast polling for near-instant response
    $pollingInterval = 1  # 1 second for near-instant response
    
    $lastState = @{}
    $script:DebounceQueue = @{}
    $script:DebounceDelay = 500  # milliseconds
    $script:ReconciliationCounter = 0
    
    # Initialize with current state
    Write-Log "Performing initial state capture..."
    $desktopItems = Get-DesktopItems
    foreach ($item in $desktopItems) {
        $lastState[$item.FullName] = @{
            Name = $item.Name
            IsContainer = $item.PSIsContainer
            Extension = $item.Extension
            LastModified = $item.LastWriteTime
        }
    }
    
    Write-Log "Fast polling watcher started. Monitoring Desktop every $pollingInterval second(s)"
    
    # Main polling loop
    try {
        while ($true) {
            Start-Sleep -Seconds $pollingInterval
            
            # Get current desktop state
            $currentItems = Get-DesktopItems
            $currentState = @{}
            
            foreach ($item in $currentItems) {
                $currentState[$item.FullName] = @{
                    Name = $item.Name
                    IsContainer = $item.PSIsContainer
                    Extension = $item.Extension
                    LastModified = $item.LastWriteTime
                }
            }
            
            # Check for new items
            foreach ($itemPath in $currentState.Keys) {
                if (-not $lastState.ContainsKey($itemPath)) {
                    # New item detected
                    $item = Get-Item $itemPath
                    $fileExt = $currentState[$itemPath].Extension
                    
                    # Debounce check
                    if ($script:DebounceQueue.ContainsKey($itemPath)) {
                        $lastTime = $script:DebounceQueue[$itemPath]
                        if ((Get-Date) - $lastTime).TotalMilliseconds -lt $script:DebounceDelay) {
                            continue
                        }
                    }
                    $script:DebounceQueue[$itemPath] = Get-Date
                    
                    Write-Log "New item detected: $($item.Name)"
                    
                    if ($fileExt -in @('.lnk', '.url', '.exe') -or $currentState[$itemPath].IsContainer) {
                        $isPublic = $false
                        Create-HoneycombTile -DesktopItem $item -IsPublic $isPublic
                    }
                } elseif ($lastState[$itemPath].LastModified -ne $currentState[$itemPath].LastModified) {
                    # Item changed
                    $item = Get-Item $itemPath
                    $fileExt = $currentState[$itemPath].Extension
                    
                    # Debounce check
                    if ($script:DebounceQueue.ContainsKey($itemPath)) {
                        $lastTime = $script:DebounceQueue[$itemPath]
                        if ((Get-Date) - $lastTime).TotalMilliseconds -lt $script:DebounceDelay) {
                            continue
                        }
                    }
                    $script:DebounceQueue[$itemPath] = Get-Date
                    
                    Write-Log "Item changed: $($item.Name)"
                    
                    if ($fileExt -in @('.lnk', '.url', '.exe')) {
                        $isPublic = $false
                        Create-HoneycombTile -DesktopItem $item -IsPublic $isPublic
                    }
                }
            }
            
            # Check for deleted items
            foreach ($itemPath in $lastState.Keys) {
                if (-not $currentState.ContainsKey($itemPath)) {
                    Write-Log "Item deleted: $itemPath"
                    
                    $itemName = [System.IO.Path]::GetFileNameWithoutExtension($itemPath)
                    $safeName = Get-SafeSkinName -OriginalName $itemName
                    Remove-HoneycombTile -SkinName $safeName
                    Remove-Position -ItemPath $itemPath
                    
                    # Remove from debounce queue
                    if ($script:DebounceQueue.ContainsKey($itemPath)) {
                        $script:DebounceQueue.Remove($itemPath)
                    }
                }
            }
            
            # Update state
            $lastState = $currentState
            
            # Clean up old debounce entries (older than 10 seconds)
            $now = Get-Date
            $oldEntries = $script:DebounceQueue.Keys | Where-Object {
                ($now - $script:DebounceQueue[$_]).TotalMilliseconds -gt 10000
            }
            foreach ($entry in $oldEntries) {
                $script:DebounceQueue.Remove($entry)
            }
            
            # Run reconciliation every 30 iterations (30 seconds)
            $script:ReconciliationCounter++
            if ($script:ReconciliationCounter -ge 30) {
                Write-Log "Running reconciliation scan..."
                Sync-DesktopToHoneycomb
                $script:ReconciliationCounter = 0
            }
        }
    } finally {
        # Cleanup
        if ($script:InstanceMutex) {
            $script:InstanceMutex.ReleaseMutex()
            $script:InstanceMutex.Dispose()
        }
        Write-Log "Desktop watcher stopped"
    }
}
'@

# Combine
$combined = $head + $newWatcher + $tail
Set-Content -Path $targetPath -Value $combined -Encoding UTF8

Write-Host "File restored with new watcher function"
