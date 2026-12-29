package overlays

import (
	"fmt"

	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/icons"
)

// Alert renders a contextual banner/callout with semantic icon and optional dismiss button.
func Alert(title, message string, tone core.Tone, dismissible bool) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if tone == "" {
			tone = core.ToneInfo
		}
		ic := iconForTone(tone)
		var body []core.Node
		if title != "" {
			body = append(body, core.H("div", core.Attrs{"class": "ui-alert-title"}, core.Text(title)))
		}
		if message != "" {
			body = append(body, core.H("div", core.Attrs{"class": "ui-alert-msg"}, core.Text(message)))
		}
		kids := []core.Node{
			core.H("span", core.Attrs{"class": "ui-alert-icon"}, icons.Render(ic, icons.Options{Size: core.SizeMD})),
			core.H("div", core.Attrs{"class": "ui-alert-body"}, body...),
		}
		if dismissible {
			kids = append(kids, core.H("button", core.Attrs{
				"type":            "button",
				"class":           "ui-alert-close",
				"data-ui-dismiss": "parent",
				"aria-label":      ctx.T("action.close", "Close"),
			}, icons.Render(icons.X, icons.Options{Size: core.SizeSM})))
		}
		return core.H("div", core.Attrs{
			"class": core.Classes("ui-alert", "ui-tone-"+string(tone)),
			"role":  "alert",
		}, kids...).Render(ctx)
	})
}

func iconForTone(t core.Tone) icons.Name {
	switch t {
	case core.ToneSuccess:
		return icons.CheckCircle
	case core.ToneWarning:
		return icons.AlertTriangle
	case core.ToneDanger:
		return icons.XCircle
	default:
		return icons.Info
	}
}

// ModalProps configures an accessible dialog overlay.
type ModalProps struct {
	ID       string
	Title    string
	Subtitle string
	Size     core.Size // sm, md, lg, xl
	Body     core.Node
	Footer   core.Node
}

// Modal renders a hidden-by-default accessible dialog opened via data-ui-modal-open="<id>".
func Modal(p ModalProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		sz := p.Size
		if sz == "" {
			sz = core.SizeMD
		}
		titleID := p.ID + "-title"
		var hdr []core.Node
		hdr = append(hdr, core.H("div", nil,
			core.H("h3", core.Attrs{"id": titleID, "class": "ui-modal-title"}, core.Text(p.Title)),
			core.If(p.Subtitle != "", core.H("p", core.Attrs{"class": "ui-modal-subtitle"}, core.Text(p.Subtitle))),
		))
		hdr = append(hdr, core.H("button", core.Attrs{
			"type":               "button",
			"class":              "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-sm ui-btn-icon ui-shape-circle",
			"data-ui-modal-close": p.ID,
			"aria-label":         ctx.T("action.close", "Close"),
		}, icons.Render(icons.X, icons.Options{Size: core.SizeSM})))

		dialogKids := []core.Node{
			core.H("div", core.Attrs{"class": "ui-modal-header"}, hdr...),
			core.H("div", core.Attrs{"class": "ui-modal-body"}, p.Body),
		}
		if p.Footer != nil {
			dialogKids = append(dialogKids, core.H("div", core.Attrs{"class": "ui-modal-footer"}, p.Footer))
		}
		return core.H("div", core.Attrs{
			"id":                   p.ID,
			"class":                "ui-modal-backdrop",
			"hidden":               core.BoolAttrValue,
			"data-ui-modal":        "true",
			"data-ui-modal-close":  p.ID,
		},
			core.H("div", core.Attrs{
				"class":           core.Classes("ui-modal", "ui-modal-"+string(sz)),
				"role":            "dialog",
				"aria-modal":      "true",
				"aria-labelledby": titleID,
			}, dialogKids...),
		).Render(ctx)
	})
}

// Drawer renders a slide-over sheet anchored to right or left.
func Drawer(id, title, side string, body, footer core.Node) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if side == "" {
			side = "right"
		}
		titleID := id + "-title"
		kids := []core.Node{
			core.H("div", core.Attrs{"class": "ui-drawer-header"},
				core.H("h3", core.Attrs{"id": titleID, "class": "ui-modal-title"}, core.Text(title)),
				core.H("button", core.Attrs{
					"type":                "button",
					"class":               "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-sm ui-btn-icon ui-shape-circle",
					"data-ui-modal-close": id,
					"aria-label":          ctx.T("action.close", "Close"),
				}, icons.Render(icons.X, icons.Options{Size: core.SizeSM})),
			),
			core.H("div", core.Attrs{"class": "ui-drawer-body"}, body),
		}
		if footer != nil {
			kids = append(kids, core.H("div", core.Attrs{"class": "ui-drawer-footer"}, footer))
		}
		return core.H("div", core.Attrs{
			"id":                  id,
			"class":               core.Classes("ui-drawer-backdrop", "ui-drawer-"+side),
			"hidden":              core.BoolAttrValue,
			"data-ui-modal":       "true",
			"data-ui-modal-close": id,
		},
			core.H("aside", core.Attrs{
				"class":           "ui-drawer",
				"role":            "dialog",
				"aria-modal":      "true",
				"aria-labelledby": titleID,
			}, kids...),
		).Render(ctx)
	})
}

// Tooltip wraps any child node with a pure-CSS accessible hover/focus tooltip.
func Tooltip(text string, position string, child core.Node) core.Node {
	if position == "" {
		position = "top"
	}
	return core.H("span", core.Attrs{
		"class":        core.Classes("ui-tooltip-wrap", "ui-tooltip-"+position),
		"data-tooltip": text,
		"tabindex":     "0",
	}, child)
}

// ToastContainer renders the live region where dynamic toast notifications appear.
func ToastContainer() core.Node {
	return core.H("div", core.Attrs{
		"id":          "ui-toast-region",
		"class":       "ui-toast-region",
		"aria-live":   "polite",
		"aria-atomic": "false",
	})
}

// ToastTrigger renders a button attribute helper (use buttons.Button with Attrs or OnClick).
func ToastTrigger(label, message string, tone core.Tone) core.Node {
	if tone == "" {
		tone = core.ToneSuccess
	}
	return core.H("button", core.Attrs{
		"type":             "button",
		"class":            core.Classes("ui-btn ui-btn-soft", "ui-tone-"+string(tone), "ui-btn-md"),
		"data-ui-toast":    message,
		"data-toast-tone":  string(tone),
	},
		icons.Render(iconForTone(tone), icons.Options{Size: core.SizeSM}),
		core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(label)),
	)
}

// ActionToastTrigger renders a button that triggers a toast notification with an inline action (e.g. Undo).
func ActionToastTrigger(label, message string, tone core.Tone, actionLabel, actionURL string) core.Node {
	if tone == "" {
		tone = core.ToneInfo
	}
	attrs := core.Attrs{
		"type":                    "button",
		"class":                   core.Classes("ui-btn ui-btn-soft", "ui-tone-"+string(tone), "ui-btn-md"),
		"data-ui-toast":           message,
		"data-toast-tone":         string(tone),
		"data-toast-action-label": actionLabel,
		"data-toast-action-url":   core.SafeURL(actionURL),
	}
	return core.H("button", attrs,
		icons.Render(iconForTone(tone), icons.Options{Size: core.SizeSM}),
		core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(label)),
	)
}

// ProgressBar renders a determinate or indeterminate horizontal progress bar.
func ProgressBar(label string, percent int, tone core.Tone, indeterminate, striped bool) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if tone == "" {
			tone = core.TonePrimary
		}
		if percent < 0 {
			percent = 0
		} else if percent > 100 {
			percent = 100
		}
		trackCls := "ui-progress-track"
		fillCls := core.Classes("ui-progress-fill", "ui-tone-"+string(tone))
		if striped {
			fillCls = core.Classes(fillCls, "is-striped")
		}
		if indeterminate {
			fillCls = core.Classes(fillCls, "is-indeterminate")
		}
		fillStyle := core.Style("width", fmt.Sprintf("%d%%", percent))
		if indeterminate {
			fillStyle = ""
		}
		var top []core.Node
		if label != "" {
			top = append(top, core.H("span", core.Attrs{"class": "ui-progress-label"}, core.Text(label)))
		}
		if !indeterminate {
			top = append(top, core.H("span", core.Attrs{"class": "ui-progress-pct"}, core.Text(ctx.Digits(fmt.Sprintf("%d%%", percent)))))
		}
		pbAttrs := core.Attrs{"class": fillCls, "style": fillStyle}
		trackAttrs := core.Attrs{
			"class":         trackCls,
			"role":          "progressbar",
			"aria-valuemin": "0",
			"aria-valuemax": "100",
		}
		if !indeterminate {
			trackAttrs["aria-valuenow"] = fmt.Sprintf("%d", percent)
		}
		return core.H("div", core.Attrs{"class": "ui-progress"},
			core.If(len(top) > 0, core.H("div", core.Attrs{"class": "ui-progress-top"}, top...)),
			core.H("div", trackAttrs, core.H("div", pbAttrs)),
		).Render(ctx)
	})
}

// Spinner renders an animated circular loading indicator.
func Spinner(sz core.Size, tone core.Tone, label string) core.Node {
	if sz == "" {
		sz = core.SizeMD
	}
	if tone == "" {
		tone = core.TonePrimary
	}
	return core.H("span", core.Attrs{"class": core.Classes("ui-spinner-wrap", "ui-tone-"+string(tone)), "role": "status"},
		icons.Render(icons.Loader, icons.Options{Size: sz, Spin: true}),
		core.If(label != "", core.H("span", core.Attrs{"class": "ui-spinner-label"}, core.Text(label))),
	)
}

// Skeleton renders a shimmer loading placeholder block.
func Skeleton(width, height, radius string) core.Node {
	if width == "" {
		width = "100%"
	}
	if height == "" {
		height = "1rem"
	}
	return core.H("div", core.Attrs{
		"class":       "ui-skeleton",
		"aria-hidden": "true",
		"style":       core.Style("width", width, "height", height, "border-radius", radius),
	})
}
