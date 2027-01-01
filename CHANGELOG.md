# Changelog

All notable changes to GoUILib are documented in this file.

## [v4.8.0] - 2027-01-01

### Added & Upgraded — Live Print Preview (PDF), Full-Screen DataGrid & Complete `v4.1`–`v4.7` Showcase
- **Live Print Preview PDF Modal (`components/overlays/print_picker.go`, `assets/css/components.css`, `assets/gouilib.js`)**: Upgraded `PrintPickerModal` to render a full-viewport PDF paper-sheet preview (`PreviewURL`, `PDFURL`, `TargetSelector`, `PageSize`, `Orientation`, `DownloadPDFLabel`) with `A4`/`Letter` & `Portrait`/`Landscape` selectors, lazy-loaded `<iframe>` preview, `Download PDF`, `Print / Save as PDF`, and `Alt+P` / `Esc` shortcuts (retains `Items` grid fallback when only `Items` are provided).
- **Full-Screen Auto-Fit `DataGrid` (`components/data/datagrid.go`)**: Added `AllowFullScreen bool` toggle button (`data-ui-dg-fullscreen`, `aria-pressed`) expanding `.ui-datagrid.is-fullscreen` cleanly across all devices (`320px`–`4K`) with `Escape` exit and unclipped toolbar/filter/footer layout.
- **Complete Showcase Coverage (`examples/showcase/main.go`)**: Added `/print/preview` powered by `printkit.ServeDocument` (GST invoice preview + `?format=pdf`) and wired `#v4-suite` showcasing `typography.Stat`, `data.Barcode` / `BarcodeLabel`, `overlays.RichSpinner` / `ProgressRing` / `ProgressMilestones`, `forms.SearchableSelect`, `overlays.PrintPickerModal`, `navigation.AccordionSidebar`, `composite.LiveBeacon` / `GlassCard` / `FlowPipeline` / `EventStreamLog`, and `rbac.Matrix`.

### Fixed
- **`.ui-input-wrap` Double Focus Ring (`assets/css/components.css`)**: Replaced the fragile `input.ui-input:not(.ui-input-wrap > .ui-input)` selector with an explicit descendant reset on `.ui-input-wrap .ui-input` (covering `:focus`, `:focus-visible`, and nested inputs), preventing any inner blue border/shadow from overlapping left icons such as the lock icon in `PasswordInput`.
- **DataGrid Footer Spacing & Mobile Full-Screen Filter Pills (`assets/css/components.css`, `assets/gouilib.js`)**: Added `box-sizing: border-box; width: 100%; padding-inline: 0.5rem;` on `.ui-dg-footer`, `overflow-wrap: break-word;` on `.ui-dg-summary`, `flex-shrink: 0;` on fullscreen toolbar/filters/bulk/footer bars (plus mobile filter pill `flex-shrink: 0`), removed duplicate `.ui-dg-wrap`, and skipped `.is-fullscreen` inside `dgFitHeights()`.
- **Theme Toggle Instant Repaint (`assets/gouilib.js`, `assets/css/base.css`)**: Fixed `ThemeToggle` to read `data-theme-polarity` instead of a hardcoded dark-theme list and removed `ui-theme-transitioning` / `body` transition racing so switching `dracula → light → dark` paints cleanly in a single frame.
- **Mobile `DataGrid` Search Height (`assets/css/components.css`, `assets/css/domain.css`)**: Changed `.ui-dg-search` from `flex: 1 1 180px` to `flex: 0 0 auto` in stacked mobile/container layouts.
- **Dynamic Icon Count**: Replaced hardcoded `383` icon counts in `examples/showcase` with `icons.Count()` (`411`).

## [v4.7.0] - 2027-01-01

### Added — Reusable RBAC Matrix, Print & PDF Export Engine (`printkit`), and Universal Print Picker Modal
- **`components/rbac`**: Zero-dependency Role-Wise Menu Accessibility Matrix (`rbac.Matrix`, `rbac.DefaultActions`, `rbac.Module`, `rbac.PermCode`, `rbac.ExpandPermissions`) with role tabs, Role Name input, Select All / Clear All, master module checkboxes, expandable sub-category chips, and 7 color-coded pill toggle switches (`Read`, `Write`, `Edit`, `Delete`, `Print`, `Export`, `Share`).
- **`printkit`**: Reusable HTML print preview & headless Chrome/Edge PDF export package (`printkit.OrgHeader`, `printkit.DocumentOptions`, `printkit.RenderHTML`, `printkit.Letterhead`, `printkit.FindBrowser`, `printkit.RenderPDF`, `printkit.ServeDocument`, `printkit.Esc`, `printkit.ReplaceQueryParam`) with bilingual preview toolbar (`EN` / `MR` / `Print` / `Export PDF` / `Close Esc`).
- **`components/overlays/print_picker.go`**: Reusable header trigger button (`overlays.PrintPickerButton`) and modal (`overlays.PrintPickerModal`) with `"Print Current Page Now"`, responsive report card grid, and `Alt+P` / `Esc` wiring in `assets/gouilib.js`.
- **`assets/css/components.css` & `assets/gouilib.js`**: Theme-token styles (`.ui-rbac-*`, `.ui-print-*`) and auto-bound toggle/modal handlers.

## [v4.5.0] - 2026-12-31

### Added — DataGrid Rows-Per-Page Selector, Scrollable Container & Numbered Pagination
- **Rows-per-page dropdown** (`DataGridProps.PageSize`, `PageSizes: []int{10, 20, 50}`, `AllowShowAll: true`): classic `Show [10 ▾] entries` selector in the DataGrid toolbar.
- **Scrollable table viewport with pinned footer** (`DataGridProps.MaxHeight`): vertical & horizontal scrolling stays inside `.ui-dg-wrap` (`overscroll-behavior: contain; scrollbar-gutter: stable;`) while the summary and pagination bar remain pinned outside below the table — never scrolled away or clipped on the left.
- **Numbered pagination with smart ellipsis**: renders `Showing 1 to 10 of 216 entries` on the left and `Previous [1] 2 3 4 5 … 22 Next` on the right, fully reactive with search, status filters, sorting, and page-size changes (auto-resets to page 1 and scrolls table back to top).
- **CSV Export** exports all filtered rows (not just the current visible page).
- **100% EN / HI / MR Parity**: Added `grid.show`, `grid.entries`, `grid.allEntries`, and `grid.showingRange` across `MessagesEN`, `MessagesHI`, and `MessagesMR` with Devanagari numeral SSR support.
- **Showcase**: Upgraded `#demo-dg` in `examples/showcase` to **28 invoice rows** with `10 / 20 / 50 / All` and `MaxHeight: "360px"`.

## [v4.2.0] - 2026-12-29

### Added — Pure-Go Code 128B SVG Barcode & Printable Label Components
- **`components/data/barcode.go`**: Zero-dependency ISO/IEC 15417 **Code 128B** barcode encoder and crisp vector SVG renderer (`data.EncodeCode128B`, `data.BarcodeSVG`, `data.Barcode`, `data.BarcodeLabel`) scannable by standard USB/Bluetooth/laser barcode readers.
- **`assets/css/domain.css`**: Added print-safe `.ui-barcode` and `.ui-barcode-label` sticker card styles.

## [v4.1.0] - 2026-12-29

### Added — 12 Dedicated Accounting & ERP Vector Icons
- Added `LedgerBook`, `TaxDocument`, `EWayTruck`, `AuditTrail`, `BillSplit`, `ChequeBook`, `BatchExpiry`, `ForexExchange`, `FiscalSplit`, `MakerChecker`, `CashFlow`, and `InvoiceCard` to `icons/`.

## [v4.0.0] - 2026-12-29

### Breaking & Modern CSS Architecture
- **Go Module Path**: Updated `go.mod` to `github.com/narayane88/GoUILib/v4` (`go get github.com/narayane88/GoUILib/v4@v4.0.0`).
- **Fixed `layout.Panel` footgun (`components/layout/layout.go`)**:
  - `layout.Panel(children ...core.Node)` is now a plain neutral surface container (no `data-theme` arg).
  - `layout.ThemedPanel(themeID string, children ...core.Node)` handles explicit scoped sub-themes.
- **Modular `@layer` CSS (`assets/css/`)**: Split `assets/gouilib.css` into embedded modules (`00_layers.css`, `base.css`, `components.css`, `motion.css`, `domain.css`, `rtl.css`) wrapped in `@layer tokens, base, components, utilities;` so consumer stylesheets override GoUILib cleanly without `!important`. `assets.BaseCSS` remains the complete concatenated string.
- **CSS Container Queries (`@container`)**: Enabled inline-size container queries on `.ui-card`, `.ui-datagrid`, `.ui-invoice`, and `.ui-kanban` so components respond to parent pane width.
- **Perceptual `oklch()` Progressive Enhancement**: Added `@supports (color: oklch(from red l c h))` relative tint tokens in `00_layers.css`.
- **Strengthened CI (`.github/workflows/ci.yml`)**: Added `go test -race`, `govulncheck`, and CSS/JS byte-size budget checks.
- **Added [`MIGRATION.md`](MIGRATION.md)** covering `v3` → `v4`.

## [v3.1.0] - 2026-12-29

### Added — Go Module `/v3`, External Assets + SRI, Shared SSE Hub & Declarative JS Upgrades
- **Proper Go Major Module Path (`go.mod`)**: Updated module path to `github.com/narayane88/GoUILib/v3` so `go get github.com/narayane88/GoUILib/v3@v3.1.0` works cleanly via `proxy.golang.org`.
- **Production `web.Options` (`render/web/web.go`)**: Added `StaticCSSURL`, `StaticJSURL`, `StaticCSSSRI`, `StaticJSSRI`, `OnlyThemes` (`theme.EmitSubsetCSS`), `FontCSS`, `CSRFTokenFn` (`<meta name="csrf-token">`), and `OnError` logging hook.
- **SRI Hashes in Static Bundler (`assets/bundle.go`)**: `WriteStaticDir` now outputs `cssSri` and `jsSri` (`sha384-...`) inside `manifest.json`.
- **Built-In Shared SSE Hub (`render/web/stream.go`)**: `web.NewHub`, `Broadcast`, `BroadcastNode`, `Handler`, `Close`, non-blocking fan-out, and automatic `WriteTimeout` clearing via `http.NewResponseController`.
- **Declarative JS Upgrades (`assets/gouilib.js`)**: `data-ui-form-swap` (with `X-CSRF-Token` & `data-ui-reset`), `data-ui-swap-mode` (`innerHTML`/`outerHTML`/`beforeend`/`afterbegin`/`delete`), `data-ui-debounce`, `data-ui-sse-url` (pause when tab hidden + exponential backoff), `.ui-chat-body` auto-scroll, `aria-busy="true"`, and progressive `document.startViewTransition()`.
- **Actionable Toasts, Theme Curation & Server-Side DataGrid**: `overlays.ActionToastTrigger`, `AllowedThemes`/`OnlyGenres` on `ThemeIconMenu` and `ThemeSwatchGrid`, and `DataGridProps.RemoteURL`.
- **Runnable Go Doc Examples & Asset Size Budgets**: Added `tests/examples_test.go` and byte-size budget checks in `tests/v3_1_test.go`.

## [v3.0.1] - 2026-12-29

### Added & Fixed — Bug Fixes, Ergonomics & Repo Hygiene
- **Added MIT `LICENSE`** at repository root.
- **Fixed `audit` `R01` false positive (`audit/audit.go`)**: swatch preview dots inside `ThemeIconMenu` / `ThemeSwatchGrid` marked `aria-hidden="true"` are now excluded from the inline hex count, and the hint dynamically reports all 58 themes.
- **Added `audit` `R09` rule**: flags unregistered `data-theme="..."` values (catches accidental label strings passed to `layout.Panel`).
- **Added `buttons.WithType(t string)`** option helper in `components/buttons/buttons.go`.
- **Wired `core.RenderContext.Density`** in `render/web/web.go` so `ContextFromRequest` preserves `?density=` / `gouilib_density` and `RenderPage` applies `data-density`.
- **Added Indic script glyphs & badges** (`gu` `અ`, `bn` `অ`, `ta` `அ`, `te` `అ`, `kn` `ಅ`) in `components/composite/icon_menus.go`.
- **Fixed desktop `Navbar` wrapping** (`>= 960px` keeps links single-row `nowrap` and truncates `.ui-cmd-trigger` cleanly).
- **Updated stale `"14"` theme counts** in `audit/audit.go` and `AI_USAGE.md`, and added **Browser Support Matrix** and **SemVer / Deprecation Policy** to `README.md`.

## [v3.0.0] - 2026-12-28

### Added — Reactivity, Domain Widgets, Ecosystem Exporters & RTL Readiness
- **Zero-Dependency Reactivity (`render/web/stream.go`, `assets/gouilib.js`)**:
  - Declarative **Partial Swap** (`data-ui-swap="<url>"`, `data-ui-target="#id"`) + `web.PartialHandler`.
  - **Server-Sent Events (`web.Stream`)**: `NewStream`, `Send`, `SendEvent`, `SendNode`, and `KeepAlive` for real-time updates.
  - **Typed Server-Side Form Validator (`components/forms/validate.go`)**: `forms.Validate` with localized EN/HI/MR rules (`Required`, `MinLen`, `MaxLen`, `Email`, `HasMin`/`HasMax`, `Pattern`) + JS auto-focus on first `[aria-invalid="true"]` input.
- **Production Domain Widgets (`components/composite/domain.go`)**:
  - `composite.InvoiceCard`: print-ready Indian GST invoice with INR grouping, automatic CGST/SGST or IGST tax split, GSTIN headers, and UPI QR payment slot.
  - `composite.ChatThread`: responsive incoming/outgoing bubbles, `CheckDouble` read-receipt ticks, and live typing indicator.
  - `composite.KanbanBoard`: responsive multi-column status board.
  - `composite.RelativeTime` (localized EN/HI/MR) & `composite.CountdownTimer` (pure-JS live ticker).
  - `composite.SpotlightTour`: lightweight onboarding focus callout with Next / Skip.
- **Global & Ecosystem Readiness**:
  - **CSS Logical Properties & RTL Support** (`margin-inline`, `padding-inline`, `inset-inline`, `[dir="rtl"]` rules).
  - **Optional Indic Locale Hooks (`i18n/indic_hooks.go`)**: `RegisterIndicLocale` & `FormatIndicDigits` for Gujarati (`gu`), Bengali (`bn`), Tamil (`ta`), Telugu (`te`), and Kannada (`kn`).
  - **Theme Exporters (`theme/export.go`)**: `ExportJSON()`, `ExportCSSFile()`, and `ExportTailwindV4()`.
  - **Static Asset Bundler (`assets/bundle.go`)**: `WriteStaticDir(dir)` writing SHA-256 content-hashed CSS/JS + `manifest.json`.
  - **CI Quality Gate Template (`.github/workflows/ci.yml`)**: automated `go vet`, `go test`, `go build`, and `gouilint`.
- **i18n Parity**: Added 23 new keys across `MessagesEN`, `MessagesHI`, and `MessagesMR` (`val.*`, `inv.*`, `chat.typing`, `time.*`, `tour.*`).

## [v2.4.0] - 2026-12-28

### Added — Pure-SVG Charts, Smart DataGrid & Power Forms
- **Pure-SVG Data Visualization (`components/charts/charts.go`)** — zero JS chart libraries, responsive `viewBox`, semantic `var(--ui-*)` tokens, accessible `<title>`/`<desc>`, XSS-escaped labels, and automatic Devanagari digits (`०-९`):
  - `charts.BarChart` (vertical & horizontal, value labels, tone/color overrides, units)
  - `charts.LineChart` (multi-series, crisp axis gridlines, area fill, data dots, legend)
  - `charts.DonutChart` (ring or solid `Pie: true`, percentages, center KPI metric, legend)
  - `charts.RadialGauge` (circular goal/SLA meter)
  - `charts.Heatmap` (activity/attendance contribution matrix)
  - `charts.MeterBar` (horizontal segmented quota/capacity bar)
- **Smart Enterprise DataGrid (`components/data/datagrid.go`)**:
  - Client-side instant search (`data-ui-dg-search`), sortable columns (`aria-sort` numeric & locale-aware), status filter pills, row selection + select-all + bulk selection bar, one-click pure-JS CSV export (`Blob`), sticky header, live count summary, and `StackOnMobile` card mode.
- **Power Forms (`components/forms/power.go`)**:
  - `forms.Combobox` (searchable single/multi-select with removable chip tags)
  - `forms.TagInput` (type + Enter to add, Backspace / × to remove)
  - `forms.DateRangePicker` (From/To + localized presets: Today, 7d, 30d, This Month)
  - `forms.PasswordStrengthMeter` (live 4-bar meter + localized EN/HI/MR feedback)
  - `forms.FormWizard` (multi-step guided flow with progress indicators & Back/Next/Submit)
  - `forms.SignaturePad` (pure `<canvas>` touch/mouse signature box exporting Base64 PNG)
  - `forms.DualRangeSlider` (min–max dual-handle range selector with live readout)
- **i18n Parity**: Added 24 new keys across `MessagesEN`, `MessagesHI`, and `MessagesMR` (`grid.*`, `date.*`, `pw.*`, `wizard.*`, `sig.*`, `form.searchOptions`, `form.addTag`).

## [v2.3.0] - 2026-12-28

### Added — Enterprise Shell, Accessibility, Security & 383 Vector Icons
- **80 New Curated Vector Icons (`icons/catalog_d.go`)** — bringing the library from 303 to **383 SVG icons** across **15 categories**, adding:
  - **Business & India (24)**: `ReceiptRupee`, `BadgeRupee`, `Banknote`, `Coins`, `PiggyBank`, `HandCoins`, `Scale`, `Stamp`, `FileBadge`, `Target`, `Presentation`, `Kanban`, `Workflow`, `Webhook`, `KeySquare`, `ShieldAlert`, `PackageCheck`, `PackageX`, `WalletPlus`, `ChartCandlestick`, `Signature`, `QrUpi`, `BuildingGov`, `Crosshair`.
  - **AI, Cloud & Dev (28)**: `Brain`, `Bot`, `CpuChip`, `MemoryStick`, `Network`, `Router`, `ShieldKey`, `ScanFace`, `ScanBarcode`, `BugOff`, `GitPullRequest`, `GitCommit`, `GitMerge`, `ContainerIcon`, `Boxes`, `CloudCog`, `CloudOff`, `RadioTower`, `Satellite`, `Radar`, `Binary`, `Braces`, `DatabaseZap`, `Gauge`, `Flask`, `TerminalSquare`, `CodeSquare`, `SparklesWand`.
  - **Accessibility & Everyday Polish (28)**: `Accessibility`, `Ear`, `Glasses`, `Hand`, `Keyboard`, `Mouse`, `Subtitles`, `SpellCheck`, `GlobeLock`, `MapPinned`, `Route`, `TrafficCone`, `Construction`, `ChefHat`, `UtensilsCrossed`, `CalendarCheck`, `CalendarX`, `CalendarClock`, `ClockAlert`, `MoonStar`, `SunMoon`, `VolumeLow`, `BatteryCharging`, `BatteryLow`, `BellRing`, `PhoneIncoming`, `PhoneMissed`, `VideoOff`.
- **Enterprise Shell & Overlays**:
  - `layout.AppShell` (`components/layout/appshell.go`): semantic landmark shell composing `SkipLink`, `Navbar`, optional `Sidebar`, `Breadcrumbs`, `<main id="main-content">`, `Footer`, `BottomNav`, `Overlays`, and `Toasts`.
  - `overlays.CommandPalette` (`components/overlays/command_palette.go`): live-searchable `Ctrl+K` / `Cmd+K` dialog with grouped actions, keyboard shortcuts, arrow-key selection, Enter execution, and localized empty state.
  - `navigation.SkipLink`: visually-hidden-until-focused keyboard bypass link.
  - `composite.UserMenu`, `composite.NotificationCenter` (unread count badge, mark-all-read, empty state), and `composite.DensitySwitcher` (`compact` / `comfortable` / `spacious`).
- **Accessibility, Security & Print Hardening (`render/web`, `assets/gouilib.css`, `assets/gouilib.js`)**:
  - **CSP Nonce**: `web.Options.CSPNonce` / `core.RenderContext.CSPNonce` emitted on inline `<style>` and `<script>` tags.
  - **`<meta name="theme-color">`** dynamically synced on every theme change to tint mobile browser chrome.
  - **System (`auto`) Theme Mode**: follows `prefers-color-scheme: dark` live, exposed right inside `ThemeIconMenu`.
  - **Focus Trap & Restore**: `Tab`/`Shift+Tab` stays inside open modals, drawers, and command palettes and returns focus to the trigger on close/`Escape`.
  - **Roving Arrow-Key Navigation**: `ArrowLeft`/`ArrowRight`/`ArrowUp`/`ArrowDown`/`Home`/`End` across tablists, segmented controls, and menu panels.
  - **Screen-Reader Live Announcer**: `#ui-sr-announcer` + `window.goui.announce(msg)`.
  - **Global Density Modes**: `[data-density="compact"]` and `[data-density="spacious"]` persisted via `gouilib_density` cookie/`localStorage`.
  - **Forced Colors & Print Stylesheets**: `@media (forced-colors: active)` crisp borders/focus rings and clean `@media print` A4/Letter output.
- **i18n Parity**: Added 10 new keys across `MessagesEN`, `MessagesHI`, and `MessagesMR` (`nav.skipToContent`, `density.*`, `notif.*`, `cmd.empty`, `theme.auto`).

## [v2.2.1] - 2026-12-28

### Fixed
- Mobile `.ui-bento-grid` / `.ui-ledger-row` overflow wrapping on narrow viewports (`min-width: 0; max-width: 100%; overflow-wrap: anywhere;`).
- Mobile `.ui-tablist` now wraps cleanly so all tab labels stay visible in EN (`320px`) & MR (`390px`).
- Mobile `.ui-icon-menu-panel` solid surface isolation (`z-index: 130`) with clean bottom-nav clearance.

## [v2.2.0] - 2026-12-28

### Added — 9-Principle UI & Motion Craft Layer
- **Pulse to confirm**: Expanding confirmation ring (`.ui-confirm-pulse`, `data-ui-confirm`, `window.goui.confirm(el, msg)`) with crisp bounce feedback on Save/Confirm/Copy actions.
- **Grow the same element**: Smooth `<details>` accordion/rail disclosure grow animation, `.ui-search-expand` focus-expanding search input, and `[data-ui-expand-target]` `.ui-grow-panel` progressive disclosure.
- **Blur your icon swaps**: Optical `blur(4px) scale(0.76) → blur(0) scale(1)` crossfade (`ui-icon-blur-in` / `window.goui.blurSwap`) across theme Moon/Sun, password Eye/EyeOff, navbar Menu/X, and active menu checkmarks.
- **Rubber-band the edges**: `overscroll-behavior: contain` and elastic spring edge-bounce nudges (`.ui-edge-bounce-*`) on horizontal swipe bars and scrollable modal/drawer/menu lists.
- **Reveal with masks**: Edge-fade `mask-image` cues on mobile swipe strips, `clip-path` curtain reveals on tab panels, and `[data-ui-reveal]` `IntersectionObserver` scroll reveals (with instant reduced-motion fallback).
- **Stage the focus**: `backdrop-filter: blur(6px)` dialog/drawer staging, auto-focus first input/search box on fine-pointer desktops, active field label highlighting, and `.ui-form-staged` gentle sibling dimming.
- **Fitts's Law**: Expanded invisible hit pads (`::before { inset: -6px }`) around compact icon/close buttons and full-row hoverable click targets on checkboxes, radios, and switches.
- **Hick's Law**: Calm single-primary CTA hierarchy and progressive disclosure toggles (`.ui-hick-actions`, `.ui-disclosure-more`).
- **Doherty Threshold**: Snappy `140ms` state transitions and immediate optimistic `.is-confirmed` visual response (`< 16ms`).
- **Showcase & Tests**: Added interactive 9-principle playground in `examples/showcase`, fixed stale theme count inside `demo-modal`, and added `tests/v2_2_test.go`.

## [v2.1.0] - 2026-12-27

### Added — Device Responsive UI, Virtual Keyboard Engine & Icon-Based Picker Menus
- **Responsive Viewport & Safe-Area Tokens (`render/web/web.go`, `assets/gouilib.css`)**: Added `viewport-fit=cover, interactive-widget=resizes-content`, CSS safe-area tokens (`--ui-safe-*`), dynamic `dvh` heights (`--ui-vv-height`), `clamp()` fluid typography/spacing, and Devanagari-safe mobile wrapping.
- **Virtual Keyboard-Friendly Touchscreen Engine (`assets/gouilib.js`, `components/forms/forms.go`)**:
  - Live `window.visualViewport` tracking publishes `--ui-kb-offset` / `--ui-vv-height` and toggles `html.ui-keyboard-open`.
  - Auto-scrolls focused inputs (with label and error hint clearance) completely above the soft keyboard both on `focusin` and after keyboard animation settles.
  - Temporarily tucks `.ui-bottom-nav` and `.ui-fab` while typing; lifts bottom-sheet modals & drawers so Save/Submit stays reachable.
  - Added `InputMode`, `EnterKeyHint`, `AutoCapitalize`, and `AutoComplete` on `forms.InputProps` with automatic touch defaults for `email`, `tel`, `number`, `url`, `search`, `password`, and `OTPInput`, plus `Enter`-to-next-field navigation and clean dismiss on `enterkeyhint="done"`.
- **Icon-Based Language & Theme List Menus (`components/composite/icon_menus.go`)** — recommended default pickers for new projects:
  - `composite.LanguageIconMenu`: compact `icons.Languages` trigger opening a `role="menu"` list with script glyphs (`Aa`/`अ`/`ळ`), native names, active checkmark, and optional Devanagari digits (`०-९`) toggle row.
  - `composite.ThemeIconMenu`: compact `icons.Palette` trigger with live active color dot opening a searchable, scrollable 58-theme list with swatch icons, `Sun`/`Moon` polarity icons, genre tags, and active checkmarks (bottom-sheet layout on `< 640px` phones).
- **Responsive Navigation & Layout Primitives**:
  - Collapsible mobile hamburger drawer inside `navigation.Navbar` (`< 1024px`).
  - `navigation.BottomNav` (thumb-friendly fixed mobile tab bar `< 768px` with safe-area padding).
  - `navigation.ResponsiveSidebar` (persistent rail on desktop, slide-over drawer on mobile/tablet).
  - `layout.ResponsiveGrid`, `layout.ResponsiveStack`, `layout.HideOn`/`ShowOn`, and `layout.ResponsiveRail` (`components/layout/responsive.go`).
- **Component Mobile & Touch Polish**:
  - Opt-in `TableProps.StackOnMobile` converting rows into labeled cards (`data-label`) on `< 640px`.
  - Bottom-sheet `Modal`, full-width `Toast`, swipeable single-row filter/tab bars, 2×2 `MetricStrip`, compact 2-col theme & 4-col icon grids, stacked `DescriptionList`, `>= 44×44px` coarse-pointer tap targets, `16px` phone inputs (prevents iOS auto-zoom), and suppressed sticky hover tooltips on `@media (hover: none)`.
- **Responsive Audit Gates (`audit/audit.go`)**: Added `G08` (missing responsive viewport meta), `R07` (large fixed inline width `>= 400px`), and `R08` (`100vh` instead of `100dvh`).

## [v2.0.0] - 2026-12-24

### Added — Material Edition
- **50 New Material-Based Themes (`theme/materials.go`, `theme/materials_catalog.go`)** — bringing the library from 8 to **58 WCAG-verified themes** (50 material themes + 8 classic presets), complete with live theme search and genre filter pills (`Modern Minimal`, `Editorial`, `Atmospheric`, `Playful`, `Classic`).
- **104 New Social Brand & Everyday Life Vector Icons (`icons/catalog_c.go`)** — expanding the library from 199 to **303 crisp `24×24` SVG icons** across **12 categories**, including `WhatsApp`, `Facebook`, `Instagram`, `YouTube`, `X/Twitter`, `LinkedIn`, `GitHub`, `Telegram`, `Discord`, `Spotify`, `Google`, `Apple`, `Android`, transport, health/medical, food, home, education, tools, weather, and identity icons, with category filter pills.
- **Dynamic Light/Dark Polarity Swap**: Added `data-theme-polarity="light|dark"` on `<html>` so the quick Light/Dark toggle icon stays accurate across all 58+ themes.
- **Upgraded `theme.Theme` Schema & Dealer (`theme/deal.go`)**: Added `Genre`, `Posture`, `Material`, `SurfacePattern`, `Keywords`, `FontDisplay`, `TrackingDisplay`, `DisplayWeight`, plus `Manager.Deal(prompt, count, exclude...)`, `ByGenre`, `Genres`, and `AuditContrast`.
- **Anti-AI-Slop Quality Audit Package (`audit/`) & CLI (`cmd/gouilint`)**: Enforces Floor (`FAIL`) and Reflex (`REFLEX`) gates across XSS/URL safety, icon-button `aria-label`, toggle `aria-pressed`, duplicate IDs, `<html>` `lang` attribute (critical for Devanagari shaping), `<img alt>`, inline hex overuse, competing gradient buttons, uppercase transforms, WCAG contrast across all 58 themes, and EN/HI/MR key parity.
- **Editorial Layout Primitives (`components/layout/editorial.go`)**: `BentoGrid`, `FeatureLedger`, `MetricStrip`, `SplitStudio`, and `Specimen` with tabular numerals (`font-variant-numeric: tabular-nums`) and display typography pairing.
- **Design Decision Stamp (`render/web/web.go`)**: Emits a top CSS comment stamping `theme`, `genre`, `posture`, `surface`, `lang`, and `digits` on every rendered page.
- **Genre-Filterable & Searchable `ThemeSwatchGrid` (`components/composite/composite.go`)**: Filter all 58 materials live by genre and search query with localized `en`/`hi`/`mr` labels.
- **Agent Docs & Skill**: Added `AGENTS.md`, `skills/gouilib/SKILL.md`, and upgraded `AI_USAGE.md` and `README.md` for `v2.0.0`.

### Fixed
- Darkened `nord` theme `Danger.Base` from `#bf616a` to `#b04c56` so white button text meets WCAG AA (`>= 4.5:1`).

## [v1.1.0] - 2026-12-22

### Fixed
- **Clean Focus Ring on Icon/Addon Inputs**: Suppressed the global `:focus-visible` outline and `box-shadow` on `.ui-input`, `.ui-textarea`, `.ui-select`, `.ui-stepper-field`, `.ui-otp-box`, and `.ui-picker-select` so the focus ring wraps cleanly around `.ui-input-wrap` / `.ui-number-input` without cutting a vertical blue bar across the left lock/search icon.
- **`PasswordInput` Prop Parity**: `forms.PasswordInput` now honors `Size`, `Invalid` (`aria-invalid="true"` + `.is-invalid`), `Disabled` (`.is-disabled`), and `ReadOnly`, matching `forms.TextInput`, and marks the decorative left lock icon `aria-hidden="true"`.

### Improved
- Input prefix/suffix icons (`.ui-input-icon-left`, `.ui-input-icon-right`) now transition smoothly to `var(--ui-primary)` when their input container is focused.
- Added focus-ring and `PasswordInput` regression tests in `tests/gouilib_test.go`.

## [v1.0.1] - 2026-12-22

### Changed
- Updated Go module path in `go.mod` from `gouilib` to `github.com/narayane88/GoUILib` (matching GitHub repository casing exactly) so external projects can install directly via `go get github.com/narayane88/GoUILib@v1.0.1` without vendoring or a `replace` directive.
- Updated all internal Go import paths across 14 `.go` files and documentation (`README.md`, `AI_USAGE.md`, `CHANGELOG.md`).

## [v1.0.0] - 2026-12-22

### Added
- **Core Primitives (`core/`)**: `Node`, `RenderContext`, safe HTML escaping, `SafeURL`, ARIA/data helpers, `EventBinding`, and pluggable `Renderer` interface.
- **Selection-Based Theme System (`theme/`)**: 8 WCAG-verified preset palettes (`light`, `dark`, `high-contrast` AAA, `nord`, `dracula`, `ocean`, `forest`, `solarized`), runtime `data-theme` switching, `Extend`, `LoadJSON`, and scoped sub-themes.
- **Multilingual Support (`i18n/`)**: Full **English (`en`)**, **Hindi (`hi`, हिन्दी)**, and **Marathi (`mr`, मराठी)** catalogs with 100% key parity, `mr → hi → en` fallback, interpolation, plurals, Devanagari numeral toggle (`०-९`), Indian currency formatting (`₹`), and Devanagari-safe typography/OpenType `locl` rules.
- **Scalable Vector Icon Library (`icons/`)**: **199** built-in `24×24` SVG icons across 10 categories (Navigation, Actions, Status, Files, Communication, Controls, Media, Editor, Finance including `₹` Rupee, System & Misc), live search, and custom icon registration.
- **Complete Button Catalog (`components/buttons`)**: Solid, Soft, Outline, Ghost, Link, Gradient, 7 semantic tones, sizes `xs`–`xl`, shapes (`square`/`rounded`/`pill`/`circle`), Icon-Only, Loading/Spinner, Toggle, Copy-to-Clipboard, Upload, ThemeToggle, Close, Split/Dropdown, Button Groups, Segmented Control, Chips, and FAB / Extended FAB.
- **Essential UI Suite**: Layout, Typography, Forms (Password toggle, Stepper, Slider, OTP, Rating, ColorPicker, FileDropzone), Navigation (Navbar, Sidebar, Breadcrumbs, Tabs, Pagination, Stepper, TreeView, CommandPalette trigger), Overlays (Modal, Drawer, Alert, Tooltip, Toast, Progress, Spinner, Skeleton), Data Display (Table, List, DescriptionList, Accordion, Timeline, Calendar, Sparkline), and Composite Pickers (`ThemeSelectDropdown`, `ThemeSwatchGrid`, `LanguageSelector`, `DigitsToggle`, `IconGallery`).
- **Dual Backends**: `render/web` (pure Go `net/http` SSR) and `render/desktop` (standalone OS app window via Edge/Chrome app mode with zero CGo + `/__goui/action` IPC bridge).
- **Interaction Motion System (`assets/`)**: Radial click ripples, selection spring pops, star-rating cascade, theme transition wash, modal/drawer/menu/tab entrance animations, dismissal fade-out, and `prefers-reduced-motion: reduce` support.
- **Documentation & Showcase**: Interactive dual-mode showcase (`examples/showcase`), `README.md`, `AI_USAGE.md`, and automated test suite (`tests/gouilib_test.go`).

### Fixed (Pre-release Preview Verification)
- Fixed semantic tone button specificity in `assets/gouilib.css` so `Success`, `Warning`, `Danger`, and `Info` display distinct theme colors.
- Added `[hidden] { display: none !important; }` so icon gallery live search visually hides non-matching tiles.
- Added explicit `appearance: none !important` and `::picker-icon { display: none; }` rules on `<select>` controls.
- Localized Marathi/Hindi KPI sub-captions and icon count unit labels.
