#!/usr/bin/env python3
"""Generate a random valid image and upload it to a profile-photo presigned PUT URL.

AWS SigV4 presigned PUT URLs only expose signed header names in X-Amz-SignedHeaders,
not their values, so the exact Content-Type cannot be parsed directly from the URL.
When content-type is signed, this script tries each supported MIME type
(image/webp, image/jpeg, image/png) with a freshly generated image of that format.
S3 rejects mismatched Content-Type values with HTTP 403 SignatureDoesNotMatch
before storing the object, so only the matching type is uploaded.

Requires Pillow (PIL).
"""

from __future__ import annotations

import argparse
import io
import random
import sys
import urllib.error
import urllib.parse
import urllib.request

try:
    from PIL import Image, ImageDraw
except ImportError:
    sys.exit("error: Pillow is required. Install it with: pip install pillow")

MAX_SIZE_BYTES = 2 << 20
SUPPORTED_FORMATS: tuple[tuple[str, str], ...] = (
    ("image/webp", "WEBP"),
    ("image/jpeg", "JPEG"),
    ("image/png", "PNG"),
)


def parse_args() -> argparse.Namespace:
    parser = argparse.ArgumentParser(
        description="Generate a random image and upload it to a presigned profile-photo PUT URL.",
    )
    parser.add_argument(
        "url",
        help="Presigned PUT URL returned by POST /api/v1/user/profile-photo/upload-url",
    )
    return parser.parse_args()


def validate_url(raw_url: str) -> urllib.parse.SplitResult:
    parsed = urllib.parse.urlsplit(raw_url)
    if parsed.scheme not in ("http", "https") or not parsed.netloc:
        sys.exit(f"error: invalid http/https URL: {raw_url!r}")
    return parsed


def is_content_type_signed(parsed: urllib.parse.SplitResult) -> bool:
    query = urllib.parse.parse_qs(parsed.query)
    signed_headers = query.get("X-Amz-SignedHeaders", [])
    return any(
        "content-type" in (h.strip().lower() for h in value.split(";"))
        for value in signed_headers
    )


def random_color() -> tuple[int, int, int]:
    return (random.randint(0, 255), random.randint(0, 255), random.randint(0, 255))


def generate_random_image(pil_format: str) -> tuple[bytes, int, int]:
    width = random.randint(128, 512)
    height = random.randint(128, 512)

    img = Image.new("RGB", (width, height), random_color())
    draw = ImageDraw.Draw(img)

    for _ in range(random.randint(5, 12)):
        x0 = random.randint(0, width - 1)
        y0 = random.randint(0, height - 1)
        x1 = random.randint(x0, width)
        y1 = random.randint(y0, height)
        if random.random() < 0.5:
            draw.ellipse((x0, y0, x1, y1), fill=random_color())
        else:
            draw.rectangle((x0, y0, x1, y1), fill=random_color())

    buf = io.BytesIO()
    img.save(buf, format=pil_format)
    data = buf.getvalue()
    if not (1 <= len(data) <= MAX_SIZE_BYTES):
        raise RuntimeError(f"generated {pil_format} image size {len(data)} is outside 1..{MAX_SIZE_BYTES} bytes")
    return data, width, height


def put_object(url: str, data: bytes, content_type: str) -> tuple[int, str]:
    req = urllib.request.Request(
        url,
        data=data,
        method="PUT",
        headers={"Content-Type": content_type},
    )
    try:
        with urllib.request.urlopen(req, timeout=30) as resp:
            return resp.status, ""
    except urllib.error.HTTPError as err:
        body = err.read().decode("utf-8", errors="replace").strip()
        return err.code, body


def main() -> int:
    args = parse_args()
    parsed = validate_url(args.url)

    candidates = (
        SUPPORTED_FORMATS
        if is_content_type_signed(parsed)
        else (random.choice(SUPPORTED_FORMATS),)
    )

    last_error = ""
    for content_type, pil_format in candidates:
        data, width, height = generate_random_image(pil_format)
        try:
            status, body = put_object(args.url, data, content_type)
        except urllib.error.URLError as err:
            print(f"error: upload failed: {err.reason}", file=sys.stderr)
            return 1

        if 200 <= status < 300:
            print(f"uploaded {content_type} ({width}x{height}, {len(data)} bytes) -> HTTP {status}")
            return 0

        last_error = f"HTTP {status} for {content_type}"
        if body:
            last_error += f": {body}"

        if status == 403 and (not body or "SignatureDoesNotMatch" in body):
            continue

        print(f"error: {last_error}", file=sys.stderr)
        return 1

    print(
        f"error: presigned URL did not match any supported content type "
        f"({', '.join(ct for ct, _ in SUPPORTED_FORMATS)}). Last response: {last_error}",
        file=sys.stderr,
    )
    return 1


if __name__ == "__main__":
    raise SystemExit(main())
