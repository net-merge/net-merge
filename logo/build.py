# /// script
# requires-python = ">=3.10"
# dependencies = ["resvg-py==0.2.3", "pillow"]
# ///
"""Makes every icon file in this repository from the SVGs in logo/:  uv run logo/build.py

net-merge/website, net-merge/android and net-merge/dashboard carry copies of these files.
"""
import io
import shutil
from pathlib import Path

import resvg_py
from PIL import Image

logo = Path(__file__).resolve().parent
root = logo.parent


def draw(name, width):
    return Image.open(io.BytesIO(bytes(resvg_py.svg_to_bytes(svg_path=str(logo / f"{name}.svg"), width=width)))).convert("RGBA")


def png(name, width, *to):
    for path in to:
        draw(name, width).save(root / path, optimize=True)


def ico(name, to):
    sizes = [16, 20, 24, 32, 40, 48, 64, 256]  # Windows picks by display scale; each is drawn, not shrunk
    images = [draw(name, s) for s in sizes]
    images[-1].save(root / to, sizes=[(s, s) for s in sizes], append_images=images[:-1])


for size in 16, 32, 48, 64, 128, 256, 512:
    png("icon", size, f"packaging/icons/hicolor/{size}x{size}/apps/net-merge.png")
shutil.copy(logo / "icon.svg", root / "packaging/icons/hicolor/scalable/apps/net-merge.svg")
ico("icon", "packaging/net-merge.ico")
for state in "on", "off":
    png(f"tray-{state}", 32, f"internal/icon/tray-{state}.png")
    ico(f"tray-{state}", f"internal/icon/tray-{state}.ico")
png("icon", 512, "docs/icon.png")
png("icon", 1024, "logo/icon-1024.png")
png("mark", 1024, "logo/mark-1024.png")
for theme in "dark", "light":
    png(f"logo-{theme}", 1018 * 2, f"logo/logo-{theme}.png")
    png(f"logo-wide-{theme}", 1330, f"logo/logo-wide-{theme}.png")
draw("social-preview", 1280).convert("RGB").save(root / "docs/social-preview.png", optimize=True)
