package forms

import (
	"fmt"
	"strings"

	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/icons"
)

// FieldProps wraps any input control with label, hint, error, and ARIA metadata.
type FieldProps struct {
	ID       string
	Label    string
	Hint     string
	Error    string
	Required bool
	Class    string
}

// FormField renders label + control + hint/error message.
func FormField(p FieldProps, control core.Node) core.Node {
	cls := core.Classes("ui-field", p.Class)
	if p.Error != "" {
		cls = core.Classes(cls, "has-error")
	}
	var kids []core.Node
	if p.Label != "" {
		lk := []core.Node{core.Text(p.Label)}
		if p.Required {
			lk = append(lk, core.H("span", core.Attrs{"class": "ui-required", "aria-hidden": "true"}, core.Text(" *")))
		}
		kids = append(kids, core.H("label", core.Attrs{"for": p.ID, "class": "ui-label"}, lk...))
	}
	kids = append(kids, control)
	if p.Error != "" {
		kids = append(kids, core.H("p", core.Attrs{"class": "ui-field-error", "role": "alert", "id": p.ID + "-err"},
			icons.Render(icons.AlertCircle, icons.Options{Size: core.SizeXS}),
			core.Text(p.Error),
		))
	} else if p.Hint != "" {
		kids = append(kids, core.H("p", core.Attrs{"class": "ui-field-hint", "id": p.ID + "-hint"}, core.Text(p.Hint)))
	}
	return core.H("div", core.Attrs{"class": cls}, kids...)
}

// InputProps configures text, email, password, number, search, date, and time inputs.
type InputProps struct {
	ID          string
	Name        string
	Type        string
	Value       string
	Placeholder string
	IconLeft    icons.Name
	IconRight   icons.Name
	Prefix      string // text addon e.g. "₹", "https://"
	Suffix      string // text addon e.g. "INR", ".com"
	Min         string
	Max         string
	Step        string
	Disabled    bool
	ReadOnly    bool
	Required    bool
	Invalid     bool
	Clearable   bool
	Shortcut    string // e.g. "/" or "Ctrl+K"
	Size           core.Size
	InputMode      string // e.g. "text", "email", "tel", "numeric", "decimal", "search", "url"
	EnterKeyHint   string // e.g. "enter", "done", "go", "next", "previous", "search", "send"
	AutoCapitalize string // e.g. "none", "sentences", "words", "characters"
	AutoComplete   string // e.g. "off", "name", "email", "current-password", "new-password"
	Class          string
	Attrs          core.Attrs
}

func applyTouchKeyboardDefaults(attrs core.Attrs, typ string, p InputProps) {
	im, ek, ac := p.InputMode, p.EnterKeyHint, p.AutoCapitalize
	switch typ {
	case "email":
		if im == "" {
			im = "email"
		}
		if ac == "" {
			ac = "none"
		}
	case "tel":
		if im == "" {
			im = "tel"
		}
	case "number":
		if im == "" {
			im = "decimal"
		}
	case "url":
		if im == "" {
			im = "url"
		}
		if ac == "" {
			ac = "none"
		}
	case "search":
		if im == "" {
			im = "search"
		}
		if ek == "" {
			ek = "search"
		}
	case "password":
		if ac == "" {
			ac = "none"
		}
	}
	if im != "" && attrs["inputmode"] == "" {
		attrs["inputmode"] = im
	}
	if ek != "" && attrs["enterkeyhint"] == "" {
		attrs["enterkeyhint"] = ek
	}
	if ac != "" && attrs["autocapitalize"] == "" {
		attrs["autocapitalize"] = ac
	}
	if p.AutoComplete != "" && attrs["autocomplete"] == "" {
		attrs["autocomplete"] = p.AutoComplete
	}
}

// TextInput renders a styled single-line input with optional icons/addons.
func TextInput(p InputProps) core.Node {
	typ := p.Type
	if typ == "" {
		typ = "text"
	}
	sz := p.Size
	if sz == "" {
		sz = core.SizeMD
	}
	inpAttrs := core.MergeAttrs(core.Attrs{
		"id":          p.ID,
		"name":        p.Name,
		"type":        typ,
		"value":       p.Value,
		"placeholder": p.Placeholder,
		"min":         p.Min,
		"max":         p.Max,
		"step":        p.Step,
		"class":       "ui-input",
	}, p.Attrs)
	inpAttrs.SetBool("disabled", p.Disabled)
	inpAttrs.SetBool("readonly", p.ReadOnly)
	inpAttrs.SetBool("required", p.Required)
	if p.Invalid {
		inpAttrs["aria-invalid"] = "true"
	}
	applyTouchKeyboardDefaults(inpAttrs, typ, p)
	wrapCls := core.Classes("ui-input-wrap", "ui-input-"+string(sz), p.Class)
	if p.Invalid {
		wrapCls = core.Classes(wrapCls, "is-invalid")
	}
	if p.Disabled {
		wrapCls = core.Classes(wrapCls, "is-disabled")
	}
	var kids []core.Node
	if p.Prefix != "" {
		kids = append(kids, core.H("span", core.Attrs{"class": "ui-input-addon"}, core.Text(p.Prefix)))
	}
	if p.IconLeft != "" {
		kids = append(kids, core.H("span", core.Attrs{"class": "ui-input-icon-left"}, icons.Render(p.IconLeft, icons.Options{Size: core.SizeSM})))
	}
	kids = append(kids, core.H("input", inpAttrs))
	if p.Shortcut != "" {
		kids = append(kids, core.H("kbd", core.Attrs{"class": "ui-kbd ui-input-kbd"}, core.Text(p.Shortcut)))
	}
	if p.Clearable {
		kids = append(kids, core.H("button", core.Attrs{
			"type":          "button",
			"class":         "ui-input-action",
			"data-ui-clear": p.ID,
			"aria-label":    "Clear",
		}, icons.Render(icons.X, icons.Options{Size: core.SizeXS})))
	}
	if p.IconRight != "" {
		kids = append(kids, core.H("span", core.Attrs{"class": "ui-input-icon-right"}, icons.Render(p.IconRight, icons.Options{Size: core.SizeSM})))
	}
	if p.Suffix != "" {
		kids = append(kids, core.H("span", core.Attrs{"class": "ui-input-addon"}, core.Text(p.Suffix)))
	}
	return core.H("div", core.Attrs{"class": wrapCls}, kids...)
}

// PasswordInput renders a password field with an interactive show/hide toggle button.
func PasswordInput(p InputProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if p.ID == "" {
			p.ID = "password-input"
		}
		sz := p.Size
		if sz == "" {
			sz = core.SizeMD
		}
		showLabel := ctx.T("form.showPassword", "Show password")
		inpAttrs := core.MergeAttrs(core.Attrs{
			"id":          p.ID,
			"name":        p.Name,
			"type":        "password",
			"value":       p.Value,
			"placeholder": p.Placeholder,
			"class":       "ui-input",
		}, p.Attrs)
		inpAttrs.SetBool("disabled", p.Disabled)
		inpAttrs.SetBool("readonly", p.ReadOnly)
		inpAttrs.SetBool("required", p.Required)
		if p.Invalid {
			inpAttrs["aria-invalid"] = "true"
		}
		applyTouchKeyboardDefaults(inpAttrs, "password", p)
		wrapCls := core.Classes("ui-input-wrap", "ui-input-"+string(sz), p.Class)
		if p.Invalid {
			wrapCls = core.Classes(wrapCls, "is-invalid")
		}
		if p.Disabled {
			wrapCls = core.Classes(wrapCls, "is-disabled")
		}
		return core.H("div", core.Attrs{"class": wrapCls},
			core.H("span", core.Attrs{"class": "ui-input-icon-left", "aria-hidden": "true"}, icons.Render(icons.Lock, icons.Options{Size: core.SizeSM})),
			core.H("input", inpAttrs),
			core.H("button", core.Attrs{
				"type":              "button",
				"class":             "ui-input-action",
				"data-ui-toggle-pw": p.ID,
				"data-label-show":   showLabel,
				"data-label-hide":   ctx.T("form.hidePassword", "Hide password"),
				"aria-label":        showLabel,
				"aria-pressed":      "false",
			},
				core.H("span", core.Attrs{"class": "pw-show"}, icons.Render(icons.Eye, icons.Options{Size: core.SizeSM})),
				core.H("span", core.Attrs{"class": "pw-hide", "hidden": core.BoolAttrValue}, icons.Render(icons.EyeOff, icons.Options{Size: core.SizeSM})),
			),
		).Render(ctx)
	})
}

// SearchInput renders a search input with magnifying icon, clear button, and shortcut badge.
func SearchInput(id, name, placeholder, value string, extraAttrs ...core.Attrs) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		ph := placeholder
		if ph == "" {
			ph = ctx.T("form.searchHint", "Search...")
		}
		var merged core.Attrs
		for _, a := range extraAttrs {
			merged = core.MergeAttrs(merged, a)
		}
		return TextInput(InputProps{
			ID:          id,
			Name:        name,
			Type:        "search",
			Value:       value,
			Placeholder: ph,
			IconLeft:    icons.SearchIcon,
			Clearable:   true,
			Attrs:       merged,
		}).Render(ctx)
	})
}

// NumberInput renders a numeric stepper with - / + buttons.
func NumberInput(id, name, value, min, max, step string) core.Node {
	if step == "" {
		step = "1"
	}
	return core.H("div", core.Attrs{"class": "ui-number-input", "data-ui-stepper": id},
		core.H("button", core.Attrs{"type": "button", "class": "ui-stepper-btn", "data-step": "-1", "aria-label": "Decrease"},
			icons.Render(icons.Minus, icons.Options{Size: core.SizeXS}),
		),
		core.H("input", core.Attrs{
			"id": id, "name": name, "type": "number", "value": value,
			"min": min, "max": max, "step": step, "class": "ui-stepper-field",
		}),
		core.H("button", core.Attrs{"type": "button", "class": "ui-stepper-btn", "data-step": "1", "aria-label": "Increase"},
			icons.Render(icons.Plus, icons.Options{Size: core.SizeXS}),
		),
	)
}

// Textarea renders a styled multi-line textarea.
func Textarea(id, name, placeholder, value string, rows int, required, disabled bool) core.Node {
	if rows <= 0 {
		rows = 4
	}
	attrs := core.Attrs{
		"id":          id,
		"name":        name,
		"rows":        fmt.Sprintf("%d", rows),
		"placeholder": placeholder,
		"class":       "ui-textarea",
	}
	attrs.SetBool("required", required)
	attrs.SetBool("disabled", disabled)
	return core.H("textarea", attrs, core.Text(value))
}

// SelectOption represents one option inside a Select dropdown.
type SelectOption struct {
	Value    string
	Label    string
	Selected bool
	Disabled bool
}

// Select renders an accessible themed native select box with chevron indicator.
func Select(id, name string, options []SelectOption, placeholder string, extraAttrs ...core.Attrs) core.Node {
	selAttrs := core.Attrs{"id": id, "name": name, "class": "ui-select"}
	for _, a := range extraAttrs {
		selAttrs = core.MergeAttrs(selAttrs, a)
	}
	var kids []core.Node
	if placeholder != "" {
		kids = append(kids, core.H("option", core.Attrs{"value": "", "disabled": core.BoolAttrValue}, core.Text(placeholder)))
	}
	for _, o := range options {
		oa := core.Attrs{"value": o.Value}
		oa.SetBool("selected", o.Selected)
		oa.SetBool("disabled", o.Disabled)
		kids = append(kids, core.H("option", oa, core.Text(o.Label)))
	}
	return core.H("div", core.Attrs{"class": "ui-select-wrap"},
		core.H("select", selAttrs, kids...),
		core.H("span", core.Attrs{"class": "ui-select-chevron", "aria-hidden": "true"}, icons.Render(icons.ChevronDown, icons.Options{Size: core.SizeSM})),
	)
}

// Checkbox renders a styled checkbox with label and optional description.
func Checkbox(id, name, value, label, description string, checked, disabled bool) core.Node {
	inp := core.Attrs{
		"type":  "checkbox",
		"id":    id,
		"name":  name,
		"value": value,
		"class": "ui-check-input",
	}
	inp.SetBool("checked", checked)
	inp.SetBool("disabled", disabled)
	var textKids []core.Node
	textKids = append(textKids, core.H("span", core.Attrs{"class": "ui-check-label"}, core.Text(label)))
	if description != "" {
		textKids = append(textKids, core.H("span", core.Attrs{"class": "ui-check-desc"}, core.Text(description)))
	}
	return core.H("label", core.Attrs{"class": "ui-check", "for": id},
		core.H("input", inp),
		core.H("span", core.Attrs{"class": "ui-check-box", "aria-hidden": "true"}, icons.Render(icons.Check, icons.Options{Size: core.SizeXS})),
		core.H("span", core.Attrs{"class": "ui-check-text"}, textKids...),
	)
}

// RadioOption defines a single option inside RadioGroup.
type RadioOption struct {
	Value       string
	Label       string
	Description string
	Checked     bool
	Disabled    bool
}

// RadioGroup renders a group of themed radio buttons (inline or stacked).
func RadioGroup(name string, options []RadioOption, inline bool) core.Node {
	cls := "ui-radio-group"
	if inline {
		cls = core.Classes(cls, "is-inline")
	}
	items := make([]core.Node, 0, len(options))
	for i, opt := range options {
		id := fmt.Sprintf("%s-%d", name, i)
		inp := core.Attrs{
			"type":  "radio",
			"id":    id,
			"name":  name,
			"value": opt.Value,
			"class": "ui-radio-input",
		}
		inp.SetBool("checked", opt.Checked)
		inp.SetBool("disabled", opt.Disabled)
		var textKids []core.Node
		textKids = append(textKids, core.H("span", core.Attrs{"class": "ui-check-label"}, core.Text(opt.Label)))
		if opt.Description != "" {
			textKids = append(textKids, core.H("span", core.Attrs{"class": "ui-check-desc"}, core.Text(opt.Description)))
		}
		items = append(items, core.H("label", core.Attrs{"class": "ui-radio", "for": id},
			core.H("input", inp),
			core.H("span", core.Attrs{"class": "ui-radio-circle", "aria-hidden": "true"}),
			core.H("span", core.Attrs{"class": "ui-check-text"}, textKids...),
		))
	}
	return core.H("div", core.Attrs{"class": cls, "role": "radiogroup"}, items...)
}

// Switch renders an accessible toggle switch.
func Switch(id, name, label string, checked, disabled bool, extraAttrs ...core.Attrs) core.Node {
	inp := core.Attrs{
		"type":  "checkbox",
		"role":  "switch",
		"id":    id,
		"name":  name,
		"class": "ui-switch-input",
	}
	inp.SetBool("checked", checked)
	inp.SetBool("disabled", disabled)
	for _, a := range extraAttrs {
		inp = core.MergeAttrs(inp, a)
	}
	return core.H("label", core.Attrs{"class": "ui-switch", "for": id},
		core.H("input", inp),
		core.H("span", core.Attrs{"class": "ui-switch-track", "aria-hidden": "true"},
			core.H("span", core.Attrs{"class": "ui-switch-thumb"}),
		),
		core.If(label != "", core.H("span", core.Attrs{"class": "ui-switch-label"}, core.Text(label))),
	)
}

// Slider renders a themed range slider with live value badge.
func Slider(id, name string, min, max, value, step int, label string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if step <= 0 {
			step = 1
		}
		outID := id + "-val"
		return core.H("div", core.Attrs{"class": "ui-slider-wrap"},
			core.H("div", core.Attrs{"class": "ui-slider-header"},
				core.If(label != "", core.H("label", core.Attrs{"for": id, "class": "ui-label"}, core.Text(label))),
				core.H("output", core.Attrs{"id": outID, "for": id, "class": "ui-slider-value"}, core.Text(ctx.Digits(fmt.Sprintf("%d", value)))),
			),
			core.H("input", core.Attrs{
				"type":           "range",
				"id":             id,
				"name":           name,
				"min":            fmt.Sprintf("%d", min),
				"max":            fmt.Sprintf("%d", max),
				"value":          fmt.Sprintf("%d", value),
				"step":           fmt.Sprintf("%d", step),
				"class":          "ui-slider",
				"data-ui-output": outID,
			}),
		).Render(ctx)
	})
}

// ColorPicker renders a styled color swatch input with hex readout.
func ColorPicker(id, name, value, label string) core.Node {
	if value == "" {
		value = "#2563eb"
	}
	return core.H("label", core.Attrs{"class": "ui-color-picker", "for": id},
		core.H("input", core.Attrs{"type": "color", "id": id, "name": name, "value": value, "class": "ui-color-native"}),
		core.H("span", core.Attrs{"class": "ui-color-label"}, core.Text(strings.TrimSpace(label))),
		core.H("code", core.Attrs{"class": "ui-code ui-color-hex"}, core.Text(value)),
	)
}

// FileDropzone renders a drag-and-drop file upload zone.
func FileDropzone(id, name, accept string, multiple bool) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		inp := core.Attrs{"type": "file", "id": id, "name": name, "accept": accept, "class": "ui-sr-only"}
		inp.SetBool("multiple", multiple)
		return core.H("label", core.Attrs{"class": "ui-dropzone", "for": id},
			icons.Render(icons.CloudUpload, icons.Options{Size: core.SizeXL, Class: "ui-dropzone-icon"}),
			core.H("p", core.Attrs{"class": "ui-dropzone-title"}, core.Text(ctx.T("form.dropFile", "Drop files here or click to browse"))),
			core.H("span", core.Attrs{"class": "ui-btn ui-btn-outline ui-tone-primary ui-btn-sm"}, core.Text(ctx.T("form.chooseFile", "Choose File"))),
			core.H("input", inp),
		).Render(ctx)
	})
}

// OTPInput renders a multi-box verification PIN/OTP entry group.
func OTPInput(id, name string, length int) core.Node {
	if length <= 0 {
		length = 6
	}
	boxes := make([]core.Node, 0, length)
	for i := 0; i < length; i++ {
		boxes = append(boxes, core.H("input", core.Attrs{
			"type":         "text",
			"inputmode":    "numeric",
			"enterkeyhint": "next",
			"maxlength":    "1",
			"class":        "ui-otp-box",
			"data-ui-otp":  id,
			"name":         fmt.Sprintf("%s_%d", name, i),
			"aria-label":   fmt.Sprintf("Digit %d", i+1),
			"autocomplete": "one-time-code",
		}))
	}
	return core.H("div", core.Attrs{"class": "ui-otp-group", "id": id}, boxes...)
}

// Rating renders a 5-star interactive rating control.
func Rating(name string, current, max int) core.Node {
	if max <= 0 {
		max = 5
	}
	stars := make([]core.Node, 0, max)
	for i := 1; i <= max; i++ {
		cls := "ui-rating-star"
		if i <= current {
			cls = core.Classes(cls, "is-filled")
		}
		stars = append(stars, core.H("button", core.Attrs{
			"type":          "button",
			"class":         cls,
			"data-ui-rate":  name,
			"data-value":    fmt.Sprintf("%d", i),
			"aria-label":    fmt.Sprintf("%d of %d stars", i, max),
			"aria-pressed":  fmt.Sprintf("%v", i <= current),
		}, icons.Render(icons.Star, icons.Options{Size: core.SizeMD})))
	}
	return core.H("div", core.Attrs{"class": "ui-rating", "role": "group", "data-rating-group": name}, stars...)
}

// Fieldset groups related form controls with a legend.
func Fieldset(legend string, children ...core.Node) core.Node {
	kids := []core.Node{core.H("legend", core.Attrs{"class": "ui-legend"}, core.Text(legend))}
	kids = append(kids, children...)
	return core.H("fieldset", core.Attrs{"class": "ui-fieldset"}, kids...)
}
