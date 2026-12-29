package tests

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v3/assets"
	"github.com/narayane88/GoUILib/v3/audit"
	"github.com/narayane88/GoUILib/v3/components/composite"
	"github.com/narayane88/GoUILib/v3/components/data"
	"github.com/narayane88/GoUILib/v3/components/forms"
	"github.com/narayane88/GoUILib/v3/components/layout"
	"github.com/narayane88/GoUILib/v3/components/navigation"
	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/i18n"
	"github.com/narayane88/GoUILib/v3/icons"
	"github.com/narayane88/GoUILib/v3/render/web"
	"github.com/narayane88/GoUILib/v3/theme"
)

func TestV21ResponsiveAndKeyboardEngine(t *testing.T) {
	ctx := core.NewRenderContext()
	ctx.ThemeID = "studio"
	i18n.DefaultCatalog.ConfigureContext(ctx, "mr", true)

	// 1. Viewport meta includes viewport-fit=cover & interactive-widget=resizes-content
	r := web.New()
	doc, err := r.RenderPage(ctx, "Responsive", core.Fragment(
		navigation.Navbar(core.Text("App"), []navigation.NavLink{{Label: "Home", Href: "#"}},
			core.Fragment(
				composite.LanguageIconMenu(i18n.DefaultCatalog, composite.IconMenuOptions{IncludeDigits: true}),
				composite.ThemeIconMenu(theme.DefaultManager, ctx.Theme()),
			)),
		layout.ResponsiveGrid(layout.BreakpointCols{Base: 1, MD: 2, XL: 4}, "1rem", core.Text("Cell")),
		layout.ResponsiveStack(layout.StackProps{Gap: "0.5rem"}, core.Text("A"), core.Text("B")),
		layout.HideOn("mobile", core.Text("Desktop only")),
		layout.ShowOn("mobile", core.Text("Mobile only")),
		layout.ResponsiveRail("Filters", core.Text("Rail"), core.Text("Main")),
		navigation.BottomNav([]navigation.NavLink{{Label: "Home", Href: "#", Icon: icons.Home, Active: true}}),
		navigation.ResponsiveSidebar("sb-test", "Menu", []navigation.SidebarGroup{{Heading: "Nav", Items: []navigation.NavLink{{Label: "Dash", Href: "#"}}}}, nil, core.Text("Body")),
		data.Table(data.TableProps{
			StackOnMobile: true,
			Columns:       []data.Column{{Header: "Project"}, {Header: "Amount"}},
			Rows:          [][]core.Node{{core.Text("Pune"), core.Text("₹100")}},
		}),
		forms.TextInput(forms.InputProps{ID: "em", Type: "email", EnterKeyHint: "next"}),
		forms.TextInput(forms.InputProps{ID: "ph", Type: "tel"}),
		forms.OTPInput("otp-v21", "otp", 4),
	))
	if err != nil {
		t.Fatalf("RenderPage failed: %v", err)
	}

	checks := []struct {
		name string
		want string
	}{
		{"viewport cover + keyboard widget", `interactive-widget=resizes-content`},
		{"navbar hamburger toggle", `data-ui-nav-toggle="ui-navbar-drawer"`},
		{"bottom nav", `class="ui-bottom-nav"`},
		{"responsive sidebar drawer", `class="ui-rsb-layout"`},
		{"responsive grid", `ui-rg-base-1 ui-rg-sm-1 ui-rg-md-2 ui-rg-lg-2 ui-rg-xl-4`},
		{"language icon menu", `id="ui-lang-icon-menu"`},
		{"language digits row", `data-ui-digits-toggle="true"`},
		{"theme icon menu", `id="ui-theme-icon-menu"`},
		{"theme menu search", `data-ui-theme-menu-filter="ui-theme-icon-menu"`},
		{"table stack on mobile", `is-stack-mobile`},
		{"table data-label", `data-label="Project"`},
		{"email inputmode", `inputmode="email"`},
		{"email enterkeyhint", `enterkeyhint="next"`},
		{"email autocapitalize", `autocapitalize="none"`},
		{"tel inputmode", `inputmode="tel"`},
		{"otp enterkeyhint", `enterkeyhint="next"`},
	}
	for _, ch := range checks {
		if !strings.Contains(doc, ch.want) {
			t.Errorf("missing %s (%q)", ch.name, ch.want)
		}
	}

	// 2. CSS & JS runtime include keyboard & safe-area hooks
	if !strings.Contains(assets.BaseCSS, "--ui-kb-offset") || !strings.Contains(assets.BaseCSS, "env(safe-area-inset-bottom") {
		t.Errorf("BaseCSS missing virtual keyboard or safe-area tokens")
	}
	if !strings.Contains(assets.BaseJS, "visualViewport") || !strings.Contains(assets.BaseJS, "ensureFieldVisible") {
		t.Errorf("BaseJS missing visualViewport virtual keyboard engine")
	}

	// 3. Rendered responsive doc passes full audit with 0 FAIL
	rep := audit.FullAudit("v2.1-responsive", doc, theme.DefaultManager, i18n.DefaultCatalog)
	if !rep.Pass() {
		t.Fatalf("expected responsive doc to pass audit:\n%s", rep.FormatText())
	}

	// 4. New audit gates G08, R07, R08 fire properly on bad markup
	bad := `<html><body><div style="min-width: 600px; height: 100vh">bad</div></body></html>`
	badRep := audit.CheckHTML("bad-resp", bad)
	if badRep.Pass() {
		t.Fatalf("expected G08 viewport missing failure")
	}
	if badRep.ReflexCount < 2 {
		t.Fatalf("expected R07 + R08 reflex warnings, got %d:\n%s", badRep.ReflexCount, badRep.FormatText())
	}
}
