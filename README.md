# GoUILib

A rich, zero-dependency **Web + Desktop Go UI library** with:
- **Selection-Based Theme System (8 Presets)**: `light`, `dark`, `high-contrast`, `nord`, `dracula`, `ocean`, `forest`, `solarized` — instant runtime switching, custom token overrides, JSON theme loading, and scoped sub-themes.
- **First-Class Multilingual Support (`en`, `hi`, `mr`)**: English, Hindi (**हिन्दी**), and Marathi (**मराठी**) with Devanagari-safe typography, `lang` OpenType glyph selection (`ळ`, `ऱ`, conjuncts), fallback chain (`mr → hi → en`), optional Devanagari numeral toggle (`०-९`), and Indian currency formatting (`₹12,45,680`).
- **199 Built-In Scalable Vector Icons (`icons/`)**: Crisp `24×24` SVG icons tinted automatically with `currentColor`, organized across 10 categories with live search and custom icon registration.
- **Complete Button Catalog (`components/buttons`)**: Solid, Soft, Outline, Ghost, Link, Gradient, 7 semantic tones, sizes `xs`–`xl`, shapes (`square`, `rounded`, `pill`, `circle`), Icon-Only, Loading/Spinner, Toggle (`aria-pressed`), Copy-to-Clipboard, Split/Dropdown, Button Groups, Segmented Controls, Chips, Upload trigger, and FAB / Extended FAB.
- **Full Essential UI Suite**: Layout, Typography, Forms (including Password toggle, Stepper, Slider, OTP, Rating, ColorPicker, FileDropzone), Navigation (Navbar, Sidebar, Breadcrumbs, Tabs, Pagination, Stepper, TreeView, CommandPalette trigger), Overlays (Modal, Drawer, Alert, Tooltip, Toast, Progress, Spinner, Skeleton), Data Display (Table, List, DescriptionList, Accordion, Timeline, Calendar, Sparkline), and Composite Widgets (`ThemeSelector`, `LanguageSelector`, `IconGallery`).
- **Dual Backends**: `render/web` (standard `net/http` SSR) and `render/desktop` (standalone native OS app window using system WebView/Chromium for accurate Devanagari shaping with zero CGo).

## Installation

```bash
go get github.com/narayane88/GoUILib@v1.1.0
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

Pass `--google-fonts` to optionally load `Noto Sans Devanagari` + `Inter` from Google Fonts (by default GoUILib works 100% offline using high-quality system fonts such as `Nirmala UI` on Windows).

## Running Tests
```bash
go vet ./... && go test -v ./...
```

## AI Assistant Usage Guide
See [AI_USAGE.md](AI_USAGE.md) for a concise, copy-paste-ready package map, minimal Web/Desktop templates, data-attribute runtime reference, and rules for AI coding assistants generating GoUILib UIs.

## Release Notes
See [CHANGELOG.md](CHANGELOG.md) for release history (`v1.1.0`).
