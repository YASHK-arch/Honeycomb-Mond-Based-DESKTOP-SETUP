# Honeycomb Control Center — Process Guard Fix

This build is based on the uploaded current repository state.

## Fix
- ON/OFF PowerShell commands are launched asynchronously so the Control Center UI thread never waits.
- The running state is set **before** PowerShell starts, preventing double-click races.
- While an action is running, duplicate actions and Customizer access are disabled.
- When Honeycomb ON is running, **Windows Desktop (OFF)** remains enabled so the long-running watcher can be stopped.
- All UI state changes after the worker exits are posted back to the Win32 message loop.
- PowerShell is launched directly as a visible child console instead of through a hidden `Start-Process -Wait` wrapper.

The Rainmeter ON/OFF PowerShell scripts themselves were not modified by this fix.
