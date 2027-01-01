package overlays

import (
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// PrintItem represents a single report/print destination inside PrintPickerModal.
type PrintItem struct {
	Title    string
	Subtitle string
	Href     string
	Target   string // defaults to "_blank"
}

// PrintPickerProps configures the reusable universal header Print Picker modal.
type PrintPickerProps struct {
	ID                string // defaults to "ui-print-modal"
	Title             string // defaults to "Print & Reports (Alt+P)"
	PrintCurrentLabel string // defaults to "Print Current Page Now"
	Items             []PrintItem
}

// PrintPickerButton renders a compact header icon button that opens PrintPickerModal.
func PrintPickerButton(modalID, tooltip string) core.Node {
	if modalID == "" {
		modalID = "ui-print-modal"
	}
	if tooltip == "" {
		tooltip = "Print / Reports Menu (Alt+P)"
	}
	return core.H("button", core.Attrs{
		"type":               "button",
		"class":              "ui-print-trigger",
		"data-ui-print-open": modalID,
		"title":              tooltip,
		"aria-label":         "Print Menu",
	},
		icons.Render(icons.Printer, icons.Options{Size: core.SizeSM}),
	)
}

// PrintPickerModal renders a theme-aware modal with a "Print Current Page" action
// and a responsive grid of quick-launch report links. Automatically wired by gouilib.js.
func PrintPickerModal(props PrintPickerProps) core.Node {
	id := props.ID
	if id == "" {
		id = "ui-print-modal"
	}
	title := props.Title
	if title == "" {
		title = "Print & Reports (Alt+P)"
	}
	currentLbl := props.PrintCurrentLabel
	if currentLbl == "" {
		currentLbl = "Print Current Page Now"
	}

	cards := make([]core.Node, 0, len(props.Items))
	for _, it := range props.Items {
		target := it.Target
		if target == "" {
			target = "_blank"
		}
		cards = append(cards, core.H("a", core.Attrs{
			"href":   core.SafeURL(it.Href),
			"target": target,
			"class":  "ui-print-item",
		},
			core.H("strong", core.Attrs{"class": "ui-print-item-title"}, core.Text(it.Title)),
			core.If(it.Subtitle != "", core.H("span", core.Attrs{"class": "ui-print-item-sub"}, core.Text(it.Subtitle))),
		))
	}

	return core.H("div", core.Attrs{
		"id":                  id,
		"class":               "ui-print-backdrop",
		"data-ui-print-modal": id,
		"role":                "dialog",
		"aria-modal":          "true",
		"aria-label":          title,
	},
		core.H("div", core.Attrs{"class": "ui-print-modal"},
			core.H("div", core.Attrs{"class": "ui-print-head"},
				core.H("span", core.Attrs{"class": "ui-print-head-title"},
					icons.Render(icons.Printer, icons.Options{Size: core.SizeSM}),
					core.Text(title),
				),
				core.H("button", core.Attrs{
					"type":                "button",
					"class":               "ui-btn ui-btn-ghost ui-btn-xs",
					"data-ui-print-close": id,
					"aria-label":          "Close",
				}, core.Text("✕")),
			),
			core.H("div", core.Attrs{"class": "ui-print-body"},
				core.H("button", core.Attrs{
					"type":                  "button",
					"class":                 "ui-btn ui-btn-solid ui-tone-primary ui-btn-sm",
					"data-ui-print-current": id,
				},
					icons.Render(icons.Printer, icons.Options{Size: core.SizeXS}),
					core.Text(currentLbl),
				),
				core.If(len(cards) > 0, core.H("div", core.Attrs{"class": "ui-print-grid"}, cards...)),
			),
		),
	)
}
