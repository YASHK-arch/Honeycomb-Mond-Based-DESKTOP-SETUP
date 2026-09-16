# Honeycomb Two-Mode Desktop

## Windows -> Honeycomb
Run:
```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "C:\Users\yashk\Documents\Rainmeter\scripts\Honeycomb-Desktop-ON.ps1" -Once
```
This scans the actual Windows Desktop Shell, creates/updates Honeycomb tiles, restores saved coordinates, assigns random free coordinates to new items, and hides native desktop icons.

For continuous watching, omit `-Once`.

## Honeycomb -> Windows
Run:
```powershell
powershell.exe -NoProfile -ExecutionPolicy Bypass -File "C:\Users\yashk\Documents\Rainmeter\scripts\Honeycomb-Desktop-OFF.ps1"
```
This saves the current Rainmeter tile coordinates, deactivates generated tiles, and shows native Windows desktop icons again.

The scripts keep generated tiles and state so the next ON operation can restore positions. Manual Honeycomb/Mond skins are not modified.


## Performance fix
The two-mode watcher uses the physical Desktop folders instead of the slow Shell.Application Desktop COM enumeration. Virtual desktop icons are added from Explorer visibility settings. Initial rendering also avoids redundant Rainmeter deactivate/set-position process launches.
