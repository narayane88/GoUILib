package forms

import (
	"fmt"
	"strings"

	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/icons"
)

// ComboboxOption represents a single selectable option in Combobox.
type ComboboxOption struct {
	Value    string
	Label    string
	Selected bool
}

// ComboboxProps configures a searchable single- or multi-select Combobox with removable tag chips.
type ComboboxProps struct {
	ID          string
	Name        string
	Placeholder string
	Options     []ComboboxOption
	Multi       bool
}

// Combobox renders a zero-dependency searchable dropdown with chip tags for selected values.
func Combobox(p ComboboxProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		id := p.ID
		if id == "" {
			id = "ui-combobox"
		}
		name := p.Name
		if name == "" {
			name = id
		}
		ph := p.Placeholder
		if ph == "" {
			ph = ctx.T("form.searchOptions", "Search options...")
		}
		listID := id + "-list"

		var chips []core.Node
		var hiddenVals []core.Node
		opts := make([]core.Node, 0, len(p.Options))
		for _, o := range p.Options {
			if o.Selected {
				chips = append(chips, core.H("span", core.Attrs{"class": "ui-tag-chip", "data-cb-chip": o.Value},
					core.Text(o.Label),
					core.H("button", core.Attrs{
						"type":           "button",
						"class":          "ui-tag-chip-rm",
						"data-cb-remove": o.Value,
						"aria-label":     "Remove " + o.Label,
					}, icons.Render(icons.X, icons.Options{Size: core.SizeXS})),
				))
				hiddenVals = append(hiddenVals, core.H("input", core.Attrs{"type": "hidden", "name": name, "value": o.Value, "data-cb-hidden": o.Value}))
			}
			cls := "ui-cb-option"
			if o.Selected {
				cls = core.Classes(cls, "is-selected")
			}
			opts = append(opts, core.H("button", core.Attrs{
				"type":             "button",
				"class":            cls,
				"role":             "option",
				"aria-selected":    fmt.Sprintf("%v", o.Selected),
				"data-cb-val":      o.Value,
				"data-cb-label":    o.Label,
				"data-cb-search":   strings.ToLower(o.Label + " " + o.Value),
			},
				core.H("span", nil, core.Text(o.Label)),
				core.H("span", core.Attrs{"class": "ui-cb-check", "aria-hidden": "true"}, icons.Render(icons.Check, icons.Options{Size: core.SizeXS})),
			))
		}

		return core.H("div", core.Attrs{
			"id":               id,
			"class":            "ui-combobox",
			"data-ui-combobox": id,
			"data-cb-name":     name,
			"data-cb-multi":    fmt.Sprintf("%v", p.Multi),
		},
			core.H("div", core.Attrs{"class": "ui-cb-control"},
				core.H("div", core.Attrs{"class": "ui-cb-chips", "data-cb-chips": "true"}, chips...),
				core.H("input", core.Attrs{
					"type":               "search",
					"class":              "ui-cb-input",
					"placeholder":        ph,
					"aria-label":         ph,
					"aria-controls":      listID,
					"aria-expanded":      "false",
					"autocomplete":       "off",
					"data-cb-input":      "true",
				}),
				core.H("div", core.Attrs{"data-cb-hiddens": "true"}, hiddenVals...),
			),
			core.H("div", core.Attrs{
				"id":           listID,
				"class":        "ui-cb-dropdown",
				"role":         "listbox",
				"hidden":       core.BoolAttrValue,
				"data-cb-list": "true",
			}, opts...),
		).Render(ctx)
	})
}

// TagInput renders a free-form chip entry input (Enter adds tag, Backspace or × removes).
func TagInput(id, name, placeholder string, initial []string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-tag-input"
		}
		if name == "" {
			name = id
		}
		ph := placeholder
		if ph == "" {
			ph = ctx.T("form.addTag", "Type and press Enter...")
		}
		chips := make([]core.Node, 0, len(initial))
		for _, t := range initial {
			chips = append(chips, core.H("span", core.Attrs{"class": "ui-tag-chip", "data-tag-val": t},
				core.Text(t),
				core.H("button", core.Attrs{
					"type":            "button",
					"class":           "ui-tag-chip-rm",
					"data-tag-remove": "true",
					"aria-label":      "Remove " + t,
				}, icons.Render(icons.X, icons.Options{Size: core.SizeXS})),
			))
		}
		return core.H("div", core.Attrs{
			"id":                id,
			"class":             "ui-tag-input",
			"data-ui-tag-input": id,
			"data-tag-name":     name,
		},
			core.H("div", core.Attrs{"class": "ui-cb-chips", "data-tag-chips": "true"}, chips...),
			core.H("input", core.Attrs{
				"type":             "text",
				"class":            "ui-cb-input",
				"placeholder":      ph,
				"aria-label":       ph,
				"enterkeyhint":     "done",
				"data-tag-entry":   "true",
			}),
			core.H("input", core.Attrs{
				"type":           "hidden",
				"name":           name,
				"value":          strings.Join(initial, ","),
				"data-tag-store": "true",
			}),
		).Render(ctx)
	})
}

// DateRangePicker renders From/To native date inputs with localized quick presets.
func DateRangePicker(id, fromName, toName, fromVal, toVal string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-daterange"
		}
		presets := []struct {
			key  string
			def  string
			days string
		}{
			{"date.today", "Today", "0"},
			{"date.7d", "7d", "7"},
			{"date.30d", "30d", "30"},
			{"date.month", "This Month", "month"},
		}
		presetBtns := make([]core.Node, 0, len(presets))
		for _, pr := range presets {
			presetBtns = append(presetBtns, core.H("button", core.Attrs{
				"type":                 "button",
				"class":                "ui-genre-pill ui-dr-preset",
				"data-ui-dr-preset":    id,
				"data-dr-range":        pr.days,
			}, core.Text(ctx.T(pr.key, pr.def))))
		}
		return core.H("div", core.Attrs{"id": id, "class": "ui-daterange"},
			core.H("div", core.Attrs{"class": "ui-dr-inputs"},
				core.H("div", core.Attrs{"class": "ui-input-wrap ui-input-sm"},
					core.H("input", core.Attrs{"type": "date", "class": "ui-input", "name": fromName, "value": fromVal, "aria-label": ctx.T("date.from", "From date"), "data-dr-from": id}),
				),
				core.H("span", core.Attrs{"class": "ui-dr-sep", "aria-hidden": "true"}, core.Text("→")),
				core.H("div", core.Attrs{"class": "ui-input-wrap ui-input-sm"},
					core.H("input", core.Attrs{"type": "date", "class": "ui-input", "name": toName, "value": toVal, "aria-label": ctx.T("date.to", "To date"), "data-dr-to": id}),
				),
			),
			core.H("div", core.Attrs{"class": "ui-dr-presets"}, presetBtns...),
		).Render(ctx)
	})
}

// PasswordStrengthMeter renders a PasswordInput paired with a live visual strength meter
// and localized EN/HI/MR feedback label.
func PasswordStrengthMeter(p InputProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if p.ID == "" {
			p.ID = "pw-strength"
		}
		p.Attrs = core.MergeAttrs(p.Attrs, core.Attrs{"data-ui-pw-strength": p.ID + "-meter"})
		return core.H("div", core.Attrs{"class": "ui-pw-meter-wrap"},
			PasswordInput(p),
			core.H("div", core.Attrs{
				"id":              p.ID + "-meter",
				"class":           "ui-pw-meter",
				"data-lbl-weak":   ctx.T("pw.weak", "Weak"),
				"data-lbl-fair":   ctx.T("pw.fair", "Fair"),
				"data-lbl-good":   ctx.T("pw.good", "Good"),
				"data-lbl-strong": ctx.T("pw.strong", "Strong"),
				"data-lbl-hint":   ctx.T("pw.hint", "Use 8+ chars, numbers & symbols"),
				"aria-live":       "polite",
			},
				core.H("div", core.Attrs{"class": "ui-pw-bars", "aria-hidden": "true"},
					core.H("span", core.Attrs{"class": "ui-pw-bar"}),
					core.H("span", core.Attrs{"class": "ui-pw-bar"}),
					core.H("span", core.Attrs{"class": "ui-pw-bar"}),
					core.H("span", core.Attrs{"class": "ui-pw-bar"}),
				),
				core.H("span", core.Attrs{"class": "ui-pw-text ui-caption"}, core.Text(ctx.T("pw.hint", "Use 8+ chars, numbers & symbols"))),
			),
		).Render(ctx)
	})
}

// WizardStep defines a single panel inside FormWizard.
type WizardStep struct {
	Title   string
	Content core.Node
}

// FormWizard renders a multi-step guided form flow with progress indicator and Prev/Next/Submit actions.
func FormWizard(id string, steps []WizardStep, submitLabel string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-wizard"
		}
		if len(steps) == 0 {
			return ""
		}
		if submitLabel == "" {
			submitLabel = ctx.T("action.submit", "Submit")
		}
		dots := make([]core.Node, 0, len(steps))
		panels := make([]core.Node, 0, len(steps))
		for i, s := range steps {
			dCls := "ui-wiz-step"
			if i == 0 {
				dCls = core.Classes(dCls, "is-active")
			}
			dots = append(dots, core.H("div", core.Attrs{"class": dCls, "data-wiz-indicator": fmt.Sprintf("%d", i)},
				core.H("span", core.Attrs{"class": "ui-wiz-num"}, core.Text(ctx.Digits(fmt.Sprintf("%d", i+1)))),
				core.H("span", core.Attrs{"class": "ui-wiz-title"}, core.Text(s.Title)),
			))
			pa := core.Attrs{"class": "ui-wiz-panel", "data-wiz-panel": fmt.Sprintf("%d", i)}
			if i > 0 {
				pa["hidden"] = core.BoolAttrValue
			}
			panels = append(panels, core.H("div", pa, s.Content))
		}
		return core.H("div", core.Attrs{
			"id":              id,
			"class":           "ui-wizard",
			"data-ui-wizard":  id,
			"data-wiz-total":  fmt.Sprintf("%d", len(steps)),
			"data-wiz-cur":    "0",
		},
			core.H("div", core.Attrs{"class": "ui-wiz-steps", "role": "list"}, dots...),
			core.H("div", core.Attrs{"class": "ui-wiz-body"}, panels...),
			core.H("div", core.Attrs{"class": "ui-wiz-nav"},
				core.H("button", core.Attrs{"type": "button", "class": "ui-btn ui-btn-outline ui-tone-secondary ui-btn-sm", "data-wiz-prev": id, "disabled": core.BoolAttrValue},
					icons.Render(icons.ChevronLeft, icons.Options{Size: core.SizeXS}),
					core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(ctx.T("wizard.prev", "Back"))),
				),
				core.H("button", core.Attrs{"type": "button", "class": "ui-btn ui-btn-solid ui-tone-primary ui-btn-sm", "data-wiz-next": id},
					core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(ctx.T("wizard.next", "Next Step"))),
					icons.Render(icons.ChevronRight, icons.Options{Size: core.SizeXS}),
				),
				core.H("button", core.Attrs{"type": "submit", "class": "ui-btn ui-btn-solid ui-tone-success ui-btn-sm", "data-wiz-submit": id, "hidden": core.BoolAttrValue},
					icons.Render(icons.Check, icons.Options{Size: core.SizeXS}),
					core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(submitLabel)),
				),
			),
		).Render(ctx)
	})
}

// SignaturePad renders a compact pure-canvas touch/mouse signature box exporting Base64 PNG.
func SignaturePad(id, name string, width, height int) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-sig-pad"
		}
		if name == "" {
			name = id
		}
		if width <= 0 {
			width = 360
		}
		if height <= 0 {
			height = 130
		}
		return core.H("div", core.Attrs{"class": "ui-sig-wrap", "data-ui-sig": id},
			core.H("canvas", core.Attrs{
				"id":          id,
				"class":       "ui-sig-canvas",
				"width":       fmt.Sprintf("%d", width),
				"height":      fmt.Sprintf("%d", height),
				"aria-label":  ctx.T("sig.label", "Signature pad"),
				"data-sig-id": id,
			}),
			core.H("input", core.Attrs{"type": "hidden", "name": name, "id": id + "-data", "data-sig-input": id}),
			core.H("div", core.Attrs{"class": "ui-sig-bar"},
				core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(ctx.T("sig.hint", "Sign above using mouse or touch"))),
				core.H("button", core.Attrs{"type": "button", "class": "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-xs", "data-sig-clear": id},
					icons.Render(icons.Undo, icons.Options{Size: core.SizeXS}),
					core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(ctx.T("sig.clear", "Clear"))),
				),
			),
		).Render(ctx)
	})
}

// DualRangeSlider renders a min–max range selector with live formatted output.
func DualRangeSlider(id, minName, maxName string, min, max, lowVal, highVal int, label string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-dual-range"
		}
		if max <= min {
			max = min + 100
		}
		if lowVal < min {
			lowVal = min
		}
		if highVal > max {
			highVal = max
		}
		if highVal < lowVal {
			highVal = lowVal
		}
		return core.H("div", core.Attrs{"id": id, "class": "ui-dual-range", "data-ui-dual-range": id},
			core.H("div", core.Attrs{"class": "ui-slider-header"},
				core.If(label != "", core.H("span", core.Attrs{"class": "ui-label"}, core.Text(label))),
				core.H("span", core.Attrs{"class": "ui-slider-value", "data-drange-out": id},
					core.Text(ctx.Digits(fmt.Sprintf("%d – %d", lowVal, highVal)))),
			),
			core.H("div", core.Attrs{"class": "ui-drange-track-wrap"},
				core.H("div", core.Attrs{"class": "ui-drange-fill", "data-drange-fill": id}),
				core.H("input", core.Attrs{"type": "range", "class": "ui-drange-input", "name": minName, "min": fmt.Sprintf("%d", min), "max": fmt.Sprintf("%d", max), "value": fmt.Sprintf("%d", lowVal), "aria-label": label + " minimum", "data-drange-low": id}),
				core.H("input", core.Attrs{"type": "range", "class": "ui-drange-input", "name": maxName, "min": fmt.Sprintf("%d", min), "max": fmt.Sprintf("%d", max), "value": fmt.Sprintf("%d", highVal), "aria-label": label + " maximum", "data-drange-high": id}),
			),
		).Render(ctx)
	})
}
