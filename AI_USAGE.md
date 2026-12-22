# GoUILib — AI Assistant Usage Guide

Use this document as context when asking an AI coding assistant to build Web or Desktop UIs with **GoUILib**.

---

## 1. Library Overview & Stack
- **Language / Runtime**: Pure Go `1.26`, **zero external dependencies** (standard library only).
- **Module Path**: `github.com/narayane88/GoUILib` (install directly with `go get github.com/narayane88/GoUILib@v1.1.0`).
- **Targets**:
  - `github.com/narayane88/GoUILib/render/web` — standard `net/http` SSR renderer (`http.HandlerFunc`)
  - `github.com/narayane88/GoUILib/render/desktop` — standalone native app window launcher (Edge/Chrome `--app` mode, zero CGo) with `/__goui/action` JSON IPC bridge
- **Themes (8 presets)**: `light`, `dark`, `high-contrast`, `nord`, `dracula`, `ocean`, `forest`, `solarized`
- **Languages (3 built-in)**: English (`en`), Hindi (`hi`, हिन्दी), Marathi (`mr`, मराठी) with Devanagari-safe typography, `mr → hi → en` fallback, optional Devanagari digits (`०-९`), and Indian currency formatting (`₹12,45,680`).
- **Icons**: **199** built-in `24×24` SVG icons (`currentColor`, theme-tintable) across 10 categories.
- **Built-in Motion**: Click ripples, selection spring pops, star-rating cascade, modal/drawer/tab transitions, and `prefers-reduced-motion: reduce` support.

---

## 2. Package Map

| Import Path | Purpose | Key Entry Points |
| :--- | :--- | :--- |
| `github.com/narayane88/GoUILib/core` | Base primitives & escaping | `Node`, `NodeFunc`, `RenderContext`, `H`, `Text`, `Raw`, `Fragment`, `If`, `IfElse`, `Map`, `Attrs`, `Classes`, `SafeURL`, `Size`, `Tone`, `On` |
| `github.com/narayane88/GoUILib/theme` | Token schema & 8 presets | `DefaultManager`, `NewManager`, `List`, `Resolve`, `Extend`, `LoadJSON`, `EmitAllCSS`, `ContrastRatio` |
| `github.com/narayane88/GoUILib/i18n` | EN / HI / MR catalog & formatters | `DefaultCatalog`, `T`, `Plural`, `ConfigureContext`, `ToDevanagariDigits`, `ToASCIIDigits`, `FormatINR`, `FormatDate` |
| `github.com/narayane88/GoUILib/icons` | 199 scalable vector SVG icons | `Render`, `SVG`, `Register`, `Search`, `ByCategory`, `Count`, `Options`, constants (`icons.Save`, `icons.Rupee`, `icons.Palette`, ...) |
| `github.com/narayane88/GoUILib/components/buttons` | Complete button system | `Button`, `Primary`, `Secondary`, `Outline`, `Ghost`, `LinkButton`, `Gradient`, `Success`, `Warning`, `Danger`, `Info`, `Icon`, `Copy`, `ToggleButton`, `UploadButton`, `ThemeToggleButton`, `CloseButton`, `FAB`, `Group`, `SplitButton`, `SegmentedControl`, `ChipButton` |
| `github.com/narayane88/GoUILib/components/layout` | Structural layout containers | `Container`, `Section`, `HStack`, `VStack`, `Grid`, `AutoGrid`, `Card`, `Panel`, `Divider`, `VerticalDivider`, `Spacer`, `ScrollArea`, `SplitPane`, `AspectRatio` |
| `github.com/narayane88/GoUILib/components/typography` | Text & display elements | `Heading`, `Text`, `Muted`, `Caption`, `Label`, `Code`, `CodeBlock`, `Blockquote`, `Kbd`, `Badge`, `DotBadge`, `Tag`, `Avatar`, `AvatarGroup`, `Stat`, `EmptyState` |
| `github.com/narayane88/GoUILib/components/forms` | Form controls | `FormField`, `TextInput`, `PasswordInput`, `SearchInput`, `NumberInput`, `Textarea`, `Select`, `Checkbox`, `RadioGroup`, `Switch`, `Slider`, `ColorPicker`, `FileDropzone`, `OTPInput`, `Rating`, `Fieldset` |
| `github.com/narayane88/GoUILib/components/navigation` | App navigation | `Navbar`, `Sidebar`, `Breadcrumbs`, `Tabs`, `Pagination`, `Stepper`, `Link`, `TreeView`, `CommandPaletteTrigger` |
| `github.com/narayane88/GoUILib/components/overlays` | Dialogs & feedback | `Alert`, `Modal`, `Drawer`, `Tooltip`, `ToastContainer`, `ToastTrigger`, `ProgressBar`, `Spinner`, `Skeleton` |
| `github.com/narayane88/GoUILib/components/data` | Data display | `Table`, `List`, `DescriptionList`, `Accordion`, `Timeline`, `Sparkline`, `CalendarMonth` |
| `github.com/narayane88/GoUILib/components/composite` | Ready-made pickers | `ThemeSelectDropdown`, `ThemeSwatchGrid`, `LanguageSelector`, `DigitsToggle`, `IconGallery` |
| `github.com/narayane88/GoUILib/render/web` | HTTP/SSR page shell | `web.New(web.Options{...})`, `Handler`, `RenderPage`, `ContextFromRequest` |
| `github.com/narayane88/GoUILib/render/desktop` | Desktop window + IPC | `desktop.New(desktop.Config{...})`, `Run(ctx, pageFn)` |
| `github.com/narayane88/GoUILib/assets` | Embedded CSS & JS | `assets.BaseCSS`, `assets.BaseJS` |

---

## 3. Minimal Copy-Paste Patterns

### Web App (`net/http`)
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
	r := web.New(web.Options{
		Themes:  theme.DefaultManager,
		Catalog: i18n.DefaultCatalog,
	})
	http.HandleFunc("/", r.Handler(
		func(ctx *core.RenderContext) string { return "My App" },
		func(ctx *core.RenderContext) core.Node {
			return layout.Container("lg",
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

### Desktop App + Go IPC Callback
```go
app := desktop.New(desktop.Config{
	Title:  "My Desktop App",
	Width:  1280,
	Height: 820,
	OnAction: func(action, payload string) (map[string]any, error) {
		return map[string]any{"toast": "Handled: " + action, "tone": "success"}, nil
	},
})
if err := app.Run(ctx, buildPage); err != nil {
	log.Fatal(err)
}
```

---

## 4. Rules for AI Assistants Modifying or Extending GoUILib
1. **Use semantic CSS tokens only**: Always style with `var(--ui-bg-surface)`, `var(--ui-fg-primary)`, `var(--ui-primary)`, `var(--ui-border-default)`, etc. Never hardcode light/dark hex colors inside components.
2. **Keep `.ui-tone-*` working**: Do not redefine `--t-*` after `.ui-tone-*` selectors in `assets/gouilib.css`.
3. **Preserve `[hidden] { display: none !important; }`**: Required so flex/grid components (icon tiles, modals, drawers, menus, tab panels) hide reliably.
4. **Always escape user text**: Use `core.Text(s)` for text content and `core.SafeURL(u)` for `href`/`src`. Reserve `core.Raw(s)` strictly for trusted registered SVGs/markup.
5. **Multilingual parity**: Whenever adding a built-in message key to `i18n/messages.go`, add it to **all three maps**: `MessagesEN`, `MessagesHI`, and `MessagesMR`.
6. **Respect accessibility**:
   - Every icon-only button needs an `aria-label`.
   - Toggle buttons must expose `aria-pressed`.
   - Keep `lang` on `<html>` (`en`, `hi`, `mr`) so Devanagari OpenType shaping (`ळ`, `ऱ`, conjuncts) works properly.
   - Respect `prefers-reduced-motion: reduce` for any new animation.
7. **Always verify before finishing**:
   ```bash
   go vet ./... && go test -v ./... && go build ./...
   ```

---

## 5. Handy Interactive Data Attributes (Built-in JS Runtime)
- `data-ui-set-theme="<id>"` — switch active theme & persist cookie/localStorage
- `data-ui-theme-toggle="true"` — toggle light/dark polarity
- `data-ui-set-lang="en|hi|mr"` — switch locale & persist
- `data-ui-digits-toggle="true"` — toggle Western (`0-9`) / Devanagari (`०-९`) digits
- `data-ui-copy="<text>"` — copy to clipboard with toast + label swap
- `data-ui-modal-open="<id>"` / `data-ui-modal-close="<id>"` — open/close modal or drawer
- `data-ui-toast="<msg>"` + `data-toast-tone="success|warning|danger|info"` — show toast
- `data-ui-on-click="<action>"` + `data-ui-click-payload="<val>"` — fire Desktop IPC callback
- `data-ui-icon-filter="true"` — live-filter `#ui-icon-grid` tiles

---

## 6. Example Prompt You Can Paste Into Any AI Tool
> "Using `GoUILib` (see `AI_USAGE.md`), build a responsive dashboard screen with a `Navbar`, `ThemeSwatchGrid`, `LanguageSelector` (`en`/`hi`/`mr`), KPI `Stat` cards using `i18n.FormatINR`, a `Table` of records, a `Modal` creation form using `forms.FormField` and `buttons.Primary`/`Danger`, and wire Desktop IPC actions."
