# Honeycomb Color + Transparent Logo Layering

Generated tiles use two independent visual layers:

1. `MeterHex` is the Honeycomb `cpubackground.png` shape. When a custom `#RRGGBB` color is selected, the controller creates `hex.png` from the original asset while preserving its alpha/anti-aliased edge and replacing only RGB with the requested color.
2. `MeterIcon` is drawn above the hex. Transparent PNG areas remain transparent, so the selected logo does not receive the hex color.

Example:

- Hex color: `#DC143C`
- Logo: `Open_Source_*.png`

Result: a crimson Honeycomb hex with the transparent Open Source logo visible over it.

The color is therefore **not** applied as `ImageTint` to the whole tile. This avoids accidentally tinting the logo layer.
