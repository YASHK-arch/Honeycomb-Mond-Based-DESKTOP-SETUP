function Start-DesktopWatcher {
    Write-Log "Starting desktop watcher with fast polling (1 second)..."
    
    $pollingInterval = 1
    $lastState = @{}
    $script:DebounceQueue = @{}
    $script:DebounceDelay = 500
    $script:ReconciliationCounter = 0
    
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
    
    try {
        while ($true) {
            Start-Sleep -Seconds $pollingInterval
            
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
            
            foreach ($itemPath in $currentState.Keys) {
                if (-not $lastState.ContainsKey($itemPath)) {
                    $item = Get-Item $itemPath
                    $fileExt = $currentState[$itemPath].Extension
                    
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
                    $item = Get-Item $itemPath
                    $fileExt = $currentState[$itemPath].Extension
                    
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
            
            foreach ($itemPath in $lastState.Keys) {
                if (-not $currentState.ContainsKey($itemPath)) {
                    Write-Log "Item deleted: $itemPath"
                    
                    $itemName = [System.IO.Path]::GetFileNameWithoutExtension($itemPath)
                    $safeName = Get-SafeSkinName -OriginalName $itemName
                    Remove-HoneycombTile -SkinName $safeName
                    Remove-Position -ItemPath $itemPath
                    
                    if ($script:DebounceQueue.ContainsKey($itemPath)) {
                        $script:DebounceQueue.Remove($itemPath)
                    }
                }
            }
            
            $lastState = $currentState
            
            $now = Get-Date
            $oldEntries = $script:DebounceQueue.Keys | Where-Object {
                ($now - $script:DebounceQueue[$_]).TotalMilliseconds -gt 10000
            }
            foreach ($entry in $oldEntries) {
                $script:DebounceQueue.Remove($entry)
            }
            
            $script:ReconciliationCounter++
            if ($script:ReconciliationCounter -ge 30) {
                Write-Log "Running reconciliation scan..."
                Sync-DesktopToHoneycomb
                $script:ReconciliationCounter = 0
            }
        }
    } finally {
        if ($script:InstanceMutex) {
            $script:InstanceMutex.ReleaseMutex()
            $script:InstanceMutex.Dispose()
        }
        Write-Log "Desktop watcher stopped"
    }
}
