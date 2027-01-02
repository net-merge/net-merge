# Logo

| File | For |
| --- | --- |
| `mark.svg` | the mark alone, on any background |
| `icon.svg` | the app icon: the mark on a dark tile |
| `logo-dark.svg`, `logo-light.svg` | mark over name, for dark and light backgrounds |
| `logo-wide-dark.svg`, `logo-wide-light.svg` | mark beside name, for dark and light backgrounds |
| `tray-on.svg`, `tray-off.svg` | the tray icon: thicker lines, and lighter blues that show on a dark taskbar |
| `social-preview.svg` | the picture shown with a link |

Change an SVG, then run `uv run logo/build.py`. It makes every PNG and ICO in this repository, so they
always match. The website, the Android app and the dashboard carry copies of these files.
