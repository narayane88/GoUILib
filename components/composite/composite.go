package composite

import (
	"fmt"

	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/i18n"
	"github.com/narayane88/GoUILib/v3/icons"
	"github.com/narayane88/GoUILib/v3/theme"
)

// ThemeSelectDropdown renders a compact dropdown selector for choosing among all themes.
func ThemeSelectDropdown(mgr *theme.Manager, activeID string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if mgr == nil {
			mgr = theme.DefaultManager
		}
		if activeID == "" {
			activeID = ctx.Theme()
		}
		var opts []core.Node
		for _, t := range mgr.List() {
			label := t.Name
			if t.NameKey != "" {
				label = ctx.T(t.NameKey, t.Name)
			}
			oa := core.Attrs{"value": t.ID, "data-theme-polarity": string(t.Polarity)}
			oa.SetBool("selected", t.ID == activeID)
			opts = append(opts, core.H("option", oa, core.Text(label)))
		}
		return core.H("div", core.Attrs{"class": "ui-picker-wrap"},
			core.H("span", core.Attrs{"class": "ui-picker-icon"}, icons.Render(icons.Palette, icons.Options{Size: core.SizeSM})),
			core.H("select", core.Attrs{
				"class":               "ui-picker-select",
				"data-ui-theme-select": "true",
				"aria-label":          ctx.T("theme.choose", "Choose Theme"),
			}, opts...),
			core.H("span", core.Attrs{"class": "ui-picker-chevron"}, icons.Render(icons.ChevronDown, icons.Options{Size: core.SizeXS})),
		).Render(ctx)
	})
}

// ThemeSwatchGrid renders interactive preview swatch cards for every registered theme,
// with a genre filter bar and live search across the material catalog.
// SwatchGridOptions restricts which themes appear inside ThemeSwatchGrid.
type SwatchGridOptions struct {
	AllowedThemes []string
	OnlyGenres    []theme.Genre
}

func ThemeSwatchGrid(mgr *theme.Manager, activeID string, opts ...SwatchGridOptions) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if mgr == nil {
			mgr = theme.DefaultManager
		}
		if activeID == "" {
			activeID = ctx.Theme()
		}
		var o SwatchGridOptions
		if len(opts) > 0 {
			o = opts[0]
		}
		allowedSet := make(map[string]struct{}, len(o.AllowedThemes))
		for _, id := range o.AllowedThemes {
			allowedSet[id] = struct{}{}
		}
		genreSet := make(map[theme.Genre]struct{}, len(o.OnlyGenres))
		for _, g := range o.OnlyGenres {
			genreSet[g] = struct{}{}
		}
		var visibleThemes []*theme.Theme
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
			visibleThemes = append(visibleThemes, t)
		}
		genreCounts := make(map[theme.Genre]int, len(visibleThemes))
		for _, t := range visibleThemes {
			genreCounts[t.Genre]++
		}
		// Build genre filter pills
		genres := mgr.Genres()
		pills := make([]core.Node, 0, len(genres)+1)
		pills = append(pills, core.H("button", core.Attrs{
			"type":                  "button",
			"class":                 "ui-genre-pill is-active",
			"data-ui-genre-filter":  "all",
			"aria-pressed":          "true",
		}, core.Text(ctx.T("theme.genre.all", "All")+" ("+ctx.Digits(fmt.Sprintf("%d", len(visibleThemes)))+")")))
		for _, g := range genres {
			count := genreCounts[g]
			if count == 0 {
				continue
			}
			gLabel := ctx.T("theme.genre."+string(g), string(g))
			pills = append(pills, core.H("button", core.Attrs{
				"type":                 "button",
				"class":                "ui-genre-pill",
				"data-ui-genre-filter": string(g),
				"aria-pressed":         "false",
			}, core.Text(gLabel+" ("+ctx.Digits(fmt.Sprintf("%d", count))+")")))
		}

		cards := make([]core.Node, 0, len(visibleThemes))
		for _, t := range visibleThemes {
			isAct := t.ID == activeID
			cls := "ui-theme-card"
			if isAct {
				cls = core.Classes(cls, "is-active")
			}
			name := t.Name
			if t.NameKey != "" {
				name = ctx.T(t.NameKey, t.Name)
			}
			genreLabel := ctx.T("theme.genre."+string(t.Genre), string(t.Genre))
			swatches := core.H("div", core.Attrs{"class": "ui-theme-swatches", "aria-hidden": "true"},
				core.H("span", core.Attrs{"style": core.Style("background", t.Preview[0])}),
				core.H("span", core.Attrs{"style": core.Style("background", t.Preview[1])}),
				core.H("span", core.Attrs{"style": core.Style("background", t.Preview[2])}),
			)
			descText := t.Material
			if descText == "" {
				descText = t.Description
			}
			searchHay := t.ID + " " + t.Name + " " + string(t.Genre) + " " + string(t.Polarity) + " " + descText
			for _, kw := range t.Keywords {
				searchHay += " " + kw
			}
			cards = append(cards, core.H("button", core.Attrs{
				"type":                "button",
				"class":               cls,
				"data-ui-set-theme":   t.ID,
				"data-theme-genre":    string(t.Genre),
				"data-theme-polarity": string(t.Polarity),
				"data-theme-search":   searchHay,
				"aria-pressed":        fmt.Sprintf("%v", isAct),
				"title":               descText,
			},
				swatches,
				core.H("div", core.Attrs{"class": "ui-theme-card-meta"},
					core.H("span", core.Attrs{"class": "ui-theme-card-name"}, core.Text(name)),
					core.H("span", core.Attrs{"class": "ui-theme-card-mode"}, core.Text(string(t.Polarity))),
				),
				core.H("span", core.Attrs{"class": "ui-theme-card-genre"}, core.Text(genreLabel)),
				core.If(descText != "", core.H("span", core.Attrs{"class": "ui-theme-card-desc"}, core.Text(descText))),
				core.H("span", core.Attrs{"class": "ui-theme-card-check"}, icons.Render(icons.Check, icons.Options{Size: core.SizeXS})),
			))
		}
		return core.Fragment(
			core.H("div", core.Attrs{"class": "ui-theme-toolbar"},
				core.H("div", core.Attrs{"class": "ui-theme-filters", "role": "group", "aria-label": "Filter themes by material genre"}, pills...),
				core.H("div", core.Attrs{"class": "ui-input-wrap ui-input-sm ui-theme-search-wrap"},
					core.H("span", core.Attrs{"class": "ui-input-icon-left", "aria-hidden": "true"}, icons.Render(icons.SearchIcon, icons.Options{Size: core.SizeXS})),
					core.H("input", core.Attrs{
						"type":                  "search",
						"class":                 "ui-input",
						"placeholder":           ctx.T("action.search", "Search") + " themes...",
						"data-ui-theme-filter":  "true",
						"aria-label":            ctx.T("action.search", "Search") + " themes",
					}),
				),
			),
			core.H("div", core.Attrs{"class": "ui-theme-grid", "role": "group", "aria-label": ctx.T("theme.choose", "Choose Theme")}, cards...),
		).Render(ctx)
	})
}

// LanguageSelector renders a native-script switcher for English, Hindi (हिन्दी), and Marathi (मराठी).
func LanguageSelector(cat *i18n.Catalog, mode string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if cat == nil {
			cat = i18n.DefaultCatalog
		}
		active := ctx.Lang()
		if mode == "dropdown" {
			var opts []core.Node
			for _, loc := range cat.Locales() {
				oa := core.Attrs{"value": loc.Code}
				oa.SetBool("selected", loc.Code == active)
				opts = append(opts, core.H("option", oa, core.Text(loc.NativeName)))
			}
			return core.H("div", core.Attrs{"class": "ui-picker-wrap"},
				core.H("span", core.Attrs{"class": "ui-picker-icon"}, icons.Render(icons.Languages, icons.Options{Size: core.SizeSM})),
				core.H("select", core.Attrs{
					"class":              "ui-picker-select",
					"data-ui-lang-select": "true",
					"aria-label":         ctx.T("lang.choose", "Choose Language"),
				}, opts...),
				core.H("span", core.Attrs{"class": "ui-picker-chevron"}, icons.Render(icons.ChevronDown, icons.Options{Size: core.SizeXS})),
			).Render(ctx)
		}
		// Default: segmented native-script pills.
		items := make([]core.Node, 0, len(cat.Locales()))
		for _, loc := range cat.Locales() {
			isAct := loc.Code == active
			cls := "ui-segment-item"
			if isAct {
				cls = core.Classes(cls, "is-active")
			}
			items = append(items, core.H("button", core.Attrs{
				"type":             "button",
				"class":            cls,
				"lang":             loc.Code,
				"data-ui-set-lang": loc.Code,
				"aria-pressed":     fmt.Sprintf("%v", isAct),
			}, core.Text(loc.NativeName)))
		}
		return core.H("div", core.Attrs{"class": "ui-segmented", "role": "group", "aria-label": ctx.T("lang.choose", "Choose Language")}, items...).Render(ctx)
	})
}

// DigitsToggle renders a compact button/toggle to switch between Western (0-9) and Devanagari (०-९) digits.
func DigitsToggle() core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		label := ctx.T("lang.digits", "Devanagari Digits (०-९)")
		cls := "ui-btn ui-btn-outline ui-tone-secondary ui-btn-sm"
		if ctx.DevanagariDigits {
			cls = core.Classes(cls, "is-active")
		}
		return core.H("button", core.Attrs{
			"type":                "button",
			"class":               cls,
			"data-ui-digits-toggle": "true",
			"aria-pressed":        fmt.Sprintf("%v", ctx.DevanagariDigits),
			"title":               label,
		},
			core.Text("०-९"),
		).Render(ctx)
	})
}

// IconGallery renders a live-searchable grid of all registered vector icons with click-to-copy name.
func IconGallery(filterQuery string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		list := icons.Search(filterQuery)
		copiedLabel := ctx.T("action.copied", "Copied!")
		searchPH := ctx.T("form.searchHint", "Search icons...")
		cards := make([]core.Node, 0, len(list))
		for _, m := range list {
			nameStr := string(m.Name)
			searchText := nameStr + " " + string(m.Category) + " " + m.Tags
			cards = append(cards, core.H("button", core.Attrs{
				"type":                 "button",
				"class":                "ui-icon-tile",
				"data-ui-copy":         "icons." + nameStr,
				"data-ui-copied-label": copiedLabel,
				"data-icon-search":     searchText,
				"data-icon-cat":        string(m.Category),
				"title":                nameStr + " (" + string(m.Category) + ")",
			},
				icons.Render(m.Name, icons.Options{Size: core.SizeLG}),
				core.H("span", core.Attrs{"class": "ui-icon-tile-name"}, core.Text(nameStr)),
			))
		}
		unit := "icons"
		switch ctx.Lang() {
		case "hi":
			unit = "आइकन"
		case "mr":
			unit = "आयकॉन"
		}
		cats := icons.Categories()
		catPills := make([]core.Node, 0, len(cats)+1)
		catPills = append(catPills, core.H("button", core.Attrs{
			"type":              "button",
			"class":             "ui-genre-pill is-active",
			"data-ui-icon-cat":  "all",
			"aria-pressed":      "true",
		}, core.Text(ctx.T("theme.genre.all", "All")+" ("+ctx.Digits(fmt.Sprintf("%d", len(list)))+")")))
		for _, c := range cats {
			cnt := len(icons.ByCategory(c))
			if cnt == 0 {
				continue
			}
			catPills = append(catPills, core.H("button", core.Attrs{
				"type":              "button",
				"class":             "ui-genre-pill",
				"data-ui-icon-cat":  string(c),
				"aria-pressed":      "false",
			}, core.Text(string(c)+" ("+ctx.Digits(fmt.Sprintf("%d", cnt))+")")))
		}
		return core.H("div", core.Attrs{"class": "ui-icon-gallery"},
			core.H("div", core.Attrs{"class": "ui-icon-toolbar"},
				core.H("div", core.Attrs{"class": "ui-input-wrap ui-input-md ui-icon-search-wrap"},
					core.H("span", core.Attrs{"class": "ui-input-icon-left", "aria-hidden": "true"}, icons.Render(icons.SearchIcon, icons.Options{Size: core.SizeSM})),
					core.H("input", core.Attrs{
						"type":                "search",
						"class":               "ui-input",
						"placeholder":         searchPH,
						"data-ui-icon-filter": "true",
						"aria-label":          ctx.T("action.search", "Search"),
					}),
				),
				core.H("span", core.Attrs{"class": "ui-badge ui-badge-soft ui-tone-primary", "id": "ui-icon-count", "data-icon-unit": unit},
					core.Text(ctx.Digits(fmt.Sprintf("%d", len(list)))+" "+unit),
				),
			),
			core.H("div", core.Attrs{"class": "ui-icon-cats", "role": "group", "aria-label": "Filter icons by category"}, catPills...),
			core.H("div", core.Attrs{"class": "ui-icon-grid", "id": "ui-icon-grid"}, cards...),
		).Render(ctx)
	})
}
