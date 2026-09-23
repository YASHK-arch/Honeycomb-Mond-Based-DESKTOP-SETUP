# Gallery Responsiveness Fix

The Control Center has no custom hover animation/tracking system. The gallery now explicitly ignores WM_MOUSEMOVE/WM_MOUSELEAVE/WM_MOUSEHOVER so mouse movement never triggers custom work.

Thumbnail decoding is deferred until 160 ms after the user stops resizing, scrolling, searching, or switching back to the gallery. Fast scrolling remains paint-only and draws cached thumbnails/placeholders. When the gallery is inactive, queued thumbnail work is discarded so rapid window switching does not build background work.

Gallery painting reuses a small set of GDI brushes/pens for the entire frame rather than allocating one per tile. This keeps repeated repaint costs bounded.
