# GoUILib v4.0.0 — AI Assistant Usage Guide

Use this guide as context when asking any AI coding assistant to build Web or Desktop UIs with **GoUILib v4.0.0** (featuring 58 material themes, 383 SVG icons, pure-SVG charts, smart DataGrid, power forms, GST Invoice, Chat, Kanban, partial swap + shared SSE `web.Hub`, modular `@layer` + `@container` + `oklch()` CSS, RTL logical CSS, Indic hooks, theme exporters, and automated quality audit gates).

---

## 1. Library Overview & Stack
- **Language / Runtime**: Pure Go `1.26`, **zero external dependencies** (standard library only).
- **Module Path**: `github.com/narayane88/GoUILib` (install directly with `go get github.com/narayane88/GoUILib/v4@v4.0.0`).
- **Targets**:
  - `github.com/narayane88/GoUILib/v4/render/web` — standard `net/http` SSR renderer with automatic CSS decision stamp comment
  - `github.com/narayane88/GoUILib/v4/render/desktop` — standalone OS app window launcher (Edge/Chrome `--app` mode, zero CGo) with `/__goui/action` JSON IPC bridge
- **Themes (58 presets)**:
  - **50 Material Themes**: `cobalt`, `studio`, `atelier`, `dusk`, `kiln`, `terminal`, plus 44 more editorial, modern-minimal, atmospheric, and playful materials (`almanac`, `blueprint`, `coral`, `dose`, `furrow`, `grid`, `loom`, `riso`, `vellum`, etc.)
  - **8 Classic Presets**: `light`, `dark`, `high-contrast` (AAA), `nord`, `dracula`, `ocean`, `forest`, `solarized`
- **Icons**: **383** built-in `24×24` SVG icons (`currentColor`, theme-tintable) across **15 categories** (including Business & India, AI/Cloud/Dev, Accessibility, Social & Brands, and Everyday Life).
- **Anti-Slop Linter**: `github.com/narayane88/GoUILib/v4/audit` + CLI `cmd/gouilint`.
- **Built-in Motion**: Click ripples, selection spring pops, star-rating cascade, modal/drawer/tab transitions, tactile Cobalt keycap press, and `prefers-reduced-motion: reduce` support.

---

## 2. Package Map

| Import Path | Purpose | Key Entry Points |
| :--- | :--- | :--- |
| `github.com/narayane88/GoUILib/v4/core` | Base primitives & escaping | `Node`, `NodeFunc`, `RenderContext`, `H`, `Text`, `Raw`, `Fragment`, `If`, `IfElse`, `Map`, `Attrs`, `Classes`, `SafeURL`, `Size`, `Tone`, `On` |
| `github.com/narayane88/GoUILib/v4/theme` | Token schema, 58 materials & dealer | `DefaultManager`, `Deal`, `ByGenre`, `Genres`, `AuditContrast`, `Extend`, `LoadJSON`, `EmitAllCSS`, `ContrastRatio`, `ExportJSON`, `ExportCSSFile`, `ExportTailwindV4` |
| `github.com/narayane88/GoUILib/v4/audit` | Anti-AI-slop & a11y quality gates | `CheckHTML`, `CheckNode`, `CheckThemeContrast`, `CheckI18nParity`, `FullAudit`, `Report` |
| `github.com/narayane88/GoUILib/v4/cmd/gouilint` | CLI linter for CI / agents | `go run github.com/narayane88/GoUILib/v4/cmd/gouilint -file page.html` |
| `github.com/narayane88/GoUILib/v4/i18n` | EN / HI / MR catalog & formatters | `DefaultCatalog`, `T`, `Plural`, `ConfigureContext`, `ToDevanagariDigits`, `ToASCIIDigits`, `FormatINR`, `FormatDate` |
| `github.com/narayane88/GoUILib/v4/icons` | 383 scalable vector SVG icons | `Render`, `SVG`, `Register`, `Search`, `ByCategory`, `Count`, `Options`, constants (`icons.Save`, `icons.ReceiptRupee`, `icons.QrUpi`, `icons.Brain`, `icons.Accessibility`, ...) |
| `github.com/narayane88/GoUILib/v4/components/buttons` | Complete button system | `Button`, `Primary`, `Secondary`, `Outline`, `Ghost`, `LinkButton`, `Gradient`, `Success`, `Warning`, `Danger`, `Info`, `Icon`, `Copy`, `ToggleButton`, `UploadButton`, `ThemeToggleButton`, `CloseButton`, `FAB`, `Group`, `SplitButton`, `SegmentedControl`, `ChipButton` |
| `github.com/narayane88/GoUILib/v4/components/layout` | Layout + editorial + AppShell | `Container`, `Section`, `HStack`, `VStack`, `Grid`, `AutoGrid`, `ResponsiveGrid`, `ResponsiveStack`, `Card`, `Panel`, `Divider`, `SplitPane`, `BentoGrid`, `FeatureLedger`, `MetricStrip`, `SplitStudio`, `Specimen`, `AppShell` |
| `github.com/narayane88/GoUILib/v4/components/typography` | Text & display elements | `Heading`, `Text`, `Muted`, `Caption`, `Label`, `Code`, `CodeBlock`, `Blockquote`, `Kbd`, `Badge`, `DotBadge`, `Tag`, `Avatar`, `AvatarGroup`, `Stat`, `EmptyState` |
| `github.com/narayane88/GoUILib/v4/components/charts` | Pure-SVG charts (zero JS libs) | `BarChart`, `LineChart`, `DonutChart`, `RadialGauge`, `Heatmap`, `MeterBar` |
| `github.com/narayane88/GoUILib/v4/components/forms` | Form controls & power forms | `FormField`, `TextInput`, `PasswordInput`, `SearchInput`, `NumberInput`, `Textarea`, `Select`, `Checkbox`, `RadioGroup`, `Switch`, `Slider`, `ColorPicker`, `FileDropzone`, `OTPInput`, `Rating`, `Fieldset`, `Combobox`, `TagInput`, `DateRangePicker`, `PasswordStrengthMeter`, `FormWizard`, `SignaturePad`, `DualRangeSlider` |
| `github.com/narayane88/GoUILib/v4/components/navigation` | App navigation | `Navbar`, `BottomNav`, `ResponsiveSidebar`, `Sidebar`, `Breadcrumbs`, `Tabs`, `Pagination`, `Stepper`, `Link`, `TreeView`, `CommandPaletteTrigger`, `SkipLink` |
| `github.com/narayane88/GoUILib/v4/components/overlays` | Dialogs & feedback | `Alert`, `Modal`, `CommandPalette`, `Drawer`, `Tooltip`, `ToastContainer`, `ToastTrigger`, `ProgressBar`, `Spinner`, `Skeleton` |
| `github.com/narayane88/GoUILib/v4/components/data` | Data display & DataGrid | `Table`, `DataGrid`, `List`, `DescriptionList`, `Accordion`, `Timeline`, `Sparkline`, `CalendarMonth` |
| `github.com/narayane88/GoUILib/v4/components/composite` | Pickers, enterprise & domain widgets | `LanguageIconMenu`, `ThemeIconMenu`, `UserMenu`, `NotificationCenter`, `DensitySwitcher`, `InvoiceCard`, `ChatThread`, `KanbanBoard`, `RelativeTime`, `CountdownTimer`, `SpotlightTour`, `ThemeSelectDropdown`, `ThemeSwatchGrid`, `LanguageSelector`, `DigitsToggle`, `IconGallery` |
| `github.com/narayane88/GoUILib/v4/render/web` | HTTP/SSR, partial swap & SSE | `web.New(web.Options{...})`, `Handler`, `PartialHandler`, `NewStream`, `RenderPage`, `ContextFromRequest` |
| `github.com/narayane88/GoUILib/v4/render/desktop` | Desktop window + IPC | `desktop.New(desktop.Config{...})`, `Run(ctx, pageFn)` |
| `github.com/narayane88/GoUILib/v4/assets` | Embedded CSS & JS | `assets.BaseCSS`, `assets.BaseJS` |

---

## 3. Minimal Copy-Paste Patterns

### Pick a Theme Automatically via `Deal()` + Web App
```go
package main

import (
	"log"
	"net/http"

	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/composite"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/icons"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func main() {
	recommended := theme.DefaultManager.Deal("fintech ledger developer", 1)
	theme.DefaultManager.SetDefault(recommended[0].Theme.ID)

	r := web.New(web.Options{
		Themes:  theme.DefaultManager,
		Catalog: i18n.DefaultCatalog,
	})
	http.HandleFunc("/", r.Handler(
		func(ctx *core.RenderContext) string { return "My App" },
		func(ctx *core.RenderContext) core.Node {
			return layout.Container("lg",
				layout.MetricStrip([]layout.StripMetric{
					{Value: i18n.FormatINR(1245680, ctx.DevanagariDigits), Label: "Revenue"},
					{Value: "99.9%", Label: "Uptime"},
				}),
				layout.FeatureLedger([]layout.LedgerRow{
					{Title: "Material Themes", Detail: "Switch across 58 editorial, material & classic themes."},
				}),
				layout.HStack(layout.StackProps{Wrap: true, Gap: "0.75rem"},
					composite.LanguageSelector(i18n.DefaultCatalog, "pills"),
					composite.ThemeSelectDropdown(theme.DefaultManager, ctx.Theme()),
					buttons.Primary(ctx.T("action.save", "Save"), buttons.WithIcon(icons.Save)),
				),
			)
		},
	))
	log.Fatal(http.ListenAndServe(":8080", nil))
}
```

### Run Quality Audit Gates in Tests
```go
rep := audit.FullAudit("dashboard", htmlDoc, theme.DefaultManager, i18n.DefaultCatalog)
if !rep.Pass() {
	t.Fatal(rep.FormatText())
}
```

---

## 4. Anti-AI-Slop Craft Rules
0. **Default Pickers for New Projects**: Use `composite.LanguageIconMenu(i18n.DefaultCatalog, composite.IconMenuOptions{IncludeDigits: true})` and `composite.ThemeIconMenu(theme.DefaultManager, ctx.Theme())` inside `navigation.Navbar` for crisp, compact, mobile-ready icon list menus.
1. **Use semantic CSS tokens only**: Never hardcode light/dark hex colors inside components.
2. **Keep `.ui-tone-*` working**: Do not redefine `--t-*` after `.ui-tone-*` selectors in `assets/gouilib.css`.
3. **Preserve `[hidden] { display: none !important; }`**: Required so flex/grid components hide reliably.
4. **Keep inner input `:focus-visible` cleared**: Outer wrappers (`.ui-input-wrap:focus-within`) own the single clean focus ring.
5. **Vary page anatomy**: Prefer `MetricStrip`, `FeatureLedger`, `BentoGrid`, and `SplitStudio` over rows of identical bordered cards.
6. **Always escape user text**: `core.Text(s)` and `core.SafeURL(u)`.
7. **Multilingual parity**: Add every new message key to `MessagesEN`, `MessagesHI`, and `MessagesMR`.
8. **Verify every change**:
   ```bash
   go vet ./... && go test -v ./... && go build ./... && go run ./cmd/gouilint
   ```

---

## 5. Handy Interactive Data Attributes
- `data-ui-set-theme="<id>"` — switch active theme & persist
- `data-ui-genre-filter="all|modern-minimal|editorial|atmospheric|playful|classic"` — filter theme cards by material genre
- `data-ui-theme-toggle="true"` — toggle light/dark polarity
- `data-ui-set-lang="en|hi|mr"` — switch locale & persist
- `data-ui-digits-toggle="true"` — toggle Western (`0-9`) / Devanagari (`०-९`) digits
- `data-ui-copy="<text>"` — copy to clipboard with toast + label swap
- `data-ui-modal-open="<id>"` / `data-ui-modal-close="<id>"` — open/close modal or drawer
- `data-ui-toast="<msg>"` + `data-toast-tone="success|warning|danger|info"` — show toast
- `data-ui-on-click="<action>"` + `data-ui-click-payload="<val>"` — fire Desktop IPC callback
- `data-ui-confirm="<toast msg>"` + `data-ui-confirm-label="<done label>"` — instant Doherty confirmation pulse + green feedback
- `data-ui-expand-target="<id>"` + `data-label-more` / `data-label-less` — Hick's Law grow/collapse disclosure
- `data-ui-reveal="true"` — `clip-path` mask reveal on scroll (reduced-motion safe)
- `data-ui-icon-filter="true"` — live-filter `#ui-icon-grid` tiles
