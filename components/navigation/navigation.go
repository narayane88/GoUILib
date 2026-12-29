package navigation

import (
	"fmt"

	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/icons"
)

// NavLink represents a single link in Navbar, Sidebar, or Breadcrumbs.
type NavLink struct {
	Label    string
	Href     string
	Icon     icons.Name
	Active   bool
	Badge    string
	Disabled bool
	OnClick  string
}

// Navbar renders a sticky, device-responsive top application header.
// On desktop (>= 1024px) links and actions display inline.
// On tablet/mobile (< 1024px) navigation links collapse into an accessible slide-down drawer
// triggered by a hamburger button while keeping brand and primary icon actions single-row.
func Navbar(brand core.Node, links []NavLink, actions core.Node) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		var linkNodes []core.Node
		var mobileLinkNodes []core.Node
		for _, l := range links {
			cls := "ui-nav-link"
			mcls := "ui-nav-drawer-link"
			if l.Active {
				cls = core.Classes(cls, "is-active")
				mcls = core.Classes(mcls, "is-active")
			}
			buildKids := func() []core.Node {
				kids := make([]core.Node, 0, 3)
				if l.Icon != "" {
					kids = append(kids, icons.Render(l.Icon, icons.Options{Size: core.SizeSM}))
				}
				kids = append(kids, core.H("span", nil, core.Text(l.Label)))
				if l.Badge != "" {
					kids = append(kids, core.H("span", core.Attrs{"class": "ui-nav-badge"}, core.Text(ctx.Digits(l.Badge))))
				}
				return kids
			}
			a := core.Attrs{"class": cls, "href": core.SafeURL(l.Href)}
			ma := core.Attrs{"class": mcls, "href": core.SafeURL(l.Href), "data-ui-nav-close": "true"}
			if l.Active {
				a["aria-current"] = "page"
				ma["aria-current"] = "page"
			}
			linkNodes = append(linkNodes, core.H("a", a, buildKids()...))
			mobileLinkNodes = append(mobileLinkNodes, core.H("a", ma, buildKids()...))
		}

		const menuID = "ui-navbar-drawer"
		openLabel := ctx.T("nav.openMenu", "Open menu")
		closeLabel := ctx.T("nav.closeMenu", "Close menu")
		hasMenu := len(linkNodes) > 0

		hamburger := core.If(hasMenu, core.H("button", core.Attrs{
			"type":                  "button",
			"class":                 "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-icon ui-btn-sm ui-nav-hamburger",
			"aria-label":            openLabel,
			"aria-expanded":         "false",
			"aria-controls":         menuID,
			"data-ui-nav-toggle":    menuID,
			"data-label-open":       openLabel,
			"data-label-close":      closeLabel,
		},
			core.H("span", core.Attrs{"class": "ui-nav-icon-open", "aria-hidden": "true"}, icons.Render(icons.Menu, icons.Options{Size: core.SizeMD})),
			core.H("span", core.Attrs{"class": "ui-nav-icon-close", "aria-hidden": "true", "hidden": core.BoolAttrValue}, icons.Render(icons.X, icons.Options{Size: core.SizeMD})),
		))

		drawer := core.If(hasMenu, core.H("nav", core.Attrs{
			"id":         menuID,
			"class":      "ui-nav-drawer",
			"aria-label": "Mobile navigation",
			"hidden":     core.BoolAttrValue,
		}, mobileLinkNodes...))

		return core.H("header", core.Attrs{"class": "ui-navbar"},
			core.H("div", core.Attrs{"class": "ui-navbar-inner"},
				core.H("div", core.Attrs{"class": "ui-navbar-brand"}, brand),
				core.If(hasMenu, core.H("nav", core.Attrs{"class": "ui-navbar-links", "aria-label": "Main"}, linkNodes...)),
				core.If(actions != nil, core.H("div", core.Attrs{"class": "ui-navbar-actions"}, actions)),
				hamburger,
			),
			drawer,
		).Render(ctx)
	})
}

// BottomNav renders a thumb-friendly fixed bottom tab bar on phones (< 768px)
// with safe-area bottom inset padding. Automatically tucks away while a virtual keyboard is open.
func BottomNav(items []NavLink) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if len(items) == 0 {
			return ""
		}
		nodes := make([]core.Node, 0, len(items))
		for _, it := range items {
			cls := "ui-bottom-nav-item"
			if it.Active {
				cls = core.Classes(cls, "is-active")
			}
			a := core.Attrs{"class": cls, "href": core.SafeURL(it.Href)}
			if it.Active {
				a["aria-current"] = "page"
			}
			var kids []core.Node
			if it.Icon != "" {
				kids = append(kids, core.H("span", core.Attrs{"class": "ui-bottom-nav-icon", "aria-hidden": "true"}, icons.Render(it.Icon, icons.Options{Size: core.SizeMD})))
			}
			if it.Label != "" {
				kids = append(kids, core.H("span", core.Attrs{"class": "ui-bottom-nav-label"}, core.Text(it.Label)))
			}
			nodes = append(nodes, core.H("a", a, kids...))
		}
		return core.H("nav", core.Attrs{
			"class":      "ui-bottom-nav",
			"aria-label": "Bottom navigation",
		}, nodes...).Render(ctx)
	})
}

// ResponsiveSidebar wraps a Sidebar so it stays persistent on desktop (>= 1024px)
// and collapses into a toggleable slide-over drawer on tablet/mobile (< 1024px).
func ResponsiveSidebar(id, toggleLabel string, groups []SidebarGroup, footer, main core.Node) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-resp-sidebar"
		}
		if toggleLabel == "" {
			toggleLabel = ctx.T("nav.menu", "Toggle Menu")
		}
		sb := Sidebar(groups, footer)
		trigger := core.H("button", core.Attrs{
			"type":                "button",
			"class":               "ui-btn ui-btn-outline ui-tone-secondary ui-btn-sm ui-rsb-trigger",
			"aria-expanded":       "false",
			"aria-controls":       id,
			"data-ui-modal-open":  id,
		},
			icons.Render(icons.Sidebar, icons.Options{Size: core.SizeSM}),
			core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(toggleLabel)),
		)
		drawer := core.H("div", core.Attrs{
			"id":                  id,
			"class":               "ui-drawer-backdrop ui-drawer-left ui-rsb-drawer",
			"hidden":              core.BoolAttrValue,
			"data-ui-modal":       "true",
			"data-ui-modal-close": id,
		},
			core.H("aside", core.Attrs{"class": "ui-drawer", "role": "dialog", "aria-modal": "true", "aria-label": toggleLabel},
				core.H("div", core.Attrs{"class": "ui-drawer-header"},
					core.H("span", core.Attrs{"class": "ui-modal-title"}, core.Text(toggleLabel)),
					core.H("button", core.Attrs{
						"type":                "button",
						"class":               "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-sm ui-btn-icon ui-shape-circle",
						"data-ui-modal-close": id,
						"aria-label":          ctx.T("action.close", "Close"),
					}, icons.Render(icons.X, icons.Options{Size: core.SizeSM})),
				),
				core.H("div", core.Attrs{"class": "ui-drawer-body"}, sb),
			),
		)
		return core.H("div", core.Attrs{"class": "ui-rsb-layout"},
			core.H("div", core.Attrs{"class": "ui-rsb-desktop"}, sb),
			core.H("div", core.Attrs{"class": "ui-rsb-main"},
				core.H("div", core.Attrs{"class": "ui-rsb-bar"}, trigger),
				main,
			),
			drawer,
		).Render(ctx)
	})
}

// SidebarGroup groups navigation items under an optional heading.
type SidebarGroup struct {
	Heading string
	Items   []NavLink
}

// Sidebar renders a vertical app navigation sidebar.
func Sidebar(groups []SidebarGroup, footer core.Node) core.Node {
	var kids []core.Node
	for _, g := range groups {
		var itemNodes []core.Node
		for _, it := range g.Items {
			cls := "ui-sidebar-link"
			if it.Active {
				cls = core.Classes(cls, "is-active")
			}
			inner := make([]core.Node, 0, 3)
			if it.Icon != "" {
				inner = append(inner, icons.Render(it.Icon, icons.Options{Size: core.SizeSM}))
			}
			inner = append(inner, core.H("span", core.Attrs{"class": "ui-sidebar-label"}, core.Text(it.Label)))
			if it.Badge != "" {
				inner = append(inner, core.H("span", core.Attrs{"class": "ui-sidebar-badge"}, core.Text(it.Badge)))
			}
			a := core.Attrs{"class": cls, "href": core.SafeURL(it.Href)}
			if it.Active {
				a["aria-current"] = "page"
			}
			itemNodes = append(itemNodes, core.H("a", a, inner...))
		}
		var gk []core.Node
		if g.Heading != "" {
			gk = append(gk, core.H("div", core.Attrs{"class": "ui-sidebar-heading"}, core.Text(g.Heading)))
		}
		gk = append(gk, itemNodes...)
		kids = append(kids, core.H("div", core.Attrs{"class": "ui-sidebar-group"}, gk...))
	}
	if footer != nil {
		kids = append(kids, core.H("div", core.Attrs{"class": "ui-sidebar-footer"}, footer))
	}
	return core.H("aside", core.Attrs{"class": "ui-sidebar", "aria-label": "Sidebar navigation"}, kids...)
}

// Breadcrumbs renders a hierarchical path trail.
func Breadcrumbs(items []NavLink) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		nodes := make([]core.Node, 0, len(items)*2)
		for i, it := range items {
			if i > 0 {
				nodes = append(nodes, core.H("span", core.Attrs{"class": "ui-crumb-sep", "aria-hidden": "true"},
					icons.Render(icons.ChevronRight, icons.Options{Size: core.SizeXS}),
				))
			}
			isLast := i == len(items)-1
			if isLast || it.Href == "" {
				nodes = append(nodes, core.H("span", core.Attrs{"class": "ui-crumb-current", "aria-current": "page"}, core.Text(it.Label)))
			} else {
				nodes = append(nodes, core.H("a", core.Attrs{"class": "ui-crumb-link", "href": core.SafeURL(it.Href)}, core.Text(it.Label)))
			}
		}
		return core.H("nav", core.Attrs{
			"class":      "ui-breadcrumbs",
			"aria-label": ctx.T("nav.breadcrumb", "Breadcrumb"),
		}, nodes...).Render(ctx)
	})
}

// TabItem describes one tab header and its panel content.
type TabItem struct {
	ID      string
	Label   string
	Icon    icons.Name
	Badge   string
	Content core.Node
	Active  bool
}

// TabVariant selects the visual tab style.
type TabVariant string

const (
	TabsLine  TabVariant = "line"
	TabsPill  TabVariant = "pill"
	TabsBoxed TabVariant = "boxed"
)

// Tabs renders an accessible tablist + tabpanel group switched smoothly in JS.
func Tabs(groupID string, variant TabVariant, items []TabItem) core.Node {
	if variant == "" {
		variant = TabsLine
	}
	hasActive := false
	for _, it := range items {
		if it.Active {
			hasActive = true
			break
		}
	}
	triggers := make([]core.Node, 0, len(items))
	panels := make([]core.Node, 0, len(items))
	for i, it := range items {
		active := it.Active || (!hasActive && i == 0)
		tabID := fmt.Sprintf("%s-tab-%s", groupID, it.ID)
		panelID := fmt.Sprintf("%s-panel-%s", groupID, it.ID)
		cls := "ui-tab"
		if active {
			cls = core.Classes(cls, "is-active")
		}
		tk := make([]core.Node, 0, 3)
		if it.Icon != "" {
			tk = append(tk, icons.Render(it.Icon, icons.Options{Size: core.SizeSM}))
		}
		tk = append(tk, core.Text(it.Label))
		if it.Badge != "" {
			tk = append(tk, core.H("span", core.Attrs{"class": "ui-tab-badge"}, core.Text(it.Badge)))
		}
		triggers = append(triggers, core.H("button", core.Attrs{
			"type":             "button",
			"id":               tabID,
			"class":            cls,
			"role":             "tab",
			"aria-selected":    fmt.Sprintf("%v", active),
			"aria-controls":    panelID,
			"data-ui-tab":      groupID,
			"data-ui-target":   panelID,
		}, tk...))
		pAttrs := core.Attrs{
			"id":              panelID,
			"class":           "ui-tab-panel",
			"role":            "tabpanel",
			"aria-labelledby": tabID,
			"data-tab-group":  groupID,
		}
		if !active {
			pAttrs["hidden"] = core.BoolAttrValue
		}
		panels = append(panels, core.H("div", pAttrs, it.Content))
	}
	return core.H("div", core.Attrs{"class": core.Classes("ui-tabs", "ui-tabs-"+string(variant)), "data-ui-tabs": groupID},
		core.H("div", core.Attrs{"class": "ui-tablist", "role": "tablist"}, triggers...),
		core.H("div", core.Attrs{"class": "ui-tab-panels"}, panels...),
	)
}

// Pagination renders localized previous/next and page number controls.
func Pagination(current, total int, baseURL string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if total < 1 {
			total = 1
		}
		if current < 1 {
			current = 1
		} else if current > total {
			current = total
		}
		pageHref := func(p int) string {
			if baseURL == "" {
				return fmt.Sprintf("#page-%d", p)
			}
			return fmt.Sprintf("%s?page=%d", baseURL, p)
		}
		var kids []core.Node
		prevDisabled := current <= 1
		prevAttrs := core.Attrs{"class": "ui-page-btn", "href": core.SafeURL(pageHref(max(1, current-1)))}
		if prevDisabled {
			prevAttrs["aria-disabled"] = "true"
			prevAttrs["class"] = "ui-page-btn is-disabled"
		}
		kids = append(kids, core.H("a", prevAttrs,
			icons.Render(icons.ChevronLeft, icons.Options{Size: core.SizeXS}),
			core.Text(ctx.T("action.previous", "Previous")),
		))
		for p := 1; p <= total; p++ {
			cls := "ui-page-num"
			pa := core.Attrs{"class": cls, "href": core.SafeURL(pageHref(p))}
			if p == current {
				pa["class"] = core.Classes(cls, "is-active")
				pa["aria-current"] = "page"
			}
			kids = append(kids, core.H("a", pa, core.Text(ctx.Digits(fmt.Sprintf("%d", p)))))
		}
		nextDisabled := current >= total
		nextAttrs := core.Attrs{"class": "ui-page-btn", "href": core.SafeURL(pageHref(min(total, current+1)))}
		if nextDisabled {
			nextAttrs["aria-disabled"] = "true"
			nextAttrs["class"] = "ui-page-btn is-disabled"
		}
		kids = append(kids, core.H("a", nextAttrs,
			core.Text(ctx.T("action.next", "Next")),
			icons.Render(icons.ChevronRight, icons.Options{Size: core.SizeXS}),
		))
		return core.H("nav", core.Attrs{
			"class":      "ui-pagination",
			"aria-label": ctx.T("nav.pagination", "Pagination"),
		}, kids...).Render(ctx)
	})
}

// Step represents a single stage inside a Stepper/Wizard.
type Step struct {
	Title       string
	Description string
	Done        bool
	Active      bool
}

// Stepper renders a horizontal multi-step progress indicator.
func Stepper(steps []Step) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		nodes := make([]core.Node, 0, len(steps))
		for i, s := range steps {
			cls := "ui-step"
			if s.Done {
				cls = core.Classes(cls, "is-done")
			} else if s.Active {
				cls = core.Classes(cls, "is-active")
			}
			var marker core.Node
			if s.Done {
				marker = icons.Render(icons.Check, icons.Options{Size: core.SizeXS})
			} else {
				marker = core.Text(ctx.Digits(fmt.Sprintf("%d", i+1)))
			}
			txt := []core.Node{core.H("div", core.Attrs{"class": "ui-step-title"}, core.Text(s.Title))}
			if s.Description != "" {
				txt = append(txt, core.H("div", core.Attrs{"class": "ui-step-desc"}, core.Text(s.Description)))
			}
			nodes = append(nodes, core.H("div", core.Attrs{"class": cls},
				core.H("div", core.Attrs{"class": "ui-step-circle"}, marker),
				core.H("div", core.Attrs{"class": "ui-step-text"}, txt...),
			))
		}
		return core.H("div", core.Attrs{"class": "ui-stepper", "role": "list"}, nodes...).Render(ctx)
	})
}

// Link renders a themed hyperlink with optional external icon.
func Link(label, href string, external bool) core.Node {
	attrs := core.Attrs{"class": "ui-link", "href": core.SafeURL(href)}
	kids := []core.Node{core.Text(label)}
	if external {
		attrs["target"] = "_blank"
		attrs["rel"] = "noopener noreferrer"
		kids = append(kids, icons.Render(icons.ExternalLink, icons.Options{Size: core.SizeXS}))
	}
	return core.H("a", attrs, kids...)
}

// TreeNode represents a node in a collapsible TreeView.
type TreeNode struct {
	Label    string
	Icon     icons.Name
	Open     bool
	Children []TreeNode
}

// TreeView renders a nested accessible file/hierarchy tree.
func TreeView(nodes []TreeNode) core.Node {
	var build func(list []TreeNode) []core.Node
	build = func(list []TreeNode) []core.Node {
		out := make([]core.Node, 0, len(list))
		for _, n := range list {
			if len(n.Children) == 0 {
				ic := n.Icon
				if ic == "" {
					ic = icons.File
				}
				out = append(out, core.H("div", core.Attrs{"class": "ui-tree-leaf"},
					icons.Render(ic, icons.Options{Size: core.SizeXS}),
					core.H("span", nil, core.Text(n.Label)),
				))
				continue
			}
			ic := n.Icon
			if ic == "" {
				ic = icons.Folder
			}
			da := core.Attrs{"class": "ui-tree-branch"}
			da.SetBool("open", n.Open)
			out = append(out, core.H("details", da,
				core.H("summary", core.Attrs{"class": "ui-tree-summary"},
					icons.Render(icons.ChevronRight, icons.Options{Size: core.SizeXS, Class: "ui-tree-caret"}),
					icons.Render(ic, icons.Options{Size: core.SizeXS}),
					core.H("span", nil, core.Text(n.Label)),
				),
				core.H("div", core.Attrs{"class": "ui-tree-children"}, build(n.Children)...),
			))
		}
		return out
	}
	return core.H("div", core.Attrs{"class": "ui-tree", "role": "tree"}, build(nodes)...)
}

// CommandPaletteTrigger renders a sleek Ctrl+K command palette button.
func CommandPaletteTrigger(targetID string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		hint := ctx.T("nav.commandHint", "Type a command or search...")
		return core.H("button", core.Attrs{
			"type":                  "button",
			"class":                 "ui-cmd-trigger",
			"data-ui-modal-open":    targetID,
			"aria-label":            hint,
		},
			icons.Render(icons.SearchIcon, icons.Options{Size: core.SizeSM}),
			core.H("span", core.Attrs{"class": "ui-cmd-placeholder"}, core.Text(hint)),
			core.H("span", core.Attrs{"class": "ui-kbd-group"},
				core.H("kbd", core.Attrs{"class": "ui-kbd"}, core.Text("Ctrl")),
				core.H("kbd", core.Attrs{"class": "ui-kbd"}, core.Text("K")),
			),
		).Render(ctx)
	})
}

// SkipLink renders a visually-hidden-until-focused keyboard accessibility link
// that jumps straight past navigation landmarks to the main content region.
func SkipLink(targetID string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if targetID == "" {
			targetID = "main-content"
		}
		href := targetID
		if len(href) > 0 && href[0] != '#' {
			href = "#" + href
		}
		return core.H("a", core.Attrs{
			"class": "ui-skip-link",
			"href":  core.SafeURL(href),
		}, core.Text(ctx.T("nav.skipToContent", "Skip to main content"))).Render(ctx)
	})
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
