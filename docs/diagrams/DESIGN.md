# Trimium Diagram Design Specification (`DESIGN.md`)

Guide for LLM agents creating, editing, and exporting architecture, ER, state-machine, and flowchart diagrams under `docs/diagrams/`.

Every diagram in Trimium-go uses the `.agents/skills/diagram-design/` skill **plus** the project-specific explicit and unwritten rules codified below. Whenever `diagram-design` defaults conflict with this file (most notably **full-page PNG export** and **canonical HTML wrapper**), **this specification wins**.

---

## 1. Repository Artifacts & Naming Convention

Every diagram exists as a matched `<slug>` pair:

- Interactive source: `docs/diagrams/html/<slug>.html`
- Raster snapshot: `docs/diagrams/png/<slug>.png`

Naming & inventory rules:
- Use lowercase kebab-case slugs ending in `-flow`, `-architecture`, `-er`, or `-state` (for example: `app-architecture-request-flow`, `server-ci-architecture`, `mongodb-collections-er`, `session-lifecycle-state`, `signup-flow`, `signin-flow`, `session-refresh-flow`, `reset-password-flow`).
- Never leave HTML-only or PNG-only diagrams; always update both files together.
- Do not hand-edit `docs/DIRECTORY_STRUCTURE.txt` (it is regenerated on CI by `.github/workflows/directory-structure.yml`).

---

## 2. Canonical HTML & CSS Shell

All diagrams share an **editorial light-paper shell** (`#f5f5f5`, zero dark mode, zero drop shadows, zero bordered `.diagram-container` box, zero background dot grid).

Copy this exact `<head>` / `<style>` / outer wrapper verbatim when creating or updating a diagram (do not introduce alternate classes such as `.frame`, `.eyebrow`, `.diagram-meta`, or `min-height: max(100vh, ...)`):

```html
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="UTF-8">
  <meta name="viewport" content="width=device-width, initial-scale=1.0">
  <title><Diagram Title> · Trimium</title>
  <link href="https://fonts.googleapis.com/css2?family=Instrument+Serif:ital@0;1&family=Geist:wght@400;500;600&family=Geist+Mono:wght@400;500;600&family=Noto+Serif:ital@0;1&family=Noto+Sans+KR:wght@400;500;600&family=Noto+Serif+KR:wght@400&family=Noto+Sans+TC:wght@400;500;600&family=Noto+Serif+TC:wght@400&display=swap" rel="stylesheet">
  <style>
    *, *::before, *::after { box-sizing: border-box; margin: 0; padding: 0; }
    :root {
      --color-paper:       #f5f5f5;
      --color-paper-2:     #ececec;
      --color-ink:         #2d3142;
      --color-muted:       #4f5d75;
      --color-soft:        #5a6580;
      --color-rule:        rgba(45, 49, 66, 0.12);
      --color-rule-solid:  #bfc0c0;
      --color-accent:      #bf4520;
      --color-accent-tint: rgba(191, 69, 32, 0.08);
      --color-link:        #2e5aa8;
      --font-sans:         'Geist', system-ui, sans-serif;
      --font-serif:        'Instrument Serif', 'Noto Serif', 'Noto Serif KR', serif;
      --font-mono:         'Geist Mono', ui-monospace, monospace;
    }

    body {
      font-family: var(--font-sans);
      background: var(--color-paper);
      min-height: 100vh;
      padding: 3rem 2rem;
      color: var(--color-ink);
    }

    .container { max-width: 1280px; margin: 0 auto; }

    .header { margin-bottom: 2.5rem; }

    .header-eyebrow {
      font-family: var(--font-mono);
      font-size: 0.66rem;
      font-weight: 500;
      letter-spacing: 0.18em;
      text-transform: uppercase;
      color: var(--color-muted);
      margin-bottom: 0.75rem;
    }

    h1 {
      font-family: var(--font-serif);
      font-size: clamp(1.75rem, 3vw + 1rem, 2.5rem);
      font-weight: 400;
      letter-spacing: -0.02em;
      line-height: 1.1;
      color: var(--color-ink);
      margin-bottom: 0.5rem;
    }

    .subtitle {
      font-family: var(--font-sans);
      font-size: 1rem;
      line-height: 1.55;
      color: var(--color-muted);
      max-width: 68ch;
    }

    .diagram-container {
      width: 100%;
      background: transparent;
      border: none;
      padding: 0;
      overflow-x: auto;
    }

    svg { width: 100%; min-width: 1280px; display: block; }
    @media print {
      .diagram-container { overflow-x: visible; }
      svg { min-width: 0; }
    }

    .footer {
      margin-top: 0.75rem;
      padding-top: 0.75rem;
      border-top: 1px solid rgba(45, 49, 66, 0.10);
      font-family: var(--font-mono);
      font-size: 0.66rem;
      letter-spacing: 0.04em;
      color: var(--color-soft);
      display: flex;
      justify-content: space-between;
      align-items: center;
      flex-wrap: wrap;
      gap: 0.5rem;
    }
  </style>
</head>
<body>
  <div class="container">
    <div class="header">
      <p class="header-eyebrow"><Diagram Type> · <Topic></p>
      <h1><Concise Serif Heading></h1>
      <p class="subtitle"><One-sentence summary anchored to the actual codebase behavior.></p>
    </div>

    <div class="diagram-container">
      <svg viewBox="0 0 1280 720" role="img" aria-labelledby="<slug>-title <slug>-desc">
        ...
      </svg>
    </div>

    <div class="footer">
      <span><Key runtime invariants / counts / flow summary separated by " · "></span>
      <span>SOURCE · <repo-relative file paths></span>
    </div>
  </div>
</body>
</html>
```

### Header & Footer Metadata Contract
- `<title>`: `<Human Title> · Trimium` (always ends with ` · Trimium`).
- `.header-eyebrow`: two-part uppercase tag in the form `<Type> · <Topic>` (for example `Architecture · Request Flow`, `CI · GitHub Actions`).
- `.subtitle`: single clear sentence explaining what happens and why; keep measure between `62ch` and `68ch` (`68ch` in the CSS block).
- `.footer`:
  - **Left `<span>`**: hard technical invariants (`TTLs`, rate limits, counts, end-to-end layering) joined with ` · `.
  - **Right `<span>`**: literal code ground-truth attribution prefixed with `SOURCE · ` followed by repo-relative paths (e.g., `SOURCE · cmd/api & cmd/emailworker`, `SOURCE · .github/workflows/server-ci.yml`). Never fabricate symbol names or file paths.

---

## 3. SVG Root Structure & Strict Paint Order

Every `<svg>` uses exact dimensions `viewBox="0 0 1280 720"` with accessible metadata:

- `role="img"` and `aria-labelledby="<slug>-title <slug>-desc"`
- `<title id="<slug>-title">` and `<desc id="<slug>-desc">` must appear **before** `<defs>`
- `<defs>` defines three standard directional markers (copy the exact marker geometry from `docs/diagrams/html/app-architecture-request-flow.html`):
  - `#arrow` (`#4f5d75` — synchronous / default path)
  - `#arrow-accent` (`#bf4520` — focal / primary outcome path)
  - `#arrow-link` (`#2e5aa8` — external / HTTPS / client ingress path)
- Immediately after `<defs>`, paint the paper canvas:
  `<rect width="100%" height="100%" fill="#f5f5f5"/>`

Render SVG layers in this strict back-to-front paint order:
1. **Paper background**: full-bleed `#f5f5f5` `<rect>`.
2. **Background zones / swimlane bands**: flat containers (`rx="8"`) only when grouping `2+` related nodes. Never place single nodes inside decorative frames.
3. **Connectors**: orthogonal `<path>` / `<line>` segments.
4. **Connector label backing masks & labels**: opaque `#f5f5f5` `<rect>` behind every label sitting near or on a connector line, followed by the uppercase `Geist Mono` label.
5. **Editorial callout** (optional, at most 1): italic serif note + dashed leader + terminal dot.
6. **Node backing masks, node shapes, badges & text**: every non-diamond node draws an opaque `#f5f5f5` backing `<rect>` of identical bounds **directly underneath** its styled `<rect>` so translucent fills (`rgba(...)`) are never tinted by passing connectors or zones.
7. **Legend strip**: bottom divider and legend entries.

---

## 4. Visual Language & Unwritten Rules

### Grid & Complexity Budget
- **4 px coordinate grid**: every `x`, `y`, `width`, `height`, and gap must be divisible by `4`.
  - Allowed box widths/heights: `80, 96, 112, 120, 128, 140, 144, 160, 180, 200, 240, 320` (where compatible with 4 px spacing and `verify_geometry.py`).
  - Standard gaps between nodes: `20, 24, 32, 40, 48`.
- **Complexity ceiling**:
  - Max `9` primary nodes (if a subsystem has more components, group cohesive layers or split into another diagram).
  - Max `12` connectors (`10` transitions for state machines).
  - Max `2` coral accent elements per diagram (in practice `0`–`1` focal node plus its happy-path outcome connector).
  - Max `1` editorial callout (`0` when vertical density is tight, such as `server-ci-architecture`).

### Node Semantics & Styling
Every diagram uses flat fills, crisp `1px`–`1.2px` borders, `0` gradients, `0` drop shadows, and a two-line label anatomy inside nodes (`12px` `Geist` `font-weight="600"` `#2d3142` title + `9px` `Geist Mono` `#4f5d75` sublabel using ` · ` separators for exact symbols, endpoints, TTLs, or collections):

| Semantic Role | Shape & Corner | Fill | Stroke |
| :--- | :--- | :--- | :--- |
| **Standard step / service / layer** | Rect (`rx="8"`) | `#ffffff` | `#2d3142`, `1` |
| **Client / browser / CI trigger** | Rect (`rx="8"`) | `rgba(79, 93, 117, 0.10)` | `#5a6580`, `1` |
| **Store / DB / cache / artifact** | Rect (`rx="8"`) | `rgba(45, 49, 66, 0.05)` | `#4f5d75`, `1` |
| **Out-of-process worker** | Rect (`rx="6"`) | `rgba(45, 49, 66, 0.03)` | `rgba(45, 49, 66, 0.30)`, `1` |
| **Flow start / terminal pill** | Pill (`rx="20"`) | `rgba(45, 49, 66, 0.03)` | `rgba(45, 49, 66, 0.30)`, `1` |
| **Decision gate (flowcharts)** | Diamond (`<polygon>`) | `#ffffff` | `#2d3142`, `1` |
| **Focal outcome / root gate** | Rect (`rx="8"`) | `rgba(191, 69, 32, 0.08)` or `#ffffff` | `#bf4520`, `1.2` |

### Top-Left Tag Badges
When classifying nodes (such as layer roles, stores, HTTP outcomes, or gates), place a rectangular tag badge inside the top-left of the node box (`x+8, y+6` or `x+8, y+8`):
- Shape: `<rect rx="2" height="12" stroke-width="0.8"/>`
- Typography: `7px` `Geist Mono`, uppercase, `letter-spacing: 0.08em`.

### Connectors & Routing
- **Strictly orthogonal**: use rounded `Q` corners (`r = 8`) for bends; never draw raw diagonal arrows across nodes.
- **Bridge hops**: when two orthogonal connectors must cross and rerouting is worse, put an `a 8,8` semicircular hop on the less-important / background connector.
- **Port & corner clearance**: keep parallel ports spaced `>= 12px` apart and bends `>= 8px` away from node corners and adjacent labels.
- **Semantic strokes**:
  - HTTPS / external ingress: `#2e5aa8`, solid `1.2`–`1.4`, `marker-end="url(#arrow-link)"`
  - Sync call / primary step: `#4f5d75`, solid `1.2`, `marker-end="url(#arrow)"`
  - Primary outcome / happy path / critical gate: `#bf4520`, solid `1.4`, `marker-end="url(#arrow-accent)"`
  - Async queue / optional branch / self-reference / retry cycle: `#4f5d75` (or soft muted), `stroke-dasharray="5,4"`, `1.0`
- **Connector labels**: uppercase `8px` `Geist Mono`, max `14` characters, placed `6`–`10px` off the stroke over an opaque `#f5f5f5` mask (`height="12"`, `rx="2"`).

### Editorial Callout (At Most 1 per Diagram)
- Text: `15px` italic `Instrument Serif`, `word-spacing="3"`, ink `#2d3142` or muted `#4f5d75`.
- Leader: curved `<path>` with `stroke-dasharray="4,3"`, `rgba(45, 49, 66, 0.35)`–`0.40`, ending in a filled `<circle r="2" fill="#2d3142"/>` pointing directly at the referenced node or invariant.

### Bottom Legend Strip
- Horizontal hairline divider spanning across `y=632`, `x=40..1240` (keep legend items cleanly within `y=628..684`; `server-ci-architecture.html` uses `y=652`, `x=32..1248` due to vertical job rows).
- Legend title: `8px` `Geist Mono` uppercase `LEGEND` (flowcharts use `LEGEND · SHAPE CARRIES TYPE`).
- Swatch labels: `9px` `Geist`.
- **Self-consistency rule**: render in the legend **only** the shapes, badges, and connector styles that actually appear in that diagram.

---

## 5. Mandatory Verification & PNG Export Workflow

Do **not** consider any diagram edit finished until every step below passes.

### Step 1: Automated Structural & Geometry Audit
Run both scripts from `.agents/skills/diagram-design/`:

```bash
cd .agents/skills/diagram-design
python3 scripts/self_check.py /home/dev/Desktop/MyData/Coding/projects/Trimium-go/docs/diagrams/html/<slug>.html
python3 scripts/verify_geometry.py /home/dev/Desktop/MyData/Coding/projects/Trimium-go/docs/diagrams/html/<slug>.html
```

Both commands must report **0 findings**. Fix any alignment, overlap, clipping, contrast, font-size, or edge-clearance issues directly in the SVG before exporting.

### Step 2: Full-Page PNG Export (Mandatory Trimium Rule)

> **CRITICAL**: Do **not** use `.agents/skills/diagram-design/scripts/export_png.py` for Trimium diagram PNGs. `export_png.py` isolates only `<svg>` and writes a `2560 x 1442` transparent image, stripping the eyebrow, serif `<h1>`, `.subtitle`, and `.footer`.

All Trimium PNGs in `docs/diagrams/png/` must be **2752 x 2046 px, 8-bit RGB, non-interlaced** full-page captures (`viewport={width: 1376, height: 1023}`, `device_scale_factor=2`, `full_page=True`, without `omit_background`) so header, subtitle, SVG, legend, and footer appear together on `#f5f5f5` paper.

Run Playwright directly via stdin (leaving zero scratch scripts in the repository):

```bash
python3 - <<'EOF'
from pathlib import Path
from playwright.sync_api import sync_playwright

slug = "<slug>"
root = Path("/home/dev/Desktop/MyData/Coding/projects/Trimium-go/docs/diagrams")
html_path = root / "html" / f"{slug}.html"
png_path = root / "png" / f"{slug}.png"

with sync_playwright() as p:
    browser = p.chromium.launch()
    page = browser.new_page(viewport={"width": 1376, "height": 1023}, device_scale_factor=2)
    page.goto(html_path.as_uri(), wait_until="load")
    try:
        page.wait_for_load_state("networkidle", timeout=15000)
    except Exception:
        page.evaluate("window.stop()")
    page.evaluate("() => document.fonts.ready")
    page.wait_for_timeout(500)
    page.screenshot(path=str(png_path), full_page=True)
    browser.close()
EOF
```

### Step 3: Post-Export Visual & Dimension Check
1. Confirm exact raster dimensions (`2752 x 2046`, 8-bit RGB, non-interlaced):
   ```bash
   file docs/diagrams/png/<slug>.png
   ```
2. Open the exported PNG (`read_file` / image inspection) and verify visually:
   - Header eyebrow, `Instrument Serif` `<h1>`, `.subtitle`, full SVG diagram, bottom legend, and `.footer` are all visible on `#f5f5f5` paper with crisp margins.
   - No clipped text, missing Google Fonts, overlapping labels, or tinted translucent boxes.
