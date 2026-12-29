package layout

import "github.com/narayane88/GoUILib/v3/core"

// AppShellProps configures a full, accessible, responsive application shell
// composing a skip-link, top bar, optional sidebar, breadcrumbs, main landmark,
// footer, bottom navigation bar, overlays, and toast region without import cycles.
type AppShellProps struct {
	MainID      string    // defaults to "main-content"
	SkipLink    core.Node // optional custom skip-link (defaults to standard localized SkipLink)
	Navbar      core.Node
	Sidebar     core.Node // optional persistent/responsive sidebar rendered alongside Main
	Breadcrumbs core.Node
	Main        core.Node
	Footer      core.Node
	BottomNav   core.Node
	Overlays    core.Node // modals, drawers, command palette
	Toasts      core.Node
	MaxWidth    string // "", "sm", "md", "lg", "xl", "full" (defaults to "xl")
	Class       string
}

// AppShell renders a complete semantic landmark structure for dashboards,
// enterprise SaaS apps, and responsive mobile-first web/desktop applications.
func AppShell(p AppShellProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		mainID := p.MainID
		if mainID == "" {
			mainID = "main-content"
		}
		skip := p.SkipLink
		if skip == nil {
			skip = core.H("a", core.Attrs{
				"class": "ui-skip-link",
				"href":  core.SafeURL("#" + mainID),
			}, core.Text(ctx.T("nav.skipToContent", "Skip to main content")))
		}

		maxW := p.MaxWidth
		if maxW == "" {
			maxW = "xl"
		}

		mainInner := make([]core.Node, 0, 3)
		if p.Breadcrumbs != nil {
			mainInner = append(mainInner, core.H("div", core.Attrs{"class": "ui-appshell-crumbs"}, p.Breadcrumbs))
		}
		if p.Main != nil {
			mainInner = append(mainInner, p.Main)
		}
		if p.Footer != nil {
			mainInner = append(mainInner, p.Footer)
		}

		mainEl := core.H("main", core.Attrs{
			"id":       mainID,
			"class":    "ui-appshell-main",
			"tabindex": "-1",
		}, mainInner...)

		var content core.Node
		if p.Sidebar != nil {
			content = core.H("div", core.Attrs{"class": "ui-appshell-with-sidebar"},
				core.H("div", core.Attrs{"class": "ui-appshell-sidebar"}, p.Sidebar),
				mainEl,
			)
		} else {
			content = Container(maxW, mainEl)
		}

		parts := []core.Node{skip}
		if p.Navbar != nil {
			parts = append(parts, p.Navbar)
		}
		parts = append(parts, content)
		if p.BottomNav != nil {
			parts = append(parts, p.BottomNav)
		}
		if p.Overlays != nil {
			parts = append(parts, p.Overlays)
		}
		if p.Toasts != nil {
			parts = append(parts, p.Toasts)
		}

		cls := core.Classes("ui-appshell", p.Class)
		return core.H("div", core.Attrs{"class": cls}, parts...).Render(ctx)
	})
}
