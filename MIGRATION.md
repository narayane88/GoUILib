# Migrating from GoUILib `v3` → `v4`

GoUILib `v4.0.0` batches every intentional breaking change into a single crisp major release while adding modern CSS (`@layer`, `@container`, `oklch()`) and modular stylesheet sources.

## 1. Update Go Module Path

```bash
go get github.com/narayane88/GoUILib/v4@v4.0.0
```

Replace every import prefix across your `.go` files:

```go
// Before (v3)
import "github.com/narayane88/GoUILib/v3/components/layout"

// After (v4)
import "github.com/narayane88/GoUILib/v4/components/layout"
```

## 2. `layout.Panel` → `layout.Panel` (neutral) & `layout.ThemedPanel`

Previously, `layout.Panel(themeID, children...)` took a `themeID` as its first argument, which made it easy to accidentally pass a title string into `data-theme`.

```go
// Before (v3) — neutral panel required empty string
layout.Panel("", child)
// Scoped theme panel
layout.Panel("dracula", child)

// After (v4)
layout.Panel(child)
layout.ThemedPanel("dracula", child)
```

## 3. CSS `@layer` Cascade Layers

All GoUILib styles are now organized inside:

```css
@layer tokens, base, components, utilities;
```

Any **unlayered** CSS rule in your application now cleanly overrides GoUILib defaults without needing `!important`.

## 4. Modular CSS Source Files

The former monolithic `assets/gouilib.css` is now split into embedded modules under `assets/css/`:
- `00_layers.css` (`@layer` declaration & `oklch()` progressive enhancement)
- `base.css` (reset, Devanagari line-height, focus rings, `[hidden]`, icons)
- `components.css` (core, responsive, enterprise & data/power-form components)
- `motion.css` (9-principle interaction & motion craft)
- `domain.css` (Invoice, Chat, Kanban, Countdown, SpotlightTour & `@container` queries)
- `rtl.css` (RTL logical alignment overrides)

`assets.BaseCSS` continues to expose the complete concatenated stylesheet, so consumers calling `render/web` or `assets.WriteStaticDir` need **zero changes**.
