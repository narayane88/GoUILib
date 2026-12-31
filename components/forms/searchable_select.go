package forms

import (
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
)

// SearchableSelectOption represents one option inside SearchableSelect.
type SearchableSelectOption struct {
	Value  string
	Label  string
	Search string // optional extra searchable keywords (e.g. mobile, code, aliases)
}

// SearchableSelectProps configures a single-select searchable dropdown wrapped in GoUILib's bordered .ui-input-wrap.
type SearchableSelectProps struct {
	ID          string
	Name        string
	Placeholder string
	EmptyLabel  string
	Options     []SearchableSelectOption
	Selected    string
	Required    bool
	Disabled    bool
	ExtraAttrs  core.Attrs
}

// SearchableSelect renders a native <select> enhanced progressively into a bordered multi-word searchable combobox.
// Because it preserves the underlying <select>, it stays compatible with native form submission, draft restore, and no-JS fallback.
func SearchableSelect(p SearchableSelectProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		id := p.ID
		if id == "" {
			id = "ui-ss"
		}
		name := p.Name
		if name == "" {
			name = id
		}
		ph := p.Placeholder
		if ph == "" {
			ph = ctx.T("form.searchOptions", "Type any word to search...")
		}
		emptyLbl := p.EmptyLabel
		if emptyLbl == "" {
			emptyLbl = "-- Select --"
		}

		attrs := core.Attrs{
			"id":                        id,
			"name":                      name,
			"class":                     "ui-select",
			"data-ui-searchable-select": "true",
			"data-placeholder":          ph,
		}
		if p.Required {
			attrs["required"] = core.BoolAttrValue
		}
		if p.Disabled {
			attrs["disabled"] = core.BoolAttrValue
		}
		for k, v := range p.ExtraAttrs {
			attrs[k] = v
		}

		nodes := make([]core.Node, 0, len(p.Options)+1)
		nodes = append(nodes, core.H("option", core.Attrs{"value": ""}, core.Text(emptyLbl)))
		for _, o := range p.Options {
			oa := core.Attrs{"value": o.Value}
			if o.Value == p.Selected && p.Selected != "" {
				oa["selected"] = core.BoolAttrValue
			}
			kw := strings.TrimSpace(o.Search)
			if kw != "" {
				oa["data-search"] = kw
			}
			nodes = append(nodes, core.H("option", oa, core.Text(o.Label)))
		}
		return core.H("select", attrs, nodes...).Render(ctx)
	})
}
