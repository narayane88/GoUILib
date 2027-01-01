<div align="center">

<img src="docs/hero-banner.svg" alt="GoUILib v4.8.0 — Pure Go Web + Desktop UI Library" width="100%" />

<p>
  <a href="https://github.com/narayane88/GoUILib/releases/latest"><img src="https://img.shields.io/github/v/release/narayane88/GoUILib?color=0ea5e9&label=release&style=flat-square" alt="Latest Release" /></a>
  <img src="https://img.shields.io/badge/Go-1.26+-00ADD8?style=flat-square&logo=go&logoColor=white" alt="Go 1.26+" />
  <img src="https://img.shields.io/badge/dependencies-0-16a34a?style=flat-square" alt="Zero Dependencies" />
  <img src="https://img.shields.io/badge/themes-58_WCAG_verified-8b5cf6?style=flat-square" alt="58 Themes" />
  <img src="https://img.shields.io/badge/icons-411_SVG-f59e0b?style=flat-square" alt="411 Icons" />
  <img src="https://img.shields.io/badge/CSS-28.8_KB_gzip-38bdf8?style=flat-square" alt="CSS 28.8 KB gzip" />
  <img src="https://img.shields.io/badge/JS-21.9_KB_gzip-a78bfa?style=flat-square" alt="JS 21.9 KB gzip" />
  <img src="https://img.shields.io/badge/languages-EN_%7C_%E0%A4%B9%E0%A4%BF%E0%A4%A8%E0%A5%8D%E0%A4%A6%E0%A5%80_%7C_%E0%A4%AE%E0%A4%B0%E0%A4%BE%E0%A4%A0%E0%A5%80-ec4899?style=flat-square" alt="EN HI MR" />
</p>

<p>
  <strong>A pure Go Web + Desktop UI library</strong> with zero external dependencies — featuring <strong>58 WCAG-verified material themes</strong>, <strong>411 SVG icons</strong>, <strong>pure-SVG charts &amp; Code 128B barcodes</strong>, <strong>full-screen smart DataGrid</strong>, <strong>Print Preview &amp; PDF engine (<code>printkit</code>)</strong>, <strong>RBAC matrix</strong>, <strong>power forms</strong>, <strong>GST Invoice / Chat / Kanban / Realtime</strong>, <strong>declarative partial swaps &amp; shared SSE Hub</strong>, <strong>modular <code>@layer</code> + <code>@container</code> + <code>oklch()</code> CSS</strong>, <strong>RTL logical styling</strong>, and first-class <strong>English / Hindi (हिन्दी) / Marathi (मराठी)</strong> support.
</p>

<p>
  <a href="#install"><strong>Install</strong></a> ·
  <a href="#live-previews"><strong>Previews</strong></a> ·
  <a href="#all-58-theme-colors"><strong>58 Themes</strong></a> ·
  <a href="#411-vector-icons"><strong>411 Icons</strong></a> ·
  <a href="#package-reference"><strong>Packages</strong></a> ·
  <a href="#quick-start"><strong>Quick Start</strong></a> ·
  <a href="MIGRATION.md"><strong>Migration</strong></a>
</p>

</div>

---

## Install

Requires **Go `1.26+`**. Zero external dependencies — installs directly via `proxy.golang.org` with no vendoring or `replace` directive.

```bash
go get github.com/narayane88/GoUILib/v4@v4.8.0
```

| Milestone | Tag | Highlights |
| :--- | :--- | :--- |
| **Latest** | [`v4.8.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.8.0) | **Live Print Preview PDF modal** (`A4`/`Letter`, `Portrait`/`Landscape`, iframe preview, `Download PDF`, `Alt+P`/`Esc`), **Full-Screen auto-fit `DataGrid`** across all devices (`320px`–`4K`), instant theme-toggle repaint, bulletproof `.ui-input-wrap` focus reset, unclipped `DataGrid` footer &amp; mobile fullscreen filter pills, full `v4.1`–`v4.7` showcase |
| RBAC &amp; PDF | [`v4.7.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.7.0) – `v4.7.2` | Reusable **`components/rbac`** permission matrix, zero-dep **`printkit`** HTML/PDF export engine, `overlays.PrintPickerButton`/`PrintPickerModal`, exact live viewport `DataGrid` height calculation, draggable FAB |
| Nav Shell | [`v4.6.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.6.0) | Exclusive **`navigation.AccordionSidebar`** with independent menu/page scroll shell |
| DataGrid | [`v4.5.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.5.0) – `v4.5.2` | Rows-per-page (`10 / 20 / 50 / All`), sticky-header scrollable `MaxHeight` viewport, numbered pagination with ellipsis (`Showing 1 to 10 of 216 entries`), mobile keyboard visibility fixes |
| Searchable | [`v4.4.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.4.0) – `v4.4.1` | Multi-word **`forms.SearchableSelect`** (bordered `.ui-input-wrap`, non-clipping fixed menu), responsive navbar &amp; sidebar fixes |
| Realtime | [`v4.3.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.3.0) | **`GlassCard`**, **`LiveBeacon`**, **`FlowPipeline`**, **`EventStreamLog`**, **`PermissionMatrix`**, plus WhatsApp/realtime/RBAC SVG icons (**`411` total icons**) |
| Barcodes | [`v4.2.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.2.0) | Pure-Go ISO/IEC 15417 **Code 128B SVG Barcode** &amp; retail sticker labels (`data.Barcode`, `data.BarcodeLabel`), **`RichSpinner`**, **`ProgressRing`**, **`ProgressMilestones`**, redesigned `typography.Stat` |
| Accounting | [`v4.1.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.1.0) | 12 dedicated Accounting &amp; ERP SVG icons (`LedgerBook`, `TaxDocument`, `EWayTruck`, `AuditTrail`, `BillSplit`, `ChequeBook`, `BatchExpiry`, `ForexExchange`, `FiscalSplit`, `MakerChecker`, `CashFlow`, `InvoiceCard`) |
| v4 Core | [`v4.0.0`](https://github.com/narayane88/GoUILib/releases/tag/v4.0.0) | Modular `@layer` CSS (`assets/css/`), `@container` queries, `oklch()` tints, neutral `layout.Panel` + `layout.ThemedPanel`, CI `govulncheck` + byte budgets, [`MIGRATION.md`](MIGRATION.md) |
| Production | [`v3.1.0`](https://github.com/narayane88/GoUILib/releases/tag/v3.1.0) | External cached assets + `sha384` SRI, `OnlyThemes`, `CSRFTokenFn`, `OnError`, shared `web.Hub` SSE, `data-ui-form-swap` / swap modes / debounce / `startViewTransition`, actionable toasts, theme curation, server-side `DataGrid` |
| Platform | [`v3.0.0`](https://github.com/narayane88/GoUILib/releases/tag/v3.0.0) | Partial swaps, SSE `web.Stream`, `forms.Validate`, GST `InvoiceCard` + UPI QR, `ChatThread`, `KanbanBoard`, `RelativeTime`, `CountdownTimer`, `SpotlightTour`, RTL CSS, Indic hooks, theme exporters &amp; static bundler |
| Data &amp; Forms | [`v2.4.0`](https://github.com/narayane88/GoUILib/releases/tag/v2.4.0) | Pure-SVG charts (`BarChart`, `LineChart`, `DonutChart`, `RadialGauge`, `Heatmap`, `MeterBar`), smart `DataGrid`, 7 power forms &amp; `FormWizard` |
| Enterprise | [`v2.3.0`](https://github.com/narayane88/GoUILib/releases/tag/v2.3.0) | `AppShell`, `CommandPalette` (`Ctrl+K`), `SkipLink`, `UserMenu`, `NotificationCenter`, `DensitySwitcher`, CSP nonces, `auto` theme, focus traps, `@media print` &amp; `forced-colors` |
| Material | [`v2.0.0`](https://github.com/narayane88/GoUILib/releases/tag/v2.0.0) | 58 material themes, editorial layouts, `theme.Deal()`, `audit/` + `cmd/gouilint`, EN/HI/MR Devanagari support |

> Full version-by-version history (`v1.0.0` → `v4.8.0`): **[CHANGELOG.md](CHANGELOG.md)** · Upgrading from `v3`: **[MIGRATION.md](MIGRATION.md)**

---

## Live Previews

| Pure-SVG Charts — Cobalt Theme (Zero JS Libs) | Smart DataGrid &amp; Power Forms — Studio Theme |
| :---: | :---: |
| <img src="docs/screenshots/v3-charts.png" alt="GoUILib pure-SVG BarChart, Area LineChart, DonutChart, RadialGauge, Heatmap and MeterBar" width="100%" /> | <img src="docs/screenshots/v3-datagrid.png" alt="GoUILib smart DataGrid with search, sort, filter pills, CSV export and Combobox/TagInput" width="100%" /> |
| `BarChart`, `LineChart` (area), `DonutChart`, `RadialGauge`, `Heatmap` &amp; `MeterBar` | `10/20/50/All` rows-per-page, full-screen toggle, sticky scroll, ellipsis pagination, `aria-sort`, filter pills, CSV export &amp; Power Forms |

<div align="center">
  <img src="docs/screenshots/v3-platform.png" alt="GoUILib GST InvoiceCard with UPI QR, ChatThread, KanbanBoard, Partial Swap and CountdownTimer in Dracula theme" width="100%" />
  <br />
  <sub><b>Dracula Theme</b> — GST <code>InvoiceCard</code> (INR + CGST/SGST + UPI QR), <code>ChatThread</code> (read receipts &amp; typing dots), <code>KanbanBoard</code>, live partial swap &amp; <code>CountdownTimer</code></sub>
</div>

<br />

| Studio Theme — Editorial Craft &amp; Audit | Dracula Theme — Marathi Buttons (`मराठी`) |
| :---: | :---: |
| <img src="docs/screenshots/studio-editorial.png" alt="Studio theme showing MetricStrip, FeatureLedger, and Theme Dealer & Audit" width="100%" /> | <img src="docs/screenshots/dracula-marathi-buttons.png" alt="Dracula theme showing all button types in Marathi Devanagari" width="100%" /> |
| Hairline `MetricStrip`, `FeatureLedger`, `BentoGrid` &amp; live WCAG + i18n quality gate status | Semantic tone buttons, sizes, shapes, loading, copy, toggle, split, segmented, chips &amp; FAB in **मराठी** |

<div align="center">
  <img src="docs/screenshots/blueprint-icons.png" alt="Blueprint theme showing data table, calendar, accordion, and vector icons" width="100%" />
  <br />
  <sub><b>Blueprint Theme</b> — Data Table (<code>₹</code> Indian numbering), localized Calendar, Accordion, polarity toggle &amp; searchable <b>411 Vector Icon Gallery</b></sub>
</div>

---

## All 58 Theme Colors

Every theme in `theme.DefaultManager` passes automated **WCAG AA contrast checks** (`>= 4.5:1`; **`high-contrast` targets AAA `>= 7.0:1`**). Switch live via `data-theme="<id>"`, follow OS dark mode with `auto`, curate production subsets with `web.Options{OnlyThemes: ...}`, or let `theme.DefaultManager.Deal(prompt, 3)` recommend matching materials.

<div align="center">
  <img src="docs/themes-palette.svg" alt="All 58 GoUILib material theme color palettes organized by genre" width="100%" />
</div>

> Extend any theme with `theme.DefaultManager.Extend(...)`, load JSON palettes via `LoadJSON(...)`, or export to JSON / standalone CSS / **Tailwind CSS v4** (`ExportJSON`, `ExportCSSFile`, `ExportTailwindV4`).

---

## 411 Vector Icons

Crisp `24×24` scalable inline SVG icons across **15 categories**, automatically tinted with `currentColor` to match every theme and control state.

<div align="center">
  <img src="docs/icons-showcase.svg" alt="GoUILib vector icons showcase across 15 categories" width="100%" />
</div>

| Category | Count | Examples |
| :--- | :---: | :--- |
| **Everyday Life** | `76` | `Car`, `Bike`, `Bus`, `Train`, `Plane`, `Hospital`, `HeartPulse`, `Coffee`, `Utensils`, `Store`, `Gift`, `Book`, `GraduationCap`, `Briefcase`, `Watch`, `Fingerprint`, `IdCard` |
| **Business &amp; India** | `33` | `ReceiptRupee`, `BadgeRupee`, `QrUpi`, `BuildingGov`, `LedgerBook`, `TaxDocument`, `EWayTruck`, `AuditTrail`, `FiscalSplit`, `MakerChecker`, `Stamp`, `Kanban`, `Workflow`, `Signature` |
| **AI, Cloud &amp; Dev** | `32` | `Brain`, `Bot`, `CpuChip`, `Network`, `ShieldKey`, `ScanFace`, `BugOff`, `GitPullRequest`, `GitMerge`, `ContainerIcon`, `CloudCog`, `DatabaseZap`, `Gauge`, `TerminalSquare`, `Webhook` |
| **Social &amp; Brands** | `28` | `WhatsApp`, `Facebook`, `Instagram`, `YouTube`, `TwitterX`, `LinkedIn`, `GitHub`, `Telegram`, `Discord`, `Spotify`, `Slack`, `Google`, `Apple`, `Android`, `Microsoft`, `Figma`, `Notion` |
| **Accessibility** | `28` | `Accessibility`, `Ear`, `Glasses`, `Hand`, `Keyboard`, `Mouse`, `Subtitles`, `SpellCheck`, `GlobeLock`, `MapPinned`, `CalendarCheck`, `MoonStar`, `SunMoon`, `BellRing`, `BatteryCharging` |
| **Communication** | `28` | `User`, `Users`, `Lock`, `Unlock`, `Key`, `Eye`, `EyeOff`, `Mail`, `Send`, `Phone`, `Globe`, `Languages` |
| **Navigation** | `26` | `Arrow*`, `Chevron*`, `Home`, `Menu`, `Compass`, `Maximize`, `Minimize`, `ExternalLink` |
| **Controls** | `25` | `Sun`, `Moon`, `Palette`, `Contrast`, `Settings`, `Sliders`, `Grid`, `Calendar`, `Clock`, `Monitor`, `Smartphone` |
| **Actions** | `24` | `Plus`, `Minus`, `Edit`, `Trash`, `Save`, `Copy`, `Undo`, `Redo`, `Refresh`, `Filter`, `SearchIcon` |
| **Finance** | `23` | `Rupee` (`₹`), `Dollar`, `Euro`, `Wallet`, `CreditCard`, `Bank`, `Receipt`, `BillSplit`, `ChequeBook`, `BatchExpiry`, `ForexExchange`, `CashFlow`, `ShoppingCart`, `TrendingUp`, `BarChart` |
| **Status** | `20` | `Check`, `CheckDouble`, `CheckCircle`, `XCircle`, `Info`, `AlertTriangle`, `ShieldCheck`, `Star`, `Heart`, `Bell`, `Sparkles` |
| **Files** | `20` | `File`, `FileText`, `FileCode`, `Folder`, `Upload`, `Download`, `CloudUpload`, `Database`, `Archive` |
| **System &amp; Misc** | `18` | `Wifi`, `Battery`, `Cpu`, `Server`, `Printer`, `QrCode`, `MapPin`, `Rocket`, `Trophy`, `Zap`, `Bug`, `GitBranch` |
| **Media** | `15` | `Play`, `Pause`, `Stop`, `Volume`, `Mic`, `Camera`, `Video`, `Music`, `Headphones`, `Radio` |
| **Editor** | `15` | `Bold`, `Italic`, `Underline`, `Align*`, `List`, `Code`, `Terminal`, `Link`, `Quote` |

---

## Package Reference

| Package | Highlights |
| :--- | :--- |
| **`core`** | `Node`, `RenderContext` (incl. `Density`, `CSPNonce`), `H`, `Text` (XSS-safe), `Raw`, `SafeURL`, `Fragment`, `If`/`IfElse`, `Map`, `Attrs`, `Classes`, `EventBinding` |
| **`theme`** | 58 WCAG-verified themes, `Deal()`, `ByGenre()`, `AuditContrast()`, `Extend()`, `LoadJSON()`, `EmitSubsetCSS()`, `ExportJSON()`, `ExportCSSFile()`, `ExportTailwindV4()` |
| **`i18n`** | Built-in **English (`en`)**, **Hindi (`hi`)**, **Marathi (`mr`)** with 100% key parity, `०-९` numeral toggle, `FormatINR`, `FormatDate`, plus optional **Indic hooks** (`gu`, `bn`, `ta`, `te`, `kn`) |
| **`icons`** | **411** `24×24` SVG icons across 15 categories, `Render`, `SVG`, `Search`, `ByCategory`, custom `Register` |
| **`components/buttons`** | `Solid`, `Soft`, `Outline`, `Ghost`, `Link`, `Gradient`, 7 tones, `xs`–`xl`, shapes, `Icon`, `Copy`, `Toggle`, `Upload`, `SplitButton`, `Group`, `SegmentedControl`, `ChipButton`, `FAB` (draggable support), `WithType` |
| **`components/layout`** | `AppShell`, `Container`, `Section`, `HStack`, `VStack`, `Grid`, `AutoGrid`, `ResponsiveGrid`, `ResponsiveStack`, `ResponsiveRail`, `Card`, `Panel` (neutral), `ThemedPanel`, `BentoGrid`, `FeatureLedger`, `MetricStrip`, `SplitStudio`, `Specimen` |
| **`components/charts`** | Pure-SVG zero-JS visualizations: `BarChart` (vertical/horizontal), `LineChart` (multi-series/area), `DonutChart` (ring/pie), `RadialGauge`, `Heatmap`, `MeterBar` |
| **`components/forms`** | Standard inputs (`FormField`, `TextInput`, `PasswordInput`, `OTPInput`, `Rating`, `FileDropzone`, touch keyboard hints, bulletproof `.ui-input-wrap` inner focus reset), power forms (`Combobox`, `SearchableSelect`, `TagInput`, `DateRangePicker`, `PasswordStrengthMeter`, `FormWizard`, `SignaturePad`, `DualRangeSlider`), and typed server validator **`forms.Validate`** |
| **`components/data`** | `Table` (`StackOnMobile`), smart **`DataGrid`** (`10/20/50/All`, sticky-header scroll, ellipsis pagination, **`AllowFullScreen`** auto-fit toggle, client + server `RemoteURL` search, sort, filter pills, bulk select, CSV export), **`Barcode` / `BarcodeLabel` / `EncodeCode128B`** (Code 128B SVG), `List`, `DescriptionList`, `Accordion`, `Timeline`, `Sparkline`, `CalendarMonth` |
| **`components/navigation`** | Responsive `Navbar` (single-row desktop + mobile drawer), **`AccordionSidebar`**, `BottomNav`, `ResponsiveSidebar`, `Sidebar`, `SkipLink`, `Breadcrumbs`, `Tabs`, `Pagination`, `Stepper`, `TreeView`, `CommandPaletteTrigger` |
| **`components/overlays`** | `CommandPalette` (`Ctrl+K`), `Modal`, `Drawer` (focus trap &amp; restore), **`PrintPickerButton` / `PrintPickerModal`** (live PDF preview iframe, `A4`/`Letter`, `Portrait`/`Landscape`, `Download PDF`, `Alt+P`/`Esc`), `Alert`, `Tooltip`, `ToastContainer`, `ActionToastTrigger`, `ProgressBar`, `Spinner`, **`RichSpinner`**, **`ProgressRing`**, **`ProgressMilestones`**, `Skeleton` |
| **`components/rbac`** | Zero-dependency Role-Wise Menu Accessibility Matrix (`rbac.Matrix`, `DefaultActions`, `Module`, `PermCode`, `ExpandPermissions`) with role tabs, master checkboxes, and 7 color-coded pill switches |
| **`components/composite`** | `LanguageIconMenu`, `ThemeIconMenu` (searchable + `auto` + curation), `ThemeSwatchGrid`, `UserMenu`, `NotificationCenter`, `DensitySwitcher`, **`GlassCard`**, **`LiveBeacon`**, **`FlowPipeline`**, **`EventStreamLog`**, **`PermissionMatrix`**, **`InvoiceCard`** (GST + UPI QR), **`ChatThread`**, **`KanbanBoard`**, `RelativeTime`, `CountdownTimer`, `SpotlightTour`, `IconGallery` |
| **`components/typography`** | `Heading`, `Text`, `Muted`, `Caption`, `Label`, `Code`, `CodeBlock`, `Blockquote`, `Kbd`, `Badge`, `DotBadge`, `Tag`, `Avatar`, `AvatarGroup`, redesigned **`Stat`**, `EmptyState` |
| **`printkit`** | Reusable HTML print preview &amp; headless Chrome/Edge PDF export engine (`OrgHeader`, `DocumentOptions`, `RenderHTML`, `Letterhead`, `FindBrowser`, `RenderPDF`, `ServeDocument`, `Esc`, `ReplaceQueryParam`) |
| **`render/web`** | `net/http` SSR renderer, `PartialHandler`, SSE `Stream` &amp; shared non-blocking **`web.Hub`**, `CSPNonce`, `CSRFTokenFn`, `OnError`, `FontCSS`, `OnlyThemes`, external `StaticCSSURL`/`StaticJSURL` + `sha384` SRI, `theme-color` meta, `auto` theme &amp; `data-density` |
| **`render/desktop`** | Standalone OS app window launcher (Edge/Chrome `--app` mode, zero CGo) with `/__goui/action` JSON IPC bridge |
| **`audit` + `cmd/gouilint`** | Quality linter checking XSS/URL safety, ARIA labels, duplicate IDs (`G05`), viewport (`G08`), `lang`, inline hex (`R01`), invalid `data-theme` (`R09`), WCAG contrast across all 58 themes, and EN/HI/MR parity |
| **`assets`** | Modular **`@layer`** CSS (`assets/css/00_layers.css`, `base.css`, `components.css`, `motion.css`, `domain.css`, `rtl.css`), `@container` queries, `oklch()` tints, zero-dep JS runtime (`data-ui-swap`, `data-ui-form-swap`, swap modes, debounce, SSE reconnect, print preview iframe sync, DataGrid full-screen &amp; live viewport height, draggable FAB, virtual keyboard engine), and **`WriteStaticDir`** (`sha384` SRI + `manifest.json`) |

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

### Minimal Web App (`v4`)
```go
package main

import (
	"log"
	"net/http"

	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/charts"
	"github.com/narayane88/GoUILib/v4/components/composite"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/components/navigation"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/icons"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func main() {
	picked := theme.DefaultManager.Deal("fintech ledger developer", 1)
	theme.DefaultManager.SetDefault(picked[0].Theme.ID)

	r := web.New()
	http.HandleFunc("/", r.Handler(
		func(ctx *core.RenderContext) string { return "My App" },
		func(ctx *core.RenderContext) core.Node {
			return layout.AppShell(layout.AppShellProps{
				Navbar: navigation.Navbar(
					core.Text("MyApp"),
					[]navigation.NavLink{{Label: "Dashboard", Href: "/", Active: true}},
					core.Fragment(
						composite.LanguageIconMenu(i18n.DefaultCatalog, composite.IconMenuOptions{IncludeDigits: true}),
						composite.ThemeIconMenu(theme.DefaultManager, ctx.Theme()),
					),
				),
				Main: layout.VStack(layout.StackProps{Gap: "1rem"},
					layout.MetricStrip([]layout.StripMetric{
						{Value: i18n.FormatINR(1245680, ctx.DevanagariDigits), Label: "Revenue"},
						{Value: "411", Label: "Vector Icons"},
					}),
					charts.BarChart(charts.BarChartProps{
						Title: "Monthly Revenue", ShowValues: true,
						Data:  []charts.BarDatum{{Label: "Oct", Value: 74}, {Label: "Nov", Value: 69}, {Label: "Dec", Value: 92, Tone: core.ToneSuccess}},
					}),
					buttons.Primary(ctx.T("action.save", "Save"), buttons.WithIcon(icons.Save)),
				),
			})
		},
	))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Verification & Tooling
```bash
# Vet, test (run with -race in CI / CGO-enabled envs), build & audit
go vet ./... && go test -v ./... && go build ./... && go run ./cmd/gouilint

# Regenerate docs/*.svg directly from live themes & icons
go run ./cmd/gouidoc
```

---

## Browser Support & Versioning

| Browser / Platform | Minimum Version | Notes |
| :--- | :--- | :--- |
| Chrome / Edge (Chromium) | 111+ | Full support (`@layer`, `@container`, `dvh`, `color-mix()`, `forced-colors`; `oklch()` relative colors & `startViewTransition` progressively enhanced) |
| Firefox | 113+ | Full support incl. Devanagari OpenType glyph shaping |
| Safari / iOS Safari | 16.4+ | Full support incl. safe-area insets & touch keyboard scroll fallback |
| Android WebView / Chrome | 111+ | Full touchscreen & virtual keyboard auto-scroll support |
| Desktop (`render/desktop`) | Edge / Chrome `--app` | Zero CGo standalone window launcher |

### SemVer & Deprecation Policy
- **Patch (`v4.0.x`)**: Bug fixes, accessibility improvements, audit refinements & hygiene — zero breaking changes.
- **Minor (`v4.x.0`)**: Additive components, options, themes, icons & runtime helpers — backwards compatible.
- **Major (`vx.0.0`)**: Batched API cleanup and CSS architecture upgrades, always accompanied by a `MIGRATION.md` guide.

---

## Documentation
- **[AGENTS.md](AGENTS.md)** — rules for AI coding assistants (Claude Code, Codex, Cursor, OpenCode, Antigravity).
- **[skills/gouilib/SKILL.md](skills/gouilib/SKILL.md)** — drop-in agent skill for building GoUILib UIs.
- **[AI_USAGE.md](AI_USAGE.md)** — package map and copy-paste integration patterns.
- **[MIGRATION.md](MIGRATION.md)** — `v3` → `v4` upgrade guide.
- **[CHANGELOG.md](CHANGELOG.md)** — full release history (`v1.0.0` → `v4.8.0`).
- **[LICENSE](LICENSE)** — MIT License.
