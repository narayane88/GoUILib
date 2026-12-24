# GoUILib v2.0.0

A rich, zero-dependency **Web + Desktop Go UI library** with **58 material themes, 303 vector icons (including Social & Brands and Everyday Life), editorial layouts, and automated anti-AI-slop quality audit gates** — plus first-class **English / Hindi (हिन्दी) / Marathi (मराठी)** support.

### Highlights
- **58 Material-Based Themes (`theme/`)**:
  - **50 Crafted Material Themes**: `almanac`, `arcade`, `atelier`, `bloom`, `blueprint`, `broadside`, `brutal`, `carnival`, `cobalt`, `console`, `coral`, `darkroom`, `dose`, `dusk`, `editorial`, `formwork`, `furrow`, `garden`, `grid`, `halftone`, `hedgerow`, `hum`, `ink`, `kiln`, `loom`, `lumen`, `manifesto`, `midnight`, `newsprint`, `overprint`, `pasteup`, `piste`, `refract`, `ribbon`, `rim`, `riso`, `solstice`, `specimen`, `spore`, `sport`, `squeeze`, `sticker`, `studio`, `terminal`, `terrazzo`, `ultraviolet`, `vantage`, `vellum`, `wayfind`, `werkstatt`.
  - **8 Classic Presets**: `light`, `dark`, `high-contrast` (AAA), `nord`, `dracula`, `ocean`, `forest`, `solarized`.
  - **Prompt-Based Theme Dealer**: `theme.DefaultManager.Deal(prompt, 3, exclude...)` recommends fitting materials by keyword, genre, and polarity.
- **Anti-AI-Slop Quality Audit Linter (`audit/` + `cmd/gouilint`)**: Enforces Floor (`FAIL`) and Reflex (`REFLEX`) gates for XSS/URL safety, ARIA labels, `aria-pressed`, unique IDs, `lang` attribute for Devanagari shaping, WCAG AA/AAA contrast across all 14 themes, and EN/HI/MR key parity.
- **Editorial Layout Primitives (`components/layout`)**: `BentoGrid`, `FeatureLedger`, `MetricStrip`, `SplitStudio`, and `Specimen` with tabular numerals and display typography pairings.
- **First-Class Multilingual Support (`en`, `hi`, `mr`)**: 100% key parity across English, Hindi (**हिन्दी**), and Marathi (**मराठी**), Devanagari `locl` shaping hints (`ळ`, `ऱ`, conjuncts), `mr → hi → en` fallback, optional Devanagari digit toggle (`०-९`), and Indian currency formatting (`₹12,45,680`).
- **303 Built-In Scalable Vector Icons (`icons/`)**: Crisp `24×24` SVG icons across **12 categories** including **Social & Brands** (`WhatsApp`, `Facebook`, `Instagram`, `YouTube`, `TwitterX`, `LinkedIn`, `GitHub`, `Telegram`, `Discord`, `Reddit`, `Pinterest`, `Snapchat`, `Spotify`, `Slack`, `TikTok`, `Google`, `Apple`, `Android`, `Microsoft`, `Chrome`, `Amazon`, `Figma`, `Notion`, `ZoomMeet`, etc.) and **Everyday Life** (`Car`, `Bike`, `Bus`, `Train`, `Plane`, `Hospital`, `HeartPulse`, `Pill`, `Stethoscope`, `Coffee`, `Utensils`, `Pizza`, `Gift`, `Lamp`, `Fan`, `Tv`, `Book`, `GraduationCap`, `Hammer`, `Wrench`, `Umbrella`, `Fingerprint`, `IdCard`, and more).
- **Complete Button Catalog (`components/buttons`)** & **Essential UI Suite**: Forms, Navigation, Overlays, Data Display, Composite Pickers (with genre-filterable `ThemeSwatchGrid`), and smooth interaction motion system respecting `prefers-reduced-motion`.
- **Dual Backends**: `render/web` (pure Go `net/http` SSR with design decision stamp comment) and `render/desktop` (standalone OS app window via Edge/Chrome app mode with zero CGo + JSON IPC bridge).

## Installation

```bash
go get github.com/narayane88/GoUILib@v2.0.0
```

Requires Go `1.26+`. Zero external dependencies — no vendoring or `replace` directive needed.

## Quick Start

Run the interactive showcase in **Web mode**:
```bash
go run ./examples/showcase
```

Run the interactive showcase in **Desktop window mode**:
```bash
go run ./examples/showcase --mode=desktop
```

Run the built-in quality & contrast audit linter:
```bash
go run ./cmd/gouilint
```

## Verification
```bash
go vet ./... && go test -v ./... && go build ./...
```

## AI Agent Support
- [AGENTS.md](AGENTS.md) — repo rules for Claude Code, Codex, Cursor, OpenCode, and Antigravity.
- [skills/gouilib/SKILL.md](skills/gouilib/SKILL.md) — reusable agent skill for building GoUILib UIs.
- [AI_USAGE.md](AI_USAGE.md) — complete package map, copy-paste Go patterns, and data-attribute reference.

## Release Notes
See [CHANGELOG.md](CHANGELOG.md) for full release history (`v2.0.0`).
