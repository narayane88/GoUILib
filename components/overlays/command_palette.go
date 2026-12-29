package overlays

import (
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// CommandItem describes a single searchable action or navigation item inside CommandPalette.
type CommandItem struct {
	ID          string
	Label       string
	Description string
	Icon        icons.Name
	Shortcut    []string // e.g. []string{"Ctrl", "S"} or []string{"G", "H"}
	Href        string   // navigates to URL / anchor when selected
	Keywords    string   // extra search tokens
	Action      string   // optional IPC action name (data-ui-on-click)
	Payload     string   // optional IPC payload
	SetTheme    string   // optional theme ID to apply on select
	SetLang     string   // optional locale code to apply on select
	OpenModal   string   // optional modal/drawer ID to open on select
	Toast       string   // optional toast message shown on select
	ToastTone   core.Tone
}

// CommandGroup groups related CommandItems under a labeled heading.
type CommandGroup struct {
	Heading string
	Items   []CommandItem
}

// CommandPaletteProps configures the Ctrl+K searchable CommandPalette overlay.
type CommandPaletteProps struct {
	ID          string
	Title       string // accessible dialog title (defaults to "Command Palette")
	Placeholder string // search box placeholder
	Groups      []CommandGroup
	FooterHint  string // optional bottom keyboard hint text
}

// CommandPalette renders a hidden-by-default, keyboard-navigable Ctrl+K / Cmd+K overlay
// with live client-side filtering, arrow-key selection, focus trap, and accessible announcements.
func CommandPalette(p CommandPaletteProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		id := p.ID
		if id == "" {
			id = "ui-command-palette"
		}
		title := p.Title
		if title == "" {
			title = ctx.T("nav.commandHint", "Type a command or search...")
		}
		placeholder := p.Placeholder
		if placeholder == "" {
			placeholder = ctx.T("nav.commandHint", "Type a command or search...")
		}
		titleID := id + "-title"
		inputID := id + "-input"
		emptyText := ctx.T("cmd.empty", "No matching commands")
		hint := p.FooterHint
		if hint == "" {
			hint = "↑↓ Navigate · Enter Select · Esc Close"
		}

		groupNodes := make([]core.Node, 0, len(p.Groups)+1)
		for _, g := range p.Groups {
			if len(g.Items) == 0 {
				continue
			}
			itemNodes := make([]core.Node, 0, len(g.Items))
			for _, it := range g.Items {
				hay := strings.ToLower(strings.TrimSpace(it.Label + " " + it.Description + " " + g.Heading + " " + it.Keywords))
				ic := it.Icon
				if ic == "" {
					ic = icons.ArrowRight
				}

				var kbdNodes []core.Node
				if len(it.Shortcut) > 0 {
					keys := make([]core.Node, 0, len(it.Shortcut))
					for _, k := range it.Shortcut {
						keys = append(keys, core.H("kbd", core.Attrs{"class": "ui-kbd"}, core.Text(k)))
					}
					kbdNodes = append(kbdNodes, core.H("span", core.Attrs{"class": "ui-kbd-group"}, keys...))
				}

				kids := make([]core.Node, 0, 3)
				kids = append(kids, core.H("span", core.Attrs{"class": "ui-cmd-item-icon", "aria-hidden": "true"}, icons.Render(ic, icons.Options{Size: core.SizeSM})))
				textKids := []core.Node{
					core.H("span", core.Attrs{"class": "ui-cmd-item-label"}, core.Text(it.Label)),
				}
				if it.Description != "" {
					textKids = append(textKids, core.H("span", core.Attrs{"class": "ui-cmd-item-desc"}, core.Text(it.Description)))
				}
				kids = append(kids, core.H("span", core.Attrs{"class": "ui-cmd-item-text"}, textKids...))
				kids = append(kids, kbdNodes...)

				attrs := core.Attrs{
					"class":               "ui-cmd-item",
					"role":                "option",
					"aria-selected":       "false",
					"data-ui-cmd-item":    "true",
					"data-cmd-search":     hay,
					"data-ui-modal-close": id,
					"tabindex":            "-1",
				}
				if it.ID != "" {
					attrs["id"] = it.ID
				}
				if it.SetTheme != "" {
					attrs["data-ui-set-theme"] = it.SetTheme
				}
				if it.SetLang != "" {
					attrs["data-ui-set-lang"] = it.SetLang
				}
				if it.OpenModal != "" {
					attrs["data-ui-modal-open"] = it.OpenModal
				}
				if it.Action != "" {
					attrs["data-ui-on-click"] = it.Action
					if it.Payload != "" {
						attrs["data-ui-click-payload"] = it.Payload
					}
				}
				if it.Toast != "" {
					attrs["data-ui-toast"] = it.Toast
					tone := it.ToastTone
					if tone == "" {
						tone = core.ToneSuccess
					}
					attrs["data-toast-tone"] = string(tone)
				}

				if it.Href != "" {
					attrs["href"] = core.SafeURL(it.Href)
					itemNodes = append(itemNodes, core.H("a", attrs, kids...))
				} else {
					attrs["type"] = "button"
					itemNodes = append(itemNodes, core.H("button", attrs, kids...))
				}
			}
			var gk []core.Node
			if g.Heading != "" {
				gk = append(gk, core.H("div", core.Attrs{"class": "ui-cmd-group-heading", "role": "presentation"}, core.Text(g.Heading)))
			}
			gk = append(gk, itemNodes...)
			groupNodes = append(groupNodes, core.H("div", core.Attrs{"class": "ui-cmd-group", "data-ui-cmd-group": "true"}, gk...))
		}

		groupNodes = append(groupNodes, core.H("div", core.Attrs{
			"class":             "ui-cmd-empty",
			"data-ui-cmd-empty": "true",
			"hidden":            core.BoolAttrValue,
		},
			icons.Render(icons.SearchIcon, icons.Options{Size: core.SizeMD}),
			core.H("span", nil, core.Text(emptyText)),
		))

		dialog := core.H("div", core.Attrs{
			"class":           "ui-cmd-dialog",
			"role":            "dialog",
			"aria-modal":      "true",
			"aria-labelledby": titleID,
		},
			core.H("h2", core.Attrs{"id": titleID, "class": "ui-sr-only"}, core.Text(title)),
			core.H("div", core.Attrs{"class": "ui-cmd-search-bar"},
				core.H("span", core.Attrs{"class": "ui-cmd-search-icon", "aria-hidden": "true"}, icons.Render(icons.SearchIcon, icons.Options{Size: core.SizeMD})),
				core.H("input", core.Attrs{
					"id":                 inputID,
					"type":               "search",
					"class":              "ui-cmd-input",
					"placeholder":        placeholder,
					"aria-label":         placeholder,
					"autocomplete":       "off",
					"spellcheck":         "false",
					"inputmode":          "search",
					"enterkeyhint":       "go",
					"data-ui-cmd-filter": id,
				}),
				core.H("button", core.Attrs{
					"type":                "button",
					"class":               "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-xs ui-cmd-esc",
					"data-ui-modal-close": id,
					"aria-label":          ctx.T("action.close", "Close"),
				}, core.H("kbd", core.Attrs{"class": "ui-kbd"}, core.Text("Esc"))),
			),
			core.H("div", core.Attrs{"class": "ui-cmd-list", "role": "listbox", "aria-label": title}, groupNodes...),
			core.H("div", core.Attrs{"class": "ui-cmd-footer"},
				core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(hint)),
			),
		)

		return core.H("div", core.Attrs{
			"id":                  id,
			"class":               "ui-modal-backdrop ui-cmd-backdrop",
			"hidden":              core.BoolAttrValue,
			"data-ui-modal":       "true",
			"data-ui-cmd-palette": "true",
			"data-ui-modal-close": id,
		}, dialog).Render(ctx)
	})
}
