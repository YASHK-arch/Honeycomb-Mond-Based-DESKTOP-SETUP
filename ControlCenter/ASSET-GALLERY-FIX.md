# Asset Gallery Responsiveness Fix

The Icon Library previously decoded each PNG/JPEG synchronously from `WM_PAINT`.
Opening the gallery forced `UpdateWindow()` to paint immediately, so dozens of
asset thumbnails could be decoded on the UI thread and make the Control Center
appear as **Not Responding**.

The gallery now uses a UI-safe pipeline:

- Asset directory enumeration runs in the background.
- `WM_PAINT` never reads/decodes image files.
- Only visible thumbnails are requested.
- Thumbnail decoding and scaling happen on background workers.
- Completed HBITMAPs are posted back to the gallery window.
- Search only filters the in-memory asset list; it does not rescan the folder or clear the thumbnail cache.
- Failed thumbnail decodes are not retried repeatedly during the same gallery session.
- Picker generations prevent thumbnails from an old/closed picker from being applied to a new picker.
