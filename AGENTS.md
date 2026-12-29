# AGENTS.md — GoUILib v2.0.0

Instructions for AI coding assistants (Claude Code, Codex, Cursor, OpenCode, Antigravity) working with or modifying **GoUILib**.

## Architecture
- Pure Go `1.26`, **zero external dependencies**.
- Module path: `github.com/narayane88/GoUILib/v3` (exact case).
- Dual backends: `render/web` (`net/http` SSR with design decision stamp) and `render/desktop` (Edge/Chrome `--app` mode + `/__goui/action` IPC).
- **58 material themes** (`theme/`): **50 crafted material themes** + **8 classic presets** (`light`, `dark`, `high-contrast`, `nord`, `dracula`, `ocean`, `forest`, `solarized`).
- **3 built-in languages** (`i18n/`): English (`en`), Hindi (`hi`, हिन्दी), Marathi (`mr`, मराठी) with Devanagari shaping and `०-९` digit toggle.
- **383 vector SVG icons** (`icons/`) across 15 categories (including Social & Brands, Everyday Life, Business & India, AI/Cloud/Dev, and Accessibility).
- **Enterprise Shell & A11y (`v2.3.0`)**: `layout.AppShell`, `navigation.SkipLink`, `overlays.CommandPalette` (`Ctrl+K`), `composite.UserMenu`, `composite.NotificationCenter`, `composite.DensitySwitcher`, CSP nonces, `<meta name="theme-color">`, `data-theme="auto"`, focus trap & restore, roving arrow-key nav, `#ui-sr-announcer`, `@media (forced-colors: active)`, and `@media print`.
- **Charts, DataGrid & Power Forms (`v2.4.0`)**: `components/charts` (`BarChart`, `LineChart`, `DonutChart`, `RadialGauge`, `Heatmap`, `MeterBar`), `data.DataGrid` (search, sort, filter, bulk select, CSV export), `forms.Combobox`, `forms.TagInput`, `forms.DateRangePicker`, `forms.PasswordStrengthMeter`, `forms.FormWizard`, `forms.SignaturePad`, and `forms.DualRangeSlider`.
- **Reactivity, Domain & Ecosystem (`v3.0.0`)**: `data-ui-swap` / `web.PartialHandler`, `web.Stream` (SSE), `forms.Validate`, `composite.InvoiceCard` (GST + UPI QR), `composite.ChatThread`, `composite.KanbanBoard`, `composite.RelativeTime`, `composite.CountdownTimer`, `composite.SpotlightTour`, RTL logical CSS, `i18n/indic_hooks.go` (`gu`/`bn`/`ta`/`te`/`kn`), `theme.ExportJSON`/`ExportCSSFile`/`ExportTailwindV4`, `assets.WriteStaticDir`, and `.github/workflows/ci.yml`.
- **Quality gate linter** (`audit/` + `cmd/gouilint`).

## Non-Negotiable Floor Rules
1. Never hardcode light/dark hex colors inside components — use semantic `var(--ui-*)` CSS tokens.
2. Keep `.ui-tone-*` after `.ui-btn` and preserve `[hidden] { display: none !important; }` in `assets/gouilib.css`.
3. Keep inner input `:focus-visible` outlines cleared (`outline: none; box-shadow: none;`) so icons inside `.ui-input-wrap` are never overlapped.
4. Always escape user text with `core.Text(s)` and sanitize URLs with `core.SafeURL(u)`.
5. Add every new built-in i18n key to **all three** maps: `MessagesEN`, `MessagesHI`, `MessagesMR`.
6. Always run icon/button accessibility checks: `aria-label` on icon-only buttons, `aria-pressed` on toggles, `lang` on `<html>`, and `prefers-reduced-motion: reduce`.

## Anti-AI-Slop Craft Rules
- Default new projects to `composite.LanguageIconMenu` and `composite.ThemeIconMenu` in `navigation.Navbar` (compact icon-based list menus with search & active checkmarks).
- Use `layout.ResponsiveGrid`, `layout.ResponsiveStack`, `navigation.BottomNav`, and `TableProps{StackOnMobile: true}` for device-responsive apps.
- Preserve `interactive-widget=resizes-content`, `--ui-kb-offset`, and `window.visualViewport` auto-scroll so focused textboxes stay visible above touchscreen keyboards.
- Use `theme.DefaultManager.Deal(prompt, 3, recent...)` to pick a fitting material theme instead of defaulting every app to generic blue-on-white.
- Prefer `layout.FeatureLedger`, `layout.MetricStrip`, `layout.BentoGrid`, and `layout.SplitStudio` over monotonous rows of identical bordered cards.
- Keep gradient buttons to at most 1–2 primary hero actions per view.
- Use sentence-case labels (essential for Marathi/Hindi Devanagari legibility).

## Verification Command
```bash
go vet ./... && go test -v ./... && go build ./... && go run ./cmd/gouilint
```
