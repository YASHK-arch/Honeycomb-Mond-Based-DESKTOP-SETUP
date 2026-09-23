# Honeycomb Terminal Control

`Honeycomb-Terminal-Control.ps1` is the single terminal-first runtime entry point for Honeycomb. It replaces the runtime role of the Control Center EXE plus the separate ON/OFF controller entry points.

## Run

```powershell
cd C:\Users\yashk\Documents\Rainmeter\scripts
powershell -ExecutionPolicy Bypass -File .\Honeycomb-Terminal-Control.ps1 -Action Menu
```

## Direct commands

```powershell
.\Honeycomb-Terminal-Control.ps1 -Action On
.\Honeycomb-Terminal-Control.ps1 -Action Off
.\Honeycomb-Terminal-Control.ps1 -Action List
.\Honeycomb-Terminal-Control.ps1 -Action Customize
.\Honeycomb-Terminal-Control.ps1 -Action SearchAsset -Query chrome
.\Honeycomb-Terminal-Control.ps1 -Action SetColor -Item "Google Chrome" -Color "#3A86FF"
.\Honeycomb-Terminal-Control.ps1 -Action SetLogo -Item "Google Chrome" -Asset "chrome.png"
.\Honeycomb-Terminal-Control.ps1 -Action Reset -Item "Google Chrome"
.\Honeycomb-Terminal-Control.ps1 -Action Apply -Item "Google Chrome"
.\Honeycomb-Terminal-Control.ps1 -Action Status
.\Honeycomb-Terminal-Control.ps1 -Action Diagnostics
.\Honeycomb-Terminal-Control.ps1 -Action CleanupLegacy
```

## Runtime model

The script contains the runtime logic in one source file:

- Honeycomb ON/OFF/WATCH
- Desktop enumeration and virtual desktop icons
- Windows desktop icon visibility
- Windows Shell icon extraction
- Honeycomb tile generation and stale-tile removal
- Position state
- Asset search / terminal gallery
- Color assignment
- Logo assignment from the asset folder or any image path
- Apply / refresh and reset
- Status and diagnostics

`-Action On` starts one detached copy of this same script with `-Action Watch`. That watcher is the only continuous poller. It performs one initial sync, then polls every 750 ms and only rewrites tiles whose Desktop signature changed. `-Action Off` stops the watcher, reads Rainmeter's saved `WindowX`/`WindowY` values, deactivates the generated tiles, and restores native Windows desktop icons.

The old `HoneycombAuto` and `HoneycombDesktopController` scheduled tasks/processes are explicitly stopped/disabled by the controller to prevent competing watchers.

## Terminal customization flow

`-Action Customize` loads the Desktop item list once, then gives a menu for the selected item. Asset search filters a single asset scan in memory. Changing a color, choosing a logo, or applying/resetting a tile does not launch the watcher and does not re-enumerate the Desktop unless the command explicitly resolves the requested item.
