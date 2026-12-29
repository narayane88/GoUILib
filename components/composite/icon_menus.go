package composite

import (
	"fmt"
	"strings"

	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/i18n"
	"github.com/narayane88/GoUILib/v3/icons"
	"github.com/narayane88/GoUILib/v3/theme"
)

// IconMenuOptions customizes the compact icon-based Language and Theme list menus.
type IconMenuOptions struct {
	ID            string
	IconOnly      bool          // hides short text badge beside trigger icon (extra compact on phones)
	IncludeDigits bool          // LanguageIconMenu only: shows Devanagari digits (०-९) toggle row inside the menu
	Align         string        // "right" (default) or "left"
	AllowedThemes []string      // ThemeIconMenu only: restrict visible themes to curated IDs
	OnlyGenres    []theme.Genre // ThemeIconMenu only: restrict visible themes to specific genres
}

func scriptGlyph(code string) string {
	switch code {
	case "hi":
		return "अ"
	case "mr":
		return "ळ"
	case "gu":
		return "અ"
	case "bn":
		return "অ"
	case "ta":
		return "அ"
	case "te":
		return "అ"
	case "kn":
		return "ಅ"
	default:
		return "Aa"
	}
}

func shortLangBadge(code string) string {
	switch code {
	case "hi":
		return "हि"
	case "mr":
		return "म"
	case "gu":
		return "ગુ"
	case "bn":
		return "বা"
	case "ta":
		return "த"
	case "te":
		return "తె"
	case "kn":
		return "ಕ"
	default:
		return strings.ToUpper(code)
	}
}

// LanguageIconMenu renders a compact icon-based language switcher button that opens
// a clean list menu showing script badges, native names, English subtitles, active checkmarks,
// and an optional Devanagari digits (०-९) toggle row. Ideal default for new projects.
func LanguageIconMenu(cat *i18n.Catalog, opts ...IconMenuOptions) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if cat == nil {
			cat = i18n.DefaultCatalog
		}
		var o IconMenuOptions
		if len(opts) > 0 {
			o = opts[0]
		}
		menuID := o.ID
		if menuID == "" {
			menuID = "ui-lang-icon-menu"
		}
		alignCls := "ui-icon-menu-panel"
		if o.Align == "left" {
			alignCls = core.Classes(alignCls, "is-left")
		}
		active := ctx.Lang()
		openLabel := ctx.T("lang.openMenu", "Select language")

		triggerKids := []core.Node{icons.Render(icons.Languages, icons.Options{Size: core.SizeSM})}
		if !o.IconOnly {
			triggerKids = append(triggerKids, core.H("span", core.Attrs{"class": "ui-imenu-code"}, core.Text(shortLangBadge(active))))
		}
		triggerCls := "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-sm ui-imenu-trigger"
		if o.IconOnly {
			triggerCls = "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-sm ui-btn-icon ui-imenu-trigger"
		}
		trigger := core.H("button", core.Attrs{
			"type":                 "button",
			"class":                triggerCls,
			"aria-haspopup":        "menu",
			"aria-expanded":        "false",
			"aria-controls":        menuID,
			"aria-label":           openLabel,
			"title":                openLabel,
			"data-ui-dropdown-btn": menuID,
		}, triggerKids...)

		items := make([]core.Node, 0, len(cat.Locales())+2)
		for _, loc := range cat.Locales() {
			isAct := loc.Code == active
			rowCls := "ui-menu-item ui-imenu-row"
			if isAct {
				rowCls = core.Classes(rowCls, "is-active")
			}
			items = append(items, core.H("button", core.Attrs{
				"type":             "button",
				"class":            rowCls,
				"role":             "menuitemradio",
				"aria-checked":     fmt.Sprintf("%v", isAct),
				"lang":             loc.Code,
				"data-ui-set-lang": loc.Code,
			},
				core.H("span", core.Attrs{"class": "ui-imenu-glyph", "aria-hidden": "true"}, core.Text(scriptGlyph(loc.Code))),
				core.H("span", core.Attrs{"class": "ui-imenu-text"},
					core.H("span", core.Attrs{"class": "ui-imenu-title"}, core.Text(loc.NativeName)),
					core.H("span", core.Attrs{"class": "ui-imenu-sub"}, core.Text(loc.Name)),
				),
				core.If(isAct, core.H("span", core.Attrs{"class": "ui-imenu-check", "aria-hidden": "true"}, icons.Render(icons.Check, icons.Options{Size: core.SizeXS}))),
			))
		}

		if o.IncludeDigits {
			dLabel := ctx.T("lang.digits", "Devanagari Digits (०-९)")
			dCls := "ui-menu-item ui-imenu-row"
			if ctx.DevanagariDigits {
				dCls = core.Classes(dCls, "is-active")
			}
			items = append(items,
				core.H("div", core.Attrs{"class": "ui-menu-divider", "role": "separator"}),
				core.H("button", core.Attrs{
					"type":                  "button",
					"class":                 dCls,
					"role":                  "menuitemcheckbox",
					"aria-checked":          fmt.Sprintf("%v", ctx.DevanagariDigits),
					"data-ui-digits-toggle": "true",
				},
					core.H("span", core.Attrs{"class": "ui-imenu-glyph", "aria-hidden": "true"}, core.Text("०९")),
					core.H("span", core.Attrs{"class": "ui-imenu-text"},
						core.H("span", core.Attrs{"class": "ui-imenu-title"}, core.Text(dLabel)),
					),
					core.If(ctx.DevanagariDigits, core.H("span", core.Attrs{"class": "ui-imenu-check", "aria-hidden": "true"}, icons.Render(icons.Check, icons.Options{Size: core.SizeXS}))),
				),
			)
		}

		panel := core.H("div", core.Attrs{
			"id":     menuID,
			"class":  core.Classes("ui-menu-panel", alignCls),
			"role":   "menu",
			"hidden": core.BoolAttrValue,
		},
			core.H("div", core.Attrs{"class": "ui-imenu-header"}, core.Text(ctx.T("lang.choose", "Choose Language"))),
			core.H("div", core.Attrs{"class": "ui-imenu-list"}, items...),
		)
		return core.H("div", core.Attrs{"class": "ui-dropdown ui-imenu"}, trigger, panel).Render(ctx)
	})
}

// ThemeIconMenu renders a compact icon-based theme picker button (palette icon + live color dot)
// opening a searchable, scrollable list of all registered themes with swatch icons, polarity icons,
// genre tags, and active checkmarks. Adapts cleanly as a bottom sheet on phones (< 640px).
func ThemeIconMenu(mgr *theme.Manager, activeID string, opts ...IconMenuOptions) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if mgr == nil {
			mgr = theme.DefaultManager
		}
		if activeID == "" {
			activeID = ctx.Theme()
		}
		var o IconMenuOptions
		if len(opts) > 0 {
			o = opts[0]
		}
		menuID := o.ID
		if menuID == "" {
			menuID = "ui-theme-icon-menu"
		}
		alignCls := "ui-icon-menu-panel ui-theme-menu-panel"
		if o.Align == "left" {
			alignCls = core.Classes(alignCls, "is-left")
		}
		openLabel := ctx.T("theme.openMenu", "Select theme")

		trigger := core.H("button", core.Attrs{
			"type":                 "button",
			"class":                "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-sm ui-btn-icon ui-imenu-trigger",
			"aria-haspopup":        "menu",
			"aria-expanded":        "false",
			"aria-controls":        menuID,
			"aria-label":           openLabel,
			"title":                openLabel,
			"data-ui-dropdown-btn": menuID,
		},
			icons.Render(icons.Palette, icons.Options{Size: core.SizeSM}),
			core.H("span", core.Attrs{"class": "ui-imenu-dot", "aria-hidden": "true"}),
		)

		searchPH := ctx.T("theme.searchPlaceholder", "Search themes...")
		searchBox := core.H("div", core.Attrs{"class": "ui-imenu-search"},
			core.H("div", core.Attrs{"class": "ui-input-wrap ui-input-sm"},
				core.H("span", core.Attrs{"class": "ui-input-icon-left", "aria-hidden": "true"}, icons.Render(icons.SearchIcon, icons.Options{Size: core.SizeXS})),
				core.H("input", core.Attrs{
					"type":                      "search",
					"class":                     "ui-input",
					"placeholder":               searchPH,
					"aria-label":                searchPH,
					"data-ui-theme-menu-filter": menuID,
					"inputmode":                 "search",
					"enterkeyhint":              "search",
				}),
			),
		)

		rows := make([]core.Node, 0, len(mgr.List())+2)
		isAuto := activeID == "auto"
		autoCls := "ui-menu-item ui-imenu-row ui-tmenu-row"
		if isAuto {
			autoCls = core.Classes(autoCls, "is-active")
		}
		rows = append(rows, core.H("button", core.Attrs{
			"type":                "button",
			"class":               autoCls,
			"role":                "menuitemradio",
			"aria-checked":        fmt.Sprintf("%v", isAuto),
			"data-ui-set-theme":   "auto",
			"data-theme-polarity": "auto",
			"data-tmenu-search":   "auto system os light dark follow device",
		},
			core.H("span", core.Attrs{"class": "ui-imenu-glyph", "aria-hidden": "true"}, icons.Render(icons.SunMoon, icons.Options{Size: core.SizeXS})),
			core.H("span", core.Attrs{"class": "ui-imenu-text"},
				core.H("span", core.Attrs{"class": "ui-imenu-title"}, core.Text(ctx.T("theme.auto", "System (Auto)"))),
				core.H("span", core.Attrs{"class": "ui-imenu-sub"}, core.Text("OS Light / Dark")),
			),
			core.If(isAuto, core.H("span", core.Attrs{"class": "ui-imenu-check", "aria-hidden": "true"}, icons.Render(icons.Check, icons.Options{Size: core.SizeXS}))),
		))
		rows = append(rows, core.H("div", core.Attrs{"class": "ui-menu-divider", "role": "separator"}))

		allowedSet := make(map[string]struct{}, len(o.AllowedThemes))
		for _, id := range o.AllowedThemes {
			allowedSet[id] = struct{}{}
		}
		genreSet := make(map[theme.Genre]struct{}, len(o.OnlyGenres))
		for _, g := range o.OnlyGenres {
			genreSet[g] = struct{}{}
		}
		shownCount := 0
		for _, t := range mgr.List() {
			if len(allowedSet) > 0 {
				if _, ok := allowedSet[t.ID]; !ok {
					continue
				}
			}
			if len(genreSet) > 0 {
				if _, ok := genreSet[t.Genre]; !ok {
					continue
				}
			}
			shownCount++
			isAct := t.ID == activeID
			rowCls := "ui-menu-item ui-imenu-row ui-tmenu-row"
			if isAct {
				rowCls = core.Classes(rowCls, "is-active")
			}
			name := t.Name
			if t.NameKey != "" {
				name = ctx.T(t.NameKey, t.Name)
			}
			genreLabel := ctx.T("theme.genre."+string(t.Genre), string(t.Genre))
			polIcon := icons.Sun
			if t.Polarity == theme.PolarityDark {
				polIcon = icons.Moon
			}
			hay := strings.ToLower(t.ID + " " + t.Name + " " + string(t.Genre) + " " + string(t.Polarity))
			swatchIcon := core.H("span", core.Attrs{"class": "ui-imenu-swatch", "aria-hidden": "true"},
				core.H("span", core.Attrs{"style": core.Style("background", t.Preview[0])}),
				core.H("span", core.Attrs{"style": core.Style("background", t.Preview[1])}),
				core.H("span", core.Attrs{"style": core.Style("background", t.Preview[2])}),
			)
			rows = append(rows, core.H("button", core.Attrs{
				"type":                "button",
				"class":               rowCls,
				"role":                "menuitemradio",
				"aria-checked":        fmt.Sprintf("%v", isAct),
				"data-ui-set-theme":   t.ID,
				"data-theme-polarity": string(t.Polarity),
				"data-tmenu-search":   hay,
			},
				swatchIcon,
				core.H("span", core.Attrs{"class": "ui-imenu-text"},
					core.H("span", core.Attrs{"class": "ui-imenu-title"}, core.Text(name)),
					core.H("span", core.Attrs{"class": "ui-imenu-sub"}, core.Text(genreLabel)),
				),
				core.H("span", core.Attrs{"class": "ui-imenu-pol", "aria-hidden": "true"}, icons.Render(polIcon, icons.Options{Size: core.SizeXS})),
				core.H("span", core.Attrs{"class": "ui-imenu-check", "aria-hidden": "true"}, icons.Render(icons.Check, icons.Options{Size: core.SizeXS})),
			))
		}

		panel := core.H("div", core.Attrs{
			"id":     menuID,
			"class":  core.Classes("ui-menu-panel", alignCls),
			"role":   "menu",
			"hidden": core.BoolAttrValue,
		},
			core.H("div", core.Attrs{"class": "ui-imenu-header"},
				core.H("span", nil, core.Text(ctx.T("theme.choose", "Choose Theme"))),
				core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(ctx.Digits(fmt.Sprintf("%d", shownCount)))),
			),
			searchBox,
			core.H("div", core.Attrs{"class": "ui-imenu-list ui-tmenu-list"}, rows...),
		)
		return core.H("div", core.Attrs{"class": "ui-dropdown ui-imenu"}, trigger, panel).Render(ctx)
	})
}
