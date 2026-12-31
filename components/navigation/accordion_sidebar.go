package navigation

import (
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// AccordionSidebar renders a collapsible exclusive accordion navigation sidebar.
// Opening one group automatically collapses all other groups in the same sidebar.
// Single-item groups with no heading or heading "Dashboard" render directly as top-level links.
// Pair with .ui-app-shell and .ui-app-main for independent menu & page scrolling on desktop.
func AccordionSidebar(groups []SidebarGroup) core.Node {
	var kids []core.Node
	anyOpen := false
	for _, g := range groups {
		for _, it := range g.Items {
			if it.Active {
				anyOpen = true
				break
			}
		}
	}
	for i, g := range groups {
		if len(g.Items) == 0 {
			continue
		}
		if len(g.Items) == 1 && (g.Heading == "" || g.Heading == "Dashboard") {
			it := g.Items[0]
			cls := "ui-acc-link ui-acc-top-link"
			if it.Active {
				cls = core.Classes(cls, "is-active")
			}
			inner := make([]core.Node, 0, 3)
			if it.Icon != "" {
				inner = append(inner, icons.Render(it.Icon, icons.Options{Size: core.SizeXS}))
			}
			inner = append(inner, core.H("span", core.Attrs{"class": "ui-sidebar-label"}, core.Text(it.Label)))
			if it.Badge != "" {
				inner = append(inner, core.H("span", core.Attrs{"class": "ui-sidebar-badge"}, core.Text(it.Badge)))
			}
			a := core.Attrs{"class": cls, "href": core.SafeURL(it.Href)}
			if it.Active {
				a["aria-current"] = "page"
			}
			kids = append(kids, core.H("a", a, inner...))
			continue
		}

		isOpen := false
		for _, it := range g.Items {
			if it.Active {
				isOpen = true
				break
			}
		}
		if !anyOpen && i == 0 {
			isOpen = true
		}

		items := make([]core.Node, 0, len(g.Items))
		for _, it := range g.Items {
			cls := "ui-acc-link"
			if it.Active {
				cls = core.Classes(cls, "is-active")
			}
			inner := make([]core.Node, 0, 3)
			if it.Icon != "" {
				inner = append(inner, icons.Render(it.Icon, icons.Options{Size: core.SizeXS}))
			}
			inner = append(inner, core.H("span", core.Attrs{"class": "ui-sidebar-label"}, core.Text(it.Label)))
			if it.Badge != "" {
				inner = append(inner, core.H("span", core.Attrs{"class": "ui-sidebar-badge"}, core.Text(it.Badge)))
			}
			a := core.Attrs{"class": cls, "href": core.SafeURL(it.Href)}
			if it.Active {
				a["aria-current"] = "page"
			}
			items = append(items, core.H("a", a, inner...))
		}

		ga := core.Attrs{"class": "ui-acc-group"}
		if isOpen {
			ga["open"] = core.BoolAttrValue
		}
		kids = append(kids, core.H("details", ga,
			core.H("summary", core.Attrs{"class": "ui-acc-summary"},
				core.H("span", nil, core.Text(g.Heading)),
				core.H("span", core.Attrs{"class": "ui-acc-chev", "aria-hidden": "true"}, core.Text("▸")),
			),
			core.H("div", core.Attrs{"class": "ui-acc-items"}, items...),
		))
	}
	return core.H("aside", core.Attrs{"class": "ui-acc-sidebar", "aria-label": "Navigation Menu"}, kids...)
}
