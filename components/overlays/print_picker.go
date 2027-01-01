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

// PrintPickerProps configures either a live Print Preview with PDF modal
// (when PreviewURL, PDFURL, TargetSelector, or zero Items are set)
// or a legacy report-link picker (only when Items is non-empty and no preview options are set).
type PrintPickerProps struct {
	ID                string // defaults to "ui-print-modal"
	Title             string // defaults to "Print Preview (PDF)"
	PrintCurrentLabel string // defaults to "Print / Save as PDF"
	DownloadPDFLabel  string // defaults to "Download PDF"
	PreviewURL        string // optional live printable HTML/PDF URL shown in an <iframe> preview
	PDFURL            string // optional direct PDF download URL (e.g. "/print/preview?format=pdf")
	TargetSelector    string // optional CSS selector cloned onto an A4/Letter preview sheet when PreviewURL is empty
	PageSize          string // "A4" (default) or "Letter"
	Orientation       string // "portrait" (default) or "landscape"
	Items             []PrintItem
}

// PrintPickerButton renders a compact icon button that opens the Print Preview modal.
func PrintPickerButton(modalID, tooltip string) core.Node {
	if modalID == "" {
		modalID = "ui-print-modal"
	}
	if tooltip == "" {
		tooltip = "Print Preview / PDF (Alt+P)"
	}
	return core.H("button", core.Attrs{
		"type":               "button",
		"class":              "ui-print-trigger",
		"data-ui-print-open": modalID,
		"title":              tooltip,
		"aria-label":         tooltip,
	},
		icons.Render(icons.Printer, icons.Options{Size: core.SizeSM}),
	)
}

// PrintPickerModal renders a theme-aware Print Preview with PDF modal (showing a live
// A4/Letter paper sheet or embedded PDF/HTML preview iframe, orientation/size toggles,
// Download PDF, and Print / Save as PDF). Automatically wired by gouilib.js.
func PrintPickerModal(props PrintPickerProps) core.Node {
	id := props.ID
	if id == "" {
		id = "ui-print-modal"
	}
	previewMode := props.PreviewURL != "" || props.PDFURL != "" || props.TargetSelector != "" || len(props.Items) == 0
	title := props.Title
	if title == "" {
		if previewMode {
			title = "Print Preview (PDF)"
		} else {
			title = "Print & Reports (Alt+P)"
		}
	}
	currentLbl := props.PrintCurrentLabel
	if currentLbl == "" {
		currentLbl = "Print / Save as PDF"
	}
	dlLbl := props.DownloadPDFLabel
	if dlLbl == "" {
		dlLbl = "Download PDF"
	}
	pageSize := props.PageSize
	if pageSize == "" {
		pageSize = "A4"
	}
	orient := props.Orientation
	if orient == "" {
		orient = "portrait"
	}

	if previewMode {
		var stage core.Node
		if props.PreviewURL != "" {
			stage = core.H("div", core.Attrs{"class": core.Classes("ui-print-paper", "is-"+pageSize, "is-"+orient), "data-print-paper": id},
				core.H("iframe", core.Attrs{
					"class":               "ui-print-iframe",
					"title":               title,
					"data-print-src":      core.SafeURL(props.PreviewURL),
					"data-print-iframe":   id,
				}),
			)
		} else if props.PDFURL != "" {
			stage = core.H("div", core.Attrs{"class": core.Classes("ui-print-paper", "is-"+pageSize, "is-"+orient), "data-print-paper": id},
				core.H("iframe", core.Attrs{
					"class":               "ui-print-iframe",
					"title":               title,
					"data-print-src":      core.SafeURL(props.PDFURL),
					"data-print-iframe":   id,
				}),
			)
		} else {
			stage = core.H("div", core.Attrs{
				"class":                core.Classes("ui-print-paper", "ui-print-clone-sheet", "is-"+pageSize, "is-"+orient),
				"data-print-paper":     id,
				"data-print-selector":  props.TargetSelector,
				"data-print-clone-box": id,
			})
		}

		dlBtn := core.If(props.PDFURL != "", core.H("a", core.Attrs{
			"href":     core.SafeURL(props.PDFURL),
			"target":   "_blank",
			"rel":      "noopener",
			"download": "",
			"class":    "ui-btn ui-btn-outline ui-tone-secondary ui-btn-xs ui-print-dl",
		},
			icons.Render(icons.Download, icons.Options{Size: core.SizeXS}),
			core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(dlLbl)),
		))

		toolbarControls := core.H("div", core.Attrs{"class": "ui-print-controls"},
			core.H("select", core.Attrs{
				"class":               "ui-select ui-dg-pagesize-select ui-print-opt",
				"aria-label":          "Paper size",
				"data-print-size":     id,
			},
				core.H("option", core.MergeAttrs(core.Attrs{"value": "A4"}, boolAttr(pageSize == "A4", "selected")), core.Text("A4")),
				core.H("option", core.MergeAttrs(core.Attrs{"value": "Letter"}, boolAttr(pageSize == "Letter", "selected")), core.Text("Letter")),
			),
			core.H("select", core.Attrs{
				"class":               "ui-select ui-dg-pagesize-select ui-print-opt",
				"aria-label":          "Orientation",
				"data-print-orient":   id,
			},
				core.H("option", core.MergeAttrs(core.Attrs{"value": "portrait"}, boolAttr(orient == "portrait", "selected")), core.Text("Portrait")),
				core.H("option", core.MergeAttrs(core.Attrs{"value": "landscape"}, boolAttr(orient == "landscape", "selected")), core.Text("Landscape")),
			),
			dlBtn,
			core.H("button", core.Attrs{
				"type":                  "button",
				"class":                 "ui-btn ui-btn-solid ui-tone-primary ui-btn-xs",
				"data-ui-print-current": id,
			},
				icons.Render(icons.Printer, icons.Options{Size: core.SizeXS}),
				core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(currentLbl)),
			),
			core.H("button", core.Attrs{
				"type":                "button",
				"class":               "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-xs ui-btn-icon",
				"data-ui-print-close": id,
				"aria-label":          "Close",
			}, icons.Render(icons.X, icons.Options{Size: core.SizeSM})),
		)

		return core.H("div", core.Attrs{
			"id":                  id,
			"class":               "ui-print-backdrop is-preview",
			"data-ui-print-modal": id,
			"role":                "dialog",
			"aria-modal":          "true",
			"aria-label":          title,
		},
			core.H("div", core.Attrs{"class": "ui-print-modal ui-print-preview-modal"},
				core.H("div", core.Attrs{"class": "ui-print-head"},
					core.H("span", core.Attrs{"class": "ui-print-head-title"},
						icons.Render(icons.Printer, icons.Options{Size: core.SizeSM}),
						core.Text(title),
					),
					toolbarControls,
				),
				core.H("div", core.Attrs{"class": "ui-print-stage"}, stage),
			),
		)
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

func boolAttr(on bool, name string) core.Attrs {
	if !on {
		return nil
	}
	return core.Attrs{name: core.BoolAttrValue}
}
