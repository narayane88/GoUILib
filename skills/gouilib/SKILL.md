---
name: gouilib
description: Build crisp, high-craft Web and Desktop Go UIs using github.com/narayane88/GoUILib/v4 v4.0.0 with 58 material themes, 383 SVG icons, pure-SVG charts, DataGrid, power forms, GST Invoice, Chat, Kanban, partial swap + shared SSE Hub, modular @layer CSS, English/Hindi/Marathi i18n, and automated quality audit gates.
---

# GoUILib v4.0.0 Design & Build Skill

This skill helps AI agents build distinctive, high-craft Go Web and Desktop interfaces with **zero external dependencies**, **58 material themes**, **383 vector icons** (15 categories), **Enterprise AppShell & Ctrl+K CommandPalette**, and first-class **English / Hindi (हिन्दी) / Marathi (मराठी)** support.

## Workflow
1. **Pick a Material Theme (never default blindly)**:
   Use `theme.DefaultManager.Deal(prompt, 3)` to select from 58 themes (50 crafted materials + 8 classic presets):
   - *Editorial*: `studio` (dot-grid proof paper, cadmium orange), `atelier` (warm ivory linen, terracotta)
   - *Modern Minimal*: `cobalt` (hairline technical paper, keycap buttons, electric cobalt)
   - *Atmospheric*: `dusk` (twilight slate, smoked glass, periwinkle/apricot), `terminal` (carbon grid, emerald)
   - *Playful*: `kiln` (warm clay stoneware, ochre & sage)
   - *Classic*: `light`, `dark`, `high-contrast` (AAA), `nord`, `dracula`, `ocean`, `forest`, `solarized`
2. **Compose with Varied Anatomy**:
   Mix `layout.MetricStrip`, `layout.FeatureLedger`, `layout.BentoGrid`, `layout.SplitStudio`, and `layout.Specimen` alongside `buttons`, `forms`, `navigation`, `overlays`, `data`, and `composite`.
3. **Wire Multilingual Support, Icon Menus & Icons**:
   - In new projects, default to `composite.LanguageIconMenu(i18n.DefaultCatalog, composite.IconMenuOptions{IncludeDigits: true})` and `composite.ThemeIconMenu(theme.DefaultManager, ctx.Theme())` inside `navigation.Navbar` for compact desktop + mobile headers.
   - Pass `core.RenderContext` through `i18n.DefaultCatalog.ConfigureContext(ctx, locale, devanagariDigits)`.
   - Use `i18n.FormatINR` for rupee values, `ctx.Digits(...)` for numeric badges/counters, and `EnterKeyHint` / `InputMode` on touchscreen forms so the built-in `visualViewport` engine keeps focused fields visible above the virtual keyboard.
   - Use `icons.Render(icons.<Name>, ...)` from the 383 built-in theme-tintable SVG icons (15 categories incl. Business & India, AI/Cloud/Dev, Accessibility, Social & Brands, and Everyday Life).
   - Use `layout.AppShell`, `navigation.SkipLink`, `overlays.CommandPalette`, `composite.UserMenu`, `composite.NotificationCenter`, and `composite.DensitySwitcher` for enterprise dashboards and SaaS apps.
   - Use `components/charts` (`BarChart`, `LineChart`, `DonutChart`, `RadialGauge`, `Heatmap`, `MeterBar`), `data.DataGrid`, and power forms (`Combobox`, `TagInput`, `DateRangePicker`, `PasswordStrengthMeter`, `FormWizard`, `SignaturePad`, `DualRangeSlider`) with zero external JS libraries.
4. **Verify With Quality Audit Gates**:
   - Run `audit.FullAudit(target, htmlDoc, theme.DefaultManager, i18n.DefaultCatalog)` in tests or run `go run github.com/narayane88/GoUILib/cmd/gouilint`.
   - Zero `FAIL` (Floor) findings allowed before finishing.

## Install
```bash
go get github.com/narayane88/GoUILib/v4@v4.0.0
```
