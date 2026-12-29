package buttons

import (
	"fmt"
	"strings"

	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/icons"
)

// Variant defines the visual style treatment of a button.
type Variant string

const (
	VariantSolid    Variant = "solid"
	VariantSoft     Variant = "soft"
	VariantOutline  Variant = "outline"
	VariantGhost    Variant = "ghost"
	VariantLink     Variant = "link"
	VariantGradient Variant = "gradient"
)

// Shape controls button border radius geometry.
type Shape string

const (
	ShapeRounded Shape = "rounded"
	ShapeSquare  Shape = "square"
	ShapePill    Shape = "pill"
	ShapeCircle  Shape = "circle"
)

// Props configures every standard, semantic, icon, loading, or toggle button.
type Props struct {
	ID            string
	Label         string
	LabelKey      string // optional i18n key overriding Label when translated
	Variant       Variant
	Tone          core.Tone
	Size          core.Size
	Shape         Shape
	IconLeft      icons.Name
	IconRight     icons.Name
	IconOnly      bool
	Block         bool
	Loading       bool
	LoadingLabel  string
	Disabled      bool
	Active        bool   // for toggle/stateful buttons
	Toggle        bool   // enables aria-pressed JS toggling
	Type          string // button (default), submit, reset
	Href          string // if set, renders <a> styled as button
	Target        string
	Title         string
	AriaLabel     string
	Name          string
	Value         string
	Form          string
	Badge         string // optional tiny count/dot badge inside button
	Class         string
	Attrs         core.Attrs
	Events        []core.EventBinding
	CopyText      string // turns button into copy-to-clipboard action
	OnClick       string // convenience shorthand for data-ui-on-click
}

// Button renders a flexible, accessible button matching GoUILib's active theme.
func Button(p Props) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		variant := p.Variant
		if variant == "" {
			variant = VariantSolid
		}
		tone := p.Tone
		if tone == "" {
			tone = core.TonePrimary
		}
		size := p.Size
		if size == "" {
			size = core.SizeMD
		}
		shape := p.Shape
		if shape == "" {
			shape = ShapeRounded
		}
		label := p.Label
		if p.LabelKey != "" {
			label = ctx.T(p.LabelKey, p.Label)
		}
		cls := core.Classes(
			"ui-btn",
			"ui-btn-"+string(variant),
			"ui-tone-"+string(tone),
			"ui-btn-"+string(size),
			"ui-shape-"+string(shape),
			p.Class,
		)
		if p.IconOnly {
			cls = core.Classes(cls, "ui-btn-icon")
		}
		if p.Block {
			cls = core.Classes(cls, "ui-btn-block")
		}
		if p.Loading {
			cls = core.Classes(cls, "ui-btn-loading")
		}
		if p.Active {
			cls = core.Classes(cls, "is-active")
		}
		attrs := core.MergeAttrs(core.Attrs{
			"id":    p.ID,
			"class": cls,
			"title": p.Title,
			"name":  p.Name,
			"value": p.Value,
			"form":  p.Form,
		}, p.Attrs)
		if p.AriaLabel != "" {
			attrs["aria-label"] = p.AriaLabel
		} else if p.IconOnly && label != "" {
			attrs["aria-label"] = label
		}
		if p.Toggle {
			attrs["data-ui-toggle"] = "true"
			if p.Active {
				attrs["aria-pressed"] = "true"
			} else {
				attrs["aria-pressed"] = "false"
			}
		}
		if p.Loading {
			attrs["aria-busy"] = "true"
		}
		if p.CopyText != "" {
			attrs["data-ui-copy"] = p.CopyText
			attrs["data-ui-copied-label"] = ctx.T("action.copied", "Copied!")
		}
		if p.OnClick != "" {
			attrs["data-ui-on-click"] = p.OnClick
		}
		for _, eb := range p.Events {
			eb.Apply(attrs)
		}

		iconSize := iconSizeForButton(size)
		var children []core.Node
		if p.Loading {
			children = append(children, icons.Render(icons.Loader, icons.Options{Size: iconSize, Spin: true, Class: "ui-btn-spinner"}))
		} else if p.IconLeft != "" {
			children = append(children, icons.Render(p.IconLeft, icons.Options{Size: iconSize}))
		}
		if !p.IconOnly {
			txt := label
			if p.Loading && p.LoadingLabel != "" {
				txt = p.LoadingLabel
			} else if p.Loading && txt == "" {
				txt = ctx.T("action.loading", "Loading...")
			}
			if txt != "" {
				children = append(children, core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(txt)))
			}
		}
		if p.Badge != "" && !p.IconOnly {
			children = append(children, core.H("span", core.Attrs{"class": "ui-btn-badge"}, core.Text(ctx.Digits(p.Badge))))
		}
		if !p.Loading && p.IconRight != "" && !p.IconOnly {
			children = append(children, icons.Render(p.IconRight, icons.Options{Size: iconSize}))
		}

		if p.Href != "" {
			attrs["href"] = core.SafeURL(p.Href)
			attrs["role"] = "button"
			if p.Target != "" {
				attrs["target"] = p.Target
				if p.Target == "_blank" {
					attrs["rel"] = "noopener noreferrer"
				}
			}
			if p.Disabled || p.Loading {
				attrs["aria-disabled"] = "true"
				attrs["tabindex"] = "-1"
			}
			return core.H("a", attrs, children...).Render(ctx)
		}

		btnType := p.Type
		if btnType == "" {
			btnType = "button"
		}
		attrs["type"] = btnType
		attrs.SetBool("disabled", p.Disabled || p.Loading)
		return core.H("button", attrs, children...).Render(ctx)
	})
}

func iconSizeForButton(sz core.Size) core.Size {
	switch sz {
	case core.SizeXS:
		return core.SizeXS
	case core.SizeSM:
		return core.SizeSM
	case core.SizeLG, core.SizeXL:
		return core.SizeLG
	default:
		return core.SizeSM
	}
}

// Primary creates a solid primary action button.
func Primary(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantSolid, core.TonePrimary, opts...)
}

// Secondary creates a soft secondary button.
func Secondary(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantSoft, core.ToneSecondary, opts...)
}

// Outline creates an outlined button.
func Outline(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantOutline, core.TonePrimary, opts...)
}

// Ghost creates a transparent ghost button.
func Ghost(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantGhost, core.ToneSecondary, opts...)
}

// LinkButton creates a text-link style button.
func LinkButton(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantLink, core.TonePrimary, opts...)
}

// Danger creates a destructive danger button.
func Danger(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantSolid, core.ToneDanger, opts...)
}

// Success creates a positive success button.
func Success(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantSolid, core.ToneSuccess, opts...)
}

// Warning creates a caution warning button.
func Warning(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantSolid, core.ToneWarning, opts...)
}

// Info creates an informational button.
func Info(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantSolid, core.ToneInfo, opts...)
}

// Gradient creates an accent gradient hero button.
func Gradient(label string, opts ...func(*Props)) core.Node {
	return buildPreset(label, VariantGradient, core.TonePrimary, opts...)
}

// Icon creates an accessible icon-only button.
func Icon(icon icons.Name, ariaLabel string, opts ...func(*Props)) core.Node {
	p := Props{
		IconLeft:  icon,
		IconOnly:  true,
		AriaLabel: ariaLabel,
		Title:     ariaLabel,
		Variant:   VariantGhost,
		Tone:      core.ToneSecondary,
		Shape:     ShapeRounded,
	}
	for _, fn := range opts {
		if fn != nil {
			fn(&p)
		}
	}
	return Button(p)
}

// Copy creates a copy-to-clipboard button that swaps to a localized "Copied!" state.
func Copy(label, copyText string, opts ...func(*Props)) core.Node {
	p := Props{
		Label:    label,
		LabelKey: "",
		IconLeft: icons.Copy,
		Variant:  VariantOutline,
		Tone:     core.ToneSecondary,
		CopyText: copyText,
	}
	if label == "" {
		p.LabelKey = "action.copy"
		p.Label = "Copy"
	}
	for _, fn := range opts {
		if fn != nil {
			fn(&p)
		}
	}
	return Button(p)
}

// ToggleButton creates a stateful toggle button with aria-pressed.
func ToggleButton(label string, icon icons.Name, active bool, opts ...func(*Props)) core.Node {
	p := Props{
		Label:    label,
		IconLeft: icon,
		Toggle:   true,
		Active:   active,
		Variant:  VariantOutline,
		Tone:     core.TonePrimary,
	}
	for _, fn := range opts {
		if fn != nil {
			fn(&p)
		}
	}
	return Button(p)
}

// UploadButton renders a styled file upload trigger wrapping a hidden <input type="file">.
func UploadButton(id, name, label, accept string, multiple bool) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		txt := label
		if txt == "" {
			txt = ctx.T("action.upload", "Upload")
		}
		inpAttrs := core.Attrs{
			"type":   "file",
			"id":     id,
			"name":   name,
			"accept": accept,
			"class":  "ui-sr-only",
		}
		inpAttrs.SetBool("multiple", multiple)
		return core.H("label", core.Attrs{
			"class": "ui-btn ui-btn-outline ui-tone-primary ui-btn-md ui-shape-rounded",
			"for":   id,
		},
			icons.Render(icons.Upload, icons.Options{Size: core.SizeSM}),
			core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(txt)),
			core.H("input", inpAttrs),
		).Render(ctx)
	})
}

// ThemeToggleButton creates a quick light/dark icon toggle button.
func ThemeToggleButton(size core.Size) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if size == "" {
			size = core.SizeMD
		}
		label := ctx.T("theme.toggle", "Toggle Light / Dark")
		return core.H("button", core.Attrs{
			"type":                "button",
			"class":               core.Classes("ui-btn ui-btn-ghost ui-tone-secondary ui-btn-icon ui-shape-circle", "ui-btn-"+string(size)),
			"data-ui-theme-toggle": "true",
			"aria-label":          label,
			"title":               label,
		},
			core.H("span", core.Attrs{"class": "ui-theme-icon-light"}, icons.Render(icons.Moon, icons.Options{Size: core.SizeSM})),
			core.H("span", core.Attrs{"class": "ui-theme-icon-dark"}, icons.Render(icons.Sun, icons.Options{Size: core.SizeSM})),
		).Render(ctx)
	})
}

// CloseButton creates a standardized dismiss/close icon button.
func CloseButton(extraAttrs ...core.Attrs) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		label := ctx.T("action.close", "Close")
		attrs := core.Attrs{
			"type":       "button",
			"class":      "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-sm ui-btn-icon ui-shape-circle",
			"aria-label": label,
			"title":      label,
		}
		for _, a := range extraAttrs {
			attrs = core.MergeAttrs(attrs, a)
		}
		return core.H("button", attrs, icons.Render(icons.X, icons.Options{Size: core.SizeSM})).Render(ctx)
	})
}

// FABProps configures a Floating Action Button (circular or extended).
type FABProps struct {
	ID       string
	Icon     icons.Name
	Label    string // when non-empty, renders Extended FAB
	Tone     core.Tone
	Position string // bottom-right (default), bottom-left, inline
	OnClick  string
	Class    string
	Attrs    core.Attrs
}

// FAB renders a Floating Action Button or Extended FAB.
func FAB(p FABProps) core.Node {
	tone := p.Tone
	if tone == "" {
		tone = core.TonePrimary
	}
	pos := p.Position
	if pos == "" {
		pos = "bottom-right"
	}
	ic := p.Icon
	if ic == "" {
		ic = icons.Plus
	}
	cls := core.Classes("ui-fab", "ui-tone-"+string(tone), "ui-fab-"+pos, p.Class)
	if p.Label != "" {
		cls = core.Classes(cls, "ui-fab-extended")
	}
	attrs := core.MergeAttrs(core.Attrs{
		"id":               p.ID,
		"type":             "button",
		"class":            cls,
		"aria-label":       p.Label,
		"title":            p.Label,
		"data-ui-on-click": p.OnClick,
	}, p.Attrs)
	if p.Label == "" {
		attrs["aria-label"] = "Action"
	}
	children := []core.Node{icons.Render(ic, icons.Options{Size: core.SizeMD})}
	if p.Label != "" {
		children = append(children, core.H("span", core.Attrs{"class": "ui-fab-label"}, core.Text(p.Label)))
	}
	return core.H("button", attrs, children...)
}

// Group joins buttons seamlessly into a horizontal or vertical bar.
func Group(vertical bool, items ...core.Node) core.Node {
	cls := "ui-btn-group"
	if vertical {
		cls = "ui-btn-group ui-btn-group-vertical"
	}
	return core.H("div", core.Attrs{"class": cls, "role": "group"}, items...)
}

// SplitItem describes an item inside a SplitButton dropdown menu.
type SplitItem struct {
	Label   string
	Icon    icons.Name
	Href    string
	Danger  bool
	OnClick string
	Divider bool
}

// SplitButton renders a primary action button joined with a dropdown menu trigger.
func SplitButton(id, label string, tone core.Tone, variant Variant, icon icons.Name, items []SplitItem) core.Node {
	if tone == "" {
		tone = core.TonePrimary
	}
	if variant == "" {
		variant = VariantSolid
	}
	menuID := id + "-menu"
	mainBtn := Button(Props{
		Label:    label,
		Variant:  variant,
		Tone:     tone,
		IconLeft: icon,
	})
	toggleBtn := core.H("button", core.Attrs{
		"type":                 "button",
		"class":                core.Classes("ui-btn", "ui-btn-"+string(variant), "ui-tone-"+string(tone), "ui-btn-md ui-btn-icon ui-split-toggle"),
		"aria-haspopup":        "menu",
		"aria-expanded":        "false",
		"aria-controls":        menuID,
		"data-ui-dropdown-btn": menuID,
		"aria-label":           label + " menu",
	}, icons.Render(icons.ChevronDown, icons.Options{Size: core.SizeSM}))

	menuChildren := make([]core.Node, 0, len(items))
	for _, it := range items {
		if it.Divider {
			menuChildren = append(menuChildren, core.H("div", core.Attrs{"class": "ui-menu-divider", "role": "separator"}))
			continue
		}
		itemCls := "ui-menu-item"
		if it.Danger {
			itemCls = core.Classes(itemCls, "ui-menu-item-danger")
		}
		inner := make([]core.Node, 0, 2)
		if it.Icon != "" {
			inner = append(inner, icons.Render(it.Icon, icons.Options{Size: core.SizeSM}))
		}
		inner = append(inner, core.H("span", nil, core.Text(it.Label)))
		if it.Href != "" {
			menuChildren = append(menuChildren, core.H("a", core.Attrs{"class": itemCls, "role": "menuitem", "href": core.SafeURL(it.Href)}, inner...))
		} else {
			menuChildren = append(menuChildren, core.H("button", core.Attrs{"class": itemCls, "type": "button", "role": "menuitem", "data-ui-on-click": it.OnClick}, inner...))
		}
	}
	menu := core.H("div", core.Attrs{"id": menuID, "class": "ui-menu-panel", "role": "menu", "hidden": core.BoolAttrValue}, menuChildren...)
	return core.H("div", core.Attrs{"class": "ui-dropdown ui-split-btn"},
		core.H("div", core.Attrs{"class": "ui-btn-group", "role": "group"}, mainBtn, toggleBtn),
		menu,
	)
}

// SegmentOption defines one segment in a SegmentedControl.
type SegmentOption struct {
	Value string
	Label string
	Icon  icons.Name
}

// SegmentedControl renders a pill/bar radio-like selector group.
func SegmentedControl(name string, options []SegmentOption, selected string, extraAttrs ...core.Attrs) core.Node {
	attrs := core.Attrs{"class": "ui-segmented", "role": "radiogroup", "data-ui-segmented": name}
	for _, a := range extraAttrs {
		attrs = core.MergeAttrs(attrs, a)
	}
	nodes := make([]core.Node, 0, len(options))
	for _, opt := range options {
		isSel := opt.Value == selected
		cls := "ui-segment-item"
		if isSel {
			cls = core.Classes(cls, "is-active")
		}
		itemAttrs := core.Attrs{
			"type":          "button",
			"class":         cls,
			"role":          "radio",
			"aria-checked":  fmt.Sprintf("%v", isSel),
			"data-ui-value": opt.Value,
		}
		inner := make([]core.Node, 0, 2)
		if opt.Icon != "" {
			inner = append(inner, icons.Render(opt.Icon, icons.Options{Size: core.SizeSM}))
		}
		if opt.Label != "" {
			inner = append(inner, core.H("span", nil, core.Text(opt.Label)))
		}
		nodes = append(nodes, core.H("button", itemAttrs, inner...))
	}
	return core.H("div", attrs, nodes...)
}

// ChipButton renders a selectable or dismissible compact action chip button.
func ChipButton(label string, icon icons.Name, active, dismissible bool) core.Node {
	cls := "ui-chip ui-chip-btn"
	if active {
		cls = core.Classes(cls, "is-active")
	}
	children := make([]core.Node, 0, 3)
	if icon != "" {
		children = append(children, icons.Render(icon, icons.Options{Size: core.SizeXS}))
	}
	children = append(children, core.H("span", nil, core.Text(strings.TrimSpace(label))))
	if dismissible {
		children = append(children, icons.Render(icons.X, icons.Options{Size: core.SizeXS, Class: "ui-chip-x"}))
	}
	return core.H("button", core.Attrs{
		"type":           "button",
		"class":          cls,
		"data-ui-toggle": "true",
		"aria-pressed":   fmt.Sprintf("%v", active),
	}, children...)
}

func buildPreset(label string, variant Variant, tone core.Tone, opts ...func(*Props)) core.Node {
	p := Props{Label: label, Variant: variant, Tone: tone}
	for _, fn := range opts {
		if fn != nil {
			fn(&p)
		}
	}
	return Button(p)
}

// Option builders for fluent button customization.
func WithIcon(icon icons.Name) func(*Props)     { return func(p *Props) { p.IconLeft = icon } }
func WithIconRight(icon icons.Name) func(*Props) { return func(p *Props) { p.IconRight = icon } }
func WithSize(sz core.Size) func(*Props)         { return func(p *Props) { p.Size = sz } }
func WithShape(sh Shape) func(*Props)            { return func(p *Props) { p.Shape = sh } }
func WithVariant(v Variant) func(*Props)         { return func(p *Props) { p.Variant = v } }
func WithTone(t core.Tone) func(*Props)          { return func(p *Props) { p.Tone = t } }
func WithLoading(label string) func(*Props)      { return func(p *Props) { p.Loading = true; p.LoadingLabel = label } }
func WithDisabled(d bool) func(*Props)           { return func(p *Props) { p.Disabled = d } }
func WithBlock() func(*Props)                    { return func(p *Props) { p.Block = true } }
func WithHref(href string) func(*Props)          { return func(p *Props) { p.Href = href } }
func WithBadge(badge string) func(*Props)        { return func(p *Props) { p.Badge = badge } }
func WithLabelKey(key string) func(*Props)       { return func(p *Props) { p.LabelKey = key } }
func WithClass(cls string) func(*Props)          { return func(p *Props) { p.Class = core.Classes(p.Class, cls) } }
func WithOnClick(action string) func(*Props)     { return func(p *Props) { p.OnClick = action } }
func WithType(t string) func(*Props)             { return func(p *Props) { p.Type = t } }
