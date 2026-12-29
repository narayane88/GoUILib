<div align="center">

<img src="docs/hero-banner.svg" alt="GoUILib v4.0.0 — Pure Go Web + Desktop UI Library" width="100%" />

<p>
  <a href="https://github.com/narayane88/GoUILib/releases/latest"><img src="https://img.shields.io/github/v/release/narayane88/GoUILib?color=0ea5e9&label=release&style=flat-square" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" />
  <img src="https://img.shields.io/badge/dependencies-0-16a34a?style=flat-square" alt="Zero Dependencies" />
  <img src="https://img.shields.io/badge/themes-58_WCAG_verified-8b5cf6?style=flat-square" alt="58 Themes" />
  <img src="https://img.shields.io/badge/icons-383_SVG-f59e0b?style=flat-square" alt="383 Icons" />
  <img src="https://img.shields.io/badge/languages-EN_%7C_%E0%A4%B9%E0%A4%BF%E0%A4%A8%E0%A5%8D%E0%A4%A6%E0%A5%80_%7C_%E0%A4%AE%E0%A4%B0%E0%A4%BE%E0%A4%A0%E0%A5%80-ec4899?style=flat-square" alt="EN HI MR" />
</p>

<p>
  <strong>A pure Go Web + Desktop UI library</strong> with <strong>58 selection-based material themes</strong>, <strong>383 scalable vector SVG icons</strong>, <strong>pure-SVG charts</strong>, <strong>smart DataGrid</strong>, <strong>power forms</strong>, <strong>GST Invoice, Chat &amp; Kanban</strong>, <strong>zero-JS partial swaps &amp; SSE streams</strong>, <strong>RTL logical CSS</strong>, <strong>theme exporters</strong>, an <strong>automated quality audit CLI</strong>, and first-class <strong>English / Hindi (हिन्दी) / Marathi (मराठी)</strong> support.
</p>

<p>
  <a href="#releases--install"><strong>Releases &amp; Install</strong></a> ·
  <a href="#live-previews"><strong>Live Previews</strong></a> ·
  <a href="#all-58-theme-colors"><strong>58 Theme Colors</strong></a> ·
  <a href="#303-vector-icons"><strong>303 Vector Icons</strong></a> ·
  <a href="#components--features"><strong>Components</strong></a> ·
  <a href="#quick-start"><strong>Quick Start</strong></a> ·
  <a href="AI_USAGE.md"><strong>AI Guide</strong></a>
</p>

</div>

---

## Releases & Install

Requires **Go `1.26+`**. Zero external dependencies — no vendoring or `replace` directive needed.

```bash
go get github.com/narayane88/GoUILib/v4@v4.0.0
```

| Version | Tag | Install Command | Highlights |
| :--- | :--- | :--- | :--- |
| **Latest** | [`v4.0.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.0.0) | `go get github.com/narayane88/GoUILib/v4@v4.0.0` | **Modular `@layer` CSS**, **`@container` queries**, **`oklch()` tints**, **neutral `layout.Panel` + `layout.ThemedPanel`**, **CI `govulncheck` + asset budgets**, **[`MIGRATION.md`](MIGRATION.md)** |
| Minor | [`v3.1.0`](https://github.com/narayane88/GoUILib/releases/tag/v3.1.0) | `go get github.com/narayane88/GoUILib/v3@v3.1.0` | **Go `/v3` module path**, **external cached assets + `sha384` SRI**, **`OnlyThemes`**, **`CSRFTokenFn`**, **shared `web.Hub` SSE**, **`data-ui-form-swap` / swap modes / debounce / SSE visibility reconnect / `startViewTransition`**, **actionable toasts**, **theme curation**, **server-side `DataGrid`** |
| Patch | [`v3.0.1`](https://github.com/narayane88/GoUILib/releases/tag/v3.0.1) | `go get github.com/narayane88/GoUILib@v3.0.1` | MIT `LICENSE`, fixed `audit` `R01` + added `R09`, `buttons.WithType`, `RenderContext.Density`, Indic glyphs, desktop `Navbar` nowrap |
| Major | [`v3.0.0`](https://github.com/narayane88/GoUILib/releases/tag/v3.0.0) | `go get github.com/narayane88/GoUILib@v3.0.0` | **Reactivity (`data-ui-swap` + SSE `web.Stream`)**, **`forms.Validate`**, **GST `InvoiceCard` + UPI QR**, **`ChatThread`**, **`KanbanBoard`**, **`RelativeTime` & `CountdownTimer`**, **`SpotlightTour`**, **RTL logical CSS**, **Indic hooks (`gu`/`bn`/`ta`/`te`/`kn`)**, **theme exporters & hashed static bundler**, **CI workflow** |
| Feature | [`v2.4.0`](https://github.com/narayane88/GoUILib/releases/tag/v2.4.0) | `go get github.com/narayane88/GoUILib@v2.4.0` | **Pure-SVG Charts** (`BarChart`, `LineChart`, `DonutChart`, `RadialGauge`, `Heatmap`, `MeterBar`), **Smart `DataGrid`** (search, sort, filter, bulk select, CSV export), **Power Forms** (`Combobox`, `TagInput`, `DateRangePicker`, `PasswordStrengthMeter`, `FormWizard`, `SignaturePad`, `DualRangeSlider`) |
| Feature | [`v2.3.0`](https://github.com/narayane88/GoUILib/releases/tag/v2.3.0) | `go get github.com/narayane88/GoUILib@v2.3.0` | **383 SVG icons (15 categories)**, **`AppShell`**, **`CommandPalette` (`Ctrl+K`)**, **`SkipLink`**, **`UserMenu`**, **`NotificationCenter`**, **`DensitySwitcher`**, **CSP nonces**, **System (Auto) theme**, **focus trap & roving arrow nav**, **forced-colors & print CSS** |
| Patch | [`v2.2.1`](https://github.com/narayane88/GoUILib/releases/tag/v2.2.1) | `go get github.com/narayane88/GoUILib@v2.2.1` | Fixed mobile BentoGrid/Ledger wrapping, tablist wrapping (`320px`/`390px`), and bottom-sheet z-index isolation |
| Feature | [`v2.2.0`](https://github.com/narayane88/GoUILib/releases/tag/v2.2.0) | `go get github.com/narayane88/GoUILib@v2.2.0` | **9-principle UI & motion craft**: pulse to confirm, grow same element, blur icon swaps, rubber-band scroll edges, mask reveals, staged focus, Fitts expanded hit pads, Hick progressive disclosure & Doherty `<160ms` feedback |
| Feature | [`v2.1.0`](https://github.com/narayane88/GoUILib/releases/tag/v2.1.0) | `go get github.com/narayane88/GoUILib@v2.1.0` | **Full device responsiveness (`320px`–`4K`)**, **virtual keyboard auto-adjust engine**, **`LanguageIconMenu` &amp; `ThemeIconMenu`**, hamburger drawer `Navbar`, `BottomNav`, `ResponsiveSidebar`, `ResponsiveGrid`, `Table.StackOnMobile`, and `G08`/`R07`/`R08` audit gates |
| Major | [`v2.0.0`](https://github.com/narayane88/GoUILib/releases/tag/v2.0.0) | `go get github.com/narayane88/GoUILib@v2.0.0` | **58 material themes**, **303 SVG icons** (Social &amp; Brands + Everyday Life), editorial layouts (`BentoGrid`, `FeatureLedger`, `MetricStrip`, `SplitStudio`), `theme.Deal()`, `audit/` + `cmd/gouilint`, dynamic polarity toggle, `AGENTS.md` &amp; `SKILL.md` |
| Fix | [`v1.1.0`](https://github.com/narayane88/GoUILib/releases/tag/v1.1.0) | `go get github.com/narayane88/GoUILib@v1.1.0` | Clean single outer `:focus-visible` ring on icon/addon inputs, focus icon tinting, `PasswordInput` prop parity |
| Module | [`v1.0.1`](https://github.com/narayane88/GoUILib/releases/tag/v1.0.1) | `go get github.com/narayane88/GoUILib@v1.0.1` | Public Go module path `github.com/narayane88/GoUILib` (install directly without `replace`) |
| Initial | [`v1.0.0`](https://github.com/narayane88/GoUILib/releases/tag/v1.0.0) | [View Release](https://github.com/narayane88/GoUILib/releases/tag/v1.0.0) | 8 preset themes, 199 SVG icons, EN/HI/MR i18n, complete buttons &amp; UI suite, click/select animations, Web + Desktop backends |

---

## Live Previews

| Pure-SVG Charts — Cobalt Theme (Zero JS Libs) | Smart DataGrid &amp; Power Forms — Studio Theme |
| :---: | :---: |
| <img src="docs/screenshots/v3-charts.png" alt="GoUILib v3.0 Pure-SVG BarChart, Area LineChart, DonutChart, RadialGauge, Heatmap and MeterBar" width="100%" /> | <img src="docs/screenshots/v3-datagrid.png" alt="GoUILib v3.0 Smart DataGrid with search, sort, filter pills, CSV export and Combobox/TagInput" width="100%" /> |
| `BarChart`, `LineChart` (area), `DonutChart`, `RadialGauge`, `Heatmap` &amp; `MeterBar` | Instant search, `aria-sort`, status filters, CSV export, `Combobox`, `TagInput`, `PasswordStrengthMeter` &amp; `DualRangeSlider` |

<div align="center">
  <img src="docs/screenshots/v3-platform.png" alt="GoUILib v3.0 Platform showing GST InvoiceCard with UPI QR, ChatThread, KanbanBoard, Partial Swap & CountdownTimer in Dracula theme" width="100%" />
  <br />
  <sub><em>Dracula theme — GST <code>InvoiceCard</code> (INR + CGST/SGST + UPI QR), <code>ChatThread</code> (read receipts &amp; typing dots), <code>KanbanBoard</code>, live partial swap &amp; <code>CountdownTimer</code></em></sub>
</div>

<br />

| Studio Theme — Editorial Craft &amp; Audit | Dracula Theme — Marathi Buttons (`मराठी`) |
| :---: | :---: |
| <img src="docs/screenshots/studio-editorial.png" alt="Studio theme showing MetricStrip, FeatureLedger, and Theme Dealer & Audit" width="100%" /> | <img src="docs/screenshots/dracula-marathi-buttons.png" alt="Dracula theme showing all button types in Marathi Devanagari" width="100%" /> |
| Hairline `MetricStrip`, `FeatureLedger`, `BentoGrid`, and live WCAG + i18n quality gate status | Semantic tone buttons, sizes, shapes, loading, copy, toggle, split, segmented, chips &amp; FAB in **मराठी** |

<div align="center">
  <img src="docs/screenshots/blueprint-icons.png" alt="Blueprint theme showing data table, calendar, accordion, and Everyday Life vector icons" width="100%" />
  <br />
  <sub><b>Blueprint Theme</b> — Data Table (<code>₹</code> Indian numbering), localized Calendar, Accordion, single polarity toggle icon, and filterable <b>303 Vector Icon Gallery</b></sub>
</div>

---

## All 58 Theme Colors

Every single theme in `theme.DefaultManager` passes programmatic **WCAG AA contrast verification** (`>= 4.5:1`; **`high-contrast` targets AAA `>= 7.0:1`**). Switch live via `data-theme="<id>"`, filter by genre, search by keyword, or let `theme.DefaultManager.Deal(prompt, 3)` recommend matching materials automatically.

<div align="center">
  <img src="docs/themes-palette.svg" alt="All 58 GoUILib material theme color palettes organized by genre" width="100%" />
</div>

> **Customize or extend any theme** in Go with `theme.DefaultManager.Extend(baseID, newID, newName, mutate)` or load custom palettes from JSON with `theme.DefaultManager.LoadJSON(data)`. Regenerate this exact palette SVG anytime with `go run ./cmd/gouidoc`.

---

## 303 Vector Icons

Crisp `24×24` scalable inline SVG icons across **12 categories**, automatically tinted with `currentColor` to match every theme and button state. Includes **28 Social &amp; Brands** icons and **76 Everyday Life** icons plus full UI/navigation/action/finance/editor sets.

<div align="center">
  <img src="docs/icons-showcase.svg" alt="GoUILib 303 vector icons showcase featuring Social & Brands and Everyday Life icons" width="100%" />
</div>

| Category | Count | Examples |
| :--- | :---: | :--- |
| **Social &amp; Brands** | `28` | `WhatsApp`, `Facebook`, `Instagram`, `YouTube`, `TwitterX`, `LinkedIn`, `GitHub`, `Telegram`, `Discord`, `Reddit`, `Pinterest`, `Snapchat`, `Spotify`, `Slack`, `TikTok`, `Threads`, `Twitch`, `Google`, `Apple`, `Android`, `Microsoft`, `Chrome`, `Amazon`, `Figma`, `Notion`, `Dribbble`, `ZoomMeet`, `GitLab` |
| **Everyday Life** | `76` | `Car`, `Bike`, `Bus`, `Train`, `Plane`, `Ship`, `Truck`, `Fuel`, `Parking`, `Map`, `Hospital`, `HeartPulse`, `Pill`, `Stethoscope`, `Coffee`, `Utensils`, `Pizza`, `Cake`, `Store`, `Gift`, `Ticket`, `Lamp`, `Fan`, `Tv`, `Bed`, `Sofa`, `Book`, `GraduationCap`, `Briefcase`, `Hammer`, `Wrench`, `Umbrella`, `CloudRain`, `Leaf`, `Watch`, `Fingerprint`, `IdCard` |
| **Navigation &amp; Arrows** | `26` | `Arrow*`, `Chevron*`, `Home`, `Menu`, `Compass`, `Maximize`, `Minimize`, `ExternalLink` |
| **Actions &amp; CRUD** | `24` | `Plus`, `Minus`, `Edit`, `Trash`, `Save`, `Copy`, `Clipboard`, `Undo`, `Redo`, `Refresh`, `Filter`, `Search` |
| **Status &amp; Feedback** | `20` | `Check`, `CheckCircle`, `XCircle`, `Info`, `AlertTriangle`, `ShieldCheck`, `Star`, `Heart`, `Bell`, `Sparkles` |
| **Files &amp; Transfer** | `20` | `File`, `FileText`, `FileCode`, `Folder`, `Upload`, `Download`, `CloudUpload`, `Database`, `Archive` |
| **Users &amp; Auth** | `21` | `User`, `Users`, `Lock`, `Unlock`, `Key`, `Eye`, `EyeOff`, `Mail`, `Send`, `Phone`, `Globe`, `Languages` |
| **UI Controls &amp; Theme** | `24` | `Sun`, `Moon`, `Palette`, `Contrast`, `Settings`, `Sliders`, `Grid`, `Calendar`, `Clock`, `Monitor`, `Smartphone` |
| **Media &amp; Controls** | `14` | `Play`, `Pause`, `Stop`, `Volume`, `Mic`, `Camera`, `Video`, `Music`, `Headphones`, `Radio` |
| **Editor &amp; Formatting** | `15` | `Bold`, `Italic`, `Underline`, `Align*`, `List`, `Code`, `Terminal`, `Link`, `Quote` |
| **Commerce &amp; Finance** | `17` | `Rupee` (`₹`), `Dollar`, `Euro`, `Wallet`, `CreditCard`, `Bank`, `Receipt`, `ShoppingCart`, `TrendingUp`, `BarChart` |
| **System &amp; Misc** | `18` | `Wifi`, `Battery`, `Cpu`, `Server`, `Printer`, `QrCode`, `MapPin`, `Rocket`, `Trophy`, `Zap`, `Bug`, `GitBranch` |

---

## Components & Features

| Package | What's Inside |
| :--- | :--- |
| **`core`** | `Node`, `NodeFunc`, `RenderContext`, `H`, `Text` (XSS-safe), `Raw`, `SafeURL`, `Fragment`, `If`/`IfElse`, `Map`, `Attrs`, `Classes`, `EventBinding`, pluggable `Renderer` |
| **`theme`** | **58 themes** (50 material + 8 classic), `Genre`, `Posture`, `SurfacePattern`, `Deal(prompt, count, exclude...)`, `ByGenre`, `AuditContrast`, `Extend`, `LoadJSON`, `EmitAllCSS` |
| **`i18n`** | **English (`en`)**, **Hindi (`hi`, हिन्दी)**, **Marathi (`mr`, मराठी)** — 100% key parity, `mr → hi → en` fallback, Devanagari `locl` shaping (`ळ`, `ऱ`, conjuncts), `०-९` numeral toggle, `FormatINR` (`₹12,45,680`), `FormatDate` |
| **`icons`** | **303** vector SVG icons across 12 categories, `Render`, `SVG`, `Search`, `ByCategory`, custom `Register` |
| **`components/buttons`** | `Solid`, `Soft`, `Outline`, `Ghost`, `Link`, `Gradient`, 7 semantic tones, sizes `xs`–`xl`, shapes (`square`/`rounded`/`pill`/`circle`), `Icon`, `Loading`, `Toggle`, `Copy`, `Upload`, `SplitButton`, `Group`, `SegmentedControl`, `ChipButton`, `ThemeToggleButton`, `CloseButton`, `FAB` / Extended FAB |
| **`components/layout`** | `Container`, `Section`, `HStack`, `VStack`, `Grid`, `AutoGrid`, `Card`, `Panel`, `Divider`, `SplitPane`, plus editorial layouts: **`BentoGrid`**, **`FeatureLedger`**, **`MetricStrip`**, **`SplitStudio`**, **`Specimen`** |
| **`components/typography`** | `Heading`, `Text`, `Muted`, `Caption`, `Label`, `Code`, `CodeBlock`, `Blockquote`, `Kbd`, `Badge`, `DotBadge`, `Tag`, `Avatar` (Devanagari-safe initials), `AvatarGroup`, `Stat`, `EmptyState` |
| **`components/forms`** | `FormField`, `TextInput`, `PasswordInput` (show/hide + clean focus ring), `SearchInput`, `NumberInput`, `Textarea`, `Select`, `Checkbox`, `RadioGroup`, `Switch`, `Slider`, `ColorPicker`, `FileDropzone`, `OTPInput`, `Rating`, `Fieldset` |
| **`components/navigation`** | `Navbar`, `Sidebar`, `Breadcrumbs`, `Tabs` (`line`/`pill`/`boxed`), `Pagination`, `Stepper`, `Link`, `TreeView`, `CommandPaletteTrigger` (`Ctrl+K`) |
| **`components/overlays`** | `Alert`, `Modal`, `Drawer`, `Tooltip`, `ToastContainer`, `ToastTrigger`, `ProgressBar`, `Spinner`, `Skeleton` |
| **`components/data`** | `Table`, `List`, `DescriptionList`, `Accordion`, `Timeline`, `Sparkline`, `CalendarMonth` |
| **`components/composite`** | `ThemeSelectDropdown`, `ThemeSwatchGrid` (genre pills + live search), `LanguageSelector`, `DigitsToggle`, `IconGallery` (category pills + live search + click-to-copy) |
| **`render/web`** | Pure Go `net/http` SSR renderer with persistent theme/lang/digits cookies &amp; CSS design decision stamp comment |
| **`render/desktop`** | Standalone OS app window launcher (Edge/Chrome `--app` mode, zero CGo) with `/__goui/action` JSON IPC bridge |
| **`audit` + `cmd/gouilint`** | Automated Floor (`FAIL`) &amp; Reflex (`REFLEX`) linter checking XSS/URL safety, ARIA labels, `aria-pressed`, duplicate IDs, `lang` attribute, WCAG contrast on all 58 themes, and EN/HI/MR key parity |
| **`assets`** | Embedded CSS + zero-dependency JS runtime with **click ripples**, **selection spring pops**, **star rating cascade**, **modal/drawer/tab transitions**, and `prefers-reduced-motion: reduce` |

---

## Quick Start

### Run the Interactive Showcase
```bash
# Web mode (http://localhost:8080)
go run ./examples/showcase

# Desktop window mode (standalone OS window, zero CGo)
go run ./examples/showcase --mode=desktop

# Optional: load Noto Sans Devanagari + Inter from Google Fonts
go run ./examples/showcase --google-fonts
```

### Minimal Web App Example
```go
package main

import (
	"log"
	"net/http"

	"github.com/narayane88/GoUILib/components/buttons"
	"github.com/narayane88/GoUILib/components/composite"
	"github.com/narayane88/GoUILib/components/layout"
	"github.com/narayane88/GoUILib/core"
	"github.com/narayane88/GoUILib/i18n"
	"github.com/narayane88/GoUILib/icons"
	"github.com/narayane88/GoUILib/render/web"
	"github.com/narayane88/GoUILib/theme"
)

func main() {
	// Automatically pick a fitting material theme
	recommended := theme.DefaultManager.Deal("fintech ledger developer", 1)
	theme.DefaultManager.SetDefault(recommended[0].Theme.ID)

	r := web.New()
	http.HandleFunc("/", r.Handler(
		func(ctx *core.RenderContext) string { return "My App" },
		func(ctx *core.RenderContext) core.Node {
			return layout.Container("lg",
				layout.MetricStrip([]layout.StripMetric{
					{Value: i18n.FormatINR(1245680, ctx.DevanagariDigits), Label: "Revenue"},
					{Value: "383", Label: "Vector Icons"},
				}),
				layout.HStack(layout.StackProps{Wrap: true, Gap: "0.75rem"},
					composite.LanguageSelector(i18n.DefaultCatalog, "pills"),
					composite.ThemeSelectDropdown(theme.DefaultManager, ctx.Theme()),
					buttons.Primary(ctx.T("action.save", "Save"), buttons.WithIcon(icons.Save)),
					buttons.Outline("WhatsApp", buttons.WithIcon(icons.WhatsApp)),
				),
			)
		},
	))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Verification & Tooling
```bash
# Vet, test, and build all packages
go vet ./... && go test -v ./... && go build ./...

# Run automated WCAG contrast, i18n parity & HTML quality audit
go run ./cmd/gouilint

# Regenerate docs/*.svg directly from live themes & icons
go run ./cmd/gouidoc
```

---

## AI Agent Support
- **[AGENTS.md](AGENTS.md)** — repository rules for Claude Code, Codex, Cursor, OpenCode, and Antigravity.
- **[skills/gouilib/SKILL.md](skills/gouilib/SKILL.md)** — drop-in agent skill for generating high-craft GoUILib UIs.
- **[AI_USAGE.md](AI_USAGE.md)** — complete package map, copy-paste patterns, and interactive `data-ui-*` reference.
- **[CHANGELOG.md](CHANGELOG.md)** — full release history (`v1.0.0` → `v4.0.0`).
- **[MIGRATION.md](MIGRATION.md)** — `v3` → `v4` upgrade guide.
- **[LICENSE](LICENSE)** — MIT License.

---

## Browser Support Matrix

| Browser / Platform | Minimum Version | Notes |
| :--- | :--- | :--- |
| Chrome / Edge (Chromium) | 111+ | Full support (`dvh`, `visualViewport`, `color-mix()`, `forced-colors`) |
| Firefox | 113+ | Full support incl. Devanagari OpenType glyph shaping |
| Safari / iOS Safari | 16.4+ | Full support incl. safe-area insets & `interactive-widget` fallback |
| Android WebView / Chrome | 111+ | Full touchscreen & virtual keyboard auto-scroll support |
| Desktop (`render/desktop`) | Edge / Chrome `--app` | Zero CGo standalone window launcher |

## SemVer & Deprecation Policy
- **Patch (`v3.0.x`)**: Bug fixes, accessibility improvements, audit refinements, and repo hygiene — zero breaking changes.
- **Minor (`v3.x.0`)**: Additive components, options, themes, icons, and runtime helpers — backwards compatible.
- **Major (`vx.0.0`)**: Batched API cleanup and modern CSS architecture changes, always shipped with a `MIGRATION.md` guide and at least one minor release deprecation notice where practical.
