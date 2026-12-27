#!/usr/bin/env python3
"""Generate the Trimium brand logo and favicon files in client_app/public.

The mark is defined once, as SVG path data, and every file is drawn from it:
the SVG sources, the PNG icons and favicons, and favicon.ico. A tile is pure
black (#000000) with a white mark, or pure white (#ffffff) with a black mark,
and has no outline. To change the logo, edit MARK_PATHS and run the script.

Requires ImageMagick 7 (`magick`), which renders the PNG files, and Pillow,
which writes favicon.ico with whole frames for every size.
"""

from __future__ import annotations

import argparse
import shutil
import subprocess
import sys
import tempfile
from pathlib import Path

try:
    from PIL import Image
except ImportError:
    sys.exit("error: Pillow is required. Install it with: pip install pillow")

REPOSITORY_ROOT = Path(__file__).resolve().parents[1]
DEFAULT_OUTPUT_DIRECTORY = REPOSITORY_ROOT / "client_app" / "public"

BLACK = "#000000"
WHITE = "#ffffff"
CANVAS_SIZE = 256.0
TILE_RADIUS_RATIO = 52 / CANVAS_SIZE

BRAND_MARK_SCALE = 1.0
FAVICON_MARK_SCALE = 1.08
TILE_MARK_SCALE = 0.68
APPLE_TOUCH_ICON_MARK_SCALE = 0.625
MASKABLE_ICON_MARK_SCALE = 0.54
TILE_IMAGE_MARK_SCALE = 0.665
WIDE_TILE_IMAGE_MARK_SCALE = 0.615
TILE_MARK_SCALES_BY_MAX_SIZE: tuple[tuple[int, float], ...] = (
    (32, 0.8),
    (48, 0.75),
    (128, 0.7),
)

ICON_FRAME_SIZES = (16, 24, 32, 48, 64)
SUPERSAMPLING = 4
PNG_WRITE_SETTINGS = (
    "-strip",
    "-define",
    "png:exclude-chunks=date",
)

MARK_PATHS = (
    "M 28.00,54.00 A 26.00,26.00 0 0 1 54.00,28.00 L 204.30,28.00 "
    "Q 206.79,28.00 205.03,29.76 L 113.06,121.73 A 18.00,18.00 0 0 1 100.33,127.00 "
    "L 34.00,127.00 Q 28.00,127.00 28.00,121.00 Z",
    "M 28.00,163.00 Q 28.00,157.00 34.00,157.00 L 100.33,157.00 "
    "A 48.00,48.00 0 0 0 134.27,142.94 L 226.24,50.97 Q 228.00,49.21 228.00,51.70 "
    "L 228.00,202.00 A 26.00,26.00 0 0 1 202.00,228.00 L 54.00,228.00 "
    "A 26.00,26.00 0 0 1 28.00,202.00 Z",
)

DARK_TILE = "dark-tile"
LIGHT_TILE = "light-tile"
DARK_SQUARE = "dark-square"
TRANSPARENT = "transparent"
TILE_BACKGROUNDS = (DARK_TILE, LIGHT_TILE)
OPAQUE_BACKGROUNDS = (DARK_SQUARE,)

Asset = tuple[str, int, int, str, str, float]


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Generate the Trimium brand logo and favicon files.",
    )
    parser.add_argument(
        "-o",
        "--output",
        type=Path,
        default=DEFAULT_OUTPUT_DIRECTORY,
        help="Directory that receives the files (default: client_app/public).",
    )
    return parser.parse_args()


def tile_mark_scale(size: int) -> float:
    for max_size, scale in TILE_MARK_SCALES_BY_MAX_SIZE:
        if size <= max_size:
            return scale
    return TILE_MARK_SCALE


def svg_document(inner: str, viewbox: int, pixels: int) -> str:
    return (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {viewbox} {viewbox}" '
        f'width="{pixels}" height="{pixels}">\n'
        f"{inner}"
        f"</svg>\n"
    )


def mark_paths() -> str:
    return "".join(f'\n    <path d="{path}"/>' for path in MARK_PATHS)


def mark_group(
    mark_fill: str | None,
    mark_scale: float,
    attributes: str = "",
) -> str:
    fill = "" if mark_fill is None else f'fill="{mark_fill}"'
    attribute_list = " ".join(part for part in (attributes, fill) if part)
    transform = ""
    if mark_scale != BRAND_MARK_SCALE:
        center = CANVAS_SIZE / 2
        transform = (
            f' transform="translate({center:.2f} {center:.2f}) '
            f'scale({mark_scale:.4f}) translate(-{center:.2f} -{center:.2f})"'
        )
    return f'  <g {attribute_list}{transform}>{mark_paths()}\n  </g>\n'


def mark_svg(mark_fill: str) -> str:
    size = int(CANVAS_SIZE)
    return svg_document(mark_group(mark_fill, BRAND_MARK_SCALE), size, size)


def adaptive_mark_svg(mark_scale: float) -> str:
    style = (
        "  <style>\n"
        f"    .mark {{ fill: {BLACK}; }}\n"
        f"    @media (prefers-color-scheme: dark) {{ .mark {{ fill: {WHITE}; }} }}\n"
        "  </style>\n"
    )
    size = int(CANVAS_SIZE)
    group = mark_group(None, mark_scale, 'class="mark"')
    return svg_document(style + group, size, size)


def tile_svg(tile_fill: str, mark_fill: str) -> str:
    size = int(CANVAS_SIZE)
    radius = CANVAS_SIZE * TILE_RADIUS_RATIO
    rect = (
        f'  <rect x="0.00" y="0.00" width="{size}.00" height="{size}.00" '
        f'rx="{radius:.2f}" fill="{tile_fill}"/>\n'
    )
    return svg_document(rect + mark_group(mark_fill, TILE_MARK_SCALE), size, size)


def vector_assets() -> tuple[tuple[str, str], ...]:
    return (
        ("favicon.svg", adaptive_mark_svg(FAVICON_MARK_SCALE)),
        ("brand/brand-logo.svg", adaptive_mark_svg(BRAND_MARK_SCALE)),
        ("brand/brand-logo-light.svg", mark_svg(BLACK)),
        ("brand/brand-logo-dark.svg", mark_svg(WHITE)),
        ("brand/brand-logo-badge-light.svg", tile_svg(WHITE, BLACK)),
        ("brand/brand-logo-badge-dark.svg", tile_svg(BLACK, WHITE)),
    )


def raster_svg(
    width: int,
    height: int,
    background: str,
    mark_fill: str,
    mark_scale: float,
) -> str:
    inner = ""
    if background in TILE_BACKGROUNDS:
        tile_fill = BLACK if background == DARK_TILE else WHITE
        radius = min(width, height) * TILE_RADIUS_RATIO
        inner += (
            f'  <rect x="0.00" y="0.00" width="{width}.00" height="{height}.00" '
            f'rx="{radius:.2f}" fill="{tile_fill}"/>\n'
        )
    elif background == DARK_SQUARE:
        inner += f'  <rect width="{width}" height="{height}" fill="{BLACK}"/>\n'

    scale = mark_scale * min(width, height) / CANVAS_SIZE
    center_x = width / 2
    center_y = height / 2
    inner += (
        f'  <g fill="{mark_fill}" transform="translate({center_x:.2f} {center_y:.2f}) '
        f'scale({scale:.6f}) translate(-{CANVAS_SIZE / 2:.2f} -{CANVAS_SIZE / 2:.2f})">'
        f"{mark_paths()}\n  </g>\n"
    )
    return inner


def raster_assets() -> tuple[Asset, ...]:
    return (
        ("favicon-16x16.png", 16, 16, DARK_TILE, WHITE, tile_mark_scale(16)),
        ("favicon-32x32.png", 32, 32, DARK_TILE, WHITE, tile_mark_scale(32)),
        ("favicon-48x48.png", 48, 48, DARK_TILE, WHITE, tile_mark_scale(48)),
        ("favicon-96x96.png", 96, 96, DARK_TILE, WHITE, tile_mark_scale(96)),
        ("favicon-128x128.png", 128, 128, DARK_TILE, WHITE, tile_mark_scale(128)),
        ("favicon-196x196.png", 196, 196, DARK_TILE, WHITE, tile_mark_scale(196)),
        ("favicon.png", 512, 512, DARK_TILE, WHITE, tile_mark_scale(512)),
        ("android-chrome-192x192.png", 192, 192, DARK_TILE, WHITE, TILE_MARK_SCALE),
        ("android-chrome-512x512.png", 512, 512, DARK_TILE, WHITE, TILE_MARK_SCALE),
        (
            "apple-touch-icon-120x120.png",
            120,
            120,
            DARK_SQUARE,
            WHITE,
            APPLE_TOUCH_ICON_MARK_SCALE,
        ),
        (
            "apple-touch-icon-152x152.png",
            152,
            152,
            DARK_SQUARE,
            WHITE,
            APPLE_TOUCH_ICON_MARK_SCALE,
        ),
        (
            "apple-touch-icon.png",
            180,
            180,
            DARK_SQUARE,
            WHITE,
            APPLE_TOUCH_ICON_MARK_SCALE,
        ),
        (
            "apple-touch-icon-precomposed.png",
            180,
            180,
            DARK_SQUARE,
            WHITE,
            APPLE_TOUCH_ICON_MARK_SCALE,
        ),
        (
            "maskable-icon-192x192.png",
            192,
            192,
            DARK_SQUARE,
            WHITE,
            MASKABLE_ICON_MARK_SCALE,
        ),
        (
            "maskable-icon-512x512.png",
            512,
            512,
            DARK_SQUARE,
            WHITE,
            MASKABLE_ICON_MARK_SCALE,
        ),
        ("mstile-70x70.png", 70, 70, TRANSPARENT, WHITE, TILE_IMAGE_MARK_SCALE),
        ("mstile-150x150.png", 150, 150, TRANSPARENT, WHITE, TILE_IMAGE_MARK_SCALE),
        (
            "mstile-310x150.png",
            310,
            150,
            TRANSPARENT,
            WHITE,
            WIDE_TILE_IMAGE_MARK_SCALE,
        ),
        (
            "mstile-310x310.png",
            310,
            310,
            TRANSPARENT,
            WHITE,
            TILE_IMAGE_MARK_SCALE,
        ),
        ("brand/brand-logo.png", 1024, 1024, DARK_TILE, WHITE, TILE_MARK_SCALE),
        (
            "brand/brand-logo-badge-light.png",
            1024,
            1024,
            LIGHT_TILE,
            BLACK,
            TILE_MARK_SCALE,
        ),
        (
            "brand/brand-logo-light.png",
            1024,
            1024,
            TRANSPARENT,
            BLACK,
            BRAND_MARK_SCALE,
        ),
        (
            "brand/brand-logo-dark.png",
            1024,
            1024,
            TRANSPARENT,
            WHITE,
            BRAND_MARK_SCALE,
        ),
    )


def render_png(
    inner: str,
    width: int,
    height: int,
    opaque: bool,
    svg_path: Path,
    output_path: Path,
) -> None:
    document = (
        f'<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 {width} {height}" '
        f'width="{width * SUPERSAMPLING}" height="{height * SUPERSAMPLING}">\n'
        f"{inner}"
        f"</svg>\n"
    )
    svg_path.write_text(document, encoding="utf-8")
    command = [
        "magick",
        "-background",
        "none",
        str(svg_path),
        "-filter",
        "Lanczos",
        "-resize",
        f"{width}x{height}!",
        *PNG_WRITE_SETTINGS,
    ]
    if opaque:
        command += ["-alpha", "off", f"PNG24:{output_path}"]
    else:
        command += [f"PNG32:{output_path}"]
    output_path.parent.mkdir(parents=True, exist_ok=True)
    subprocess.run(command, check=True)


def render_asset(asset: Asset, svg_path: Path, output_directory: Path) -> None:
    relative_path, width, height, background, mark_fill, mark_scale = asset
    opaque = background in OPAQUE_BACKGROUNDS
    inner = raster_svg(width, height, background, mark_fill, mark_scale)
    render_png(inner, width, height, opaque, svg_path, output_directory / relative_path)


def write_icon(scratch_directory: Path, output_path: Path) -> None:
    frame_paths: list[Path] = []
    for size in ICON_FRAME_SIZES:
        asset: Asset = (
            f"icon-frame-{size}.png",
            size,
            size,
            DARK_TILE,
            WHITE,
            tile_mark_scale(size),
        )
        render_asset(
            asset,
            scratch_directory / f"icon-frame-{size}.svg",
            scratch_directory,
        )
        frame_paths.append(scratch_directory / asset[0])

    frames = [Image.open(frame_path) for frame_path in frame_paths]
    frames[-1].save(
        output_path,
        format="ICO",
        sizes=[(size, size) for size in ICON_FRAME_SIZES],
        append_images=frames[:-1],
    )


def main() -> int:
    args = parse_args()
    if shutil.which("magick") is None:
        sys.exit(
            "error: ImageMagick 7 is required. Install `magick` and put it on PATH."
        )
    output_directory: Path = args.output

    for relative_path, svg in vector_assets():
        output_path = output_directory / relative_path
        output_path.parent.mkdir(parents=True, exist_ok=True)
        output_path.write_text(svg, encoding="utf-8")

    with tempfile.TemporaryDirectory(prefix="trimium-brand-") as scratch:
        scratch_directory = Path(scratch)
        for index, asset in enumerate(raster_assets()):
            render_asset(
                asset,
                scratch_directory / f"asset-{index}.svg",
                output_directory,
            )
        write_icon(scratch_directory, output_directory / "favicon.ico")

    print(f"Brand assets written to {output_directory}")
    return 0


if __name__ == "__main__":
    sys.exit(main())
