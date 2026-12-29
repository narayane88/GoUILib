package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v3/assets"
	"github.com/narayane88/GoUILib/v3/audit"
	"github.com/narayane88/GoUILib/v3/components/composite"
	"github.com/narayane88/GoUILib/v3/components/layout"
	"github.com/narayane88/GoUILib/v3/components/navigation"
	"github.com/narayane88/GoUILib/v3/components/overlays"
	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/i18n"
	"github.com/narayane88/GoUILib/v3/icons"
	"github.com/narayane88/GoUILib/v3/render/web"
	"github.com/narayane88/GoUILib/v3/theme"
)

func TestV23IconsExpansion(t *testing.T) {
	// 383 built-in icons (other tests in this package may register 1 custom icon)
	if got := icons.Count(); got < 383 {
		t.Fatalf("expected >= 383 built-in icons in v2.3.0, got %d", got)
	}
	for _, cat := range []icons.Category{icons.CatBusiness, icons.CatTechAI, icons.CatAccessibility} {
		list := icons.ByCategory(cat)
		if len(list) < 20 {
			t.Errorf("expected >= 20 icons in category %q, got %d", cat, len(list))
		}
	}
	for _, name := range []icons.Name{icons.ReceiptRupee, icons.QrUpi, icons.Brain, icons.ShieldKey, icons.Accessibility, icons.SunMoon} {
		if !icons.Exists(name) {
			t.Errorf("expected icon %q to be registered", name)
		}
	}
}

func TestV23ComponentsAndWebRenderer(t *testing.T) {
	ctx := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctx, "mr", true)
	ctx.CSPNonce = "test-nonce-123"
	ctx.ThemeID = "auto"

	body := layout.AppShell(layout.AppShellProps{
		Navbar: navigation.Navbar(core.Text("App"), []navigation.NavLink{{Label: "Home", Href: "#"}}, core.Fragment(
			composite.NotificationCenter(composite.NotificationCenterProps{
				ID: "n1",
				Items: []composite.NotificationItem{
					{Title: "Invoice paid", Message: "₹500", Time: "2m", Unread: true},
				},
			}),
			composite.UserMenu(composite.UserMenuProps{
				ID:   "u1",
				Name: "प्रिया जोशी",
				Role: "Admin",
				Items: []composite.UserMenuItem{
					{Label: "Profile", Href: "#p", Icon: icons.User},
				},
			}),
		)),
		Main: core.Fragment(
			composite.DensitySwitcher(),
			navigation.SkipLink("main-content"),
		),
		Overlays: overlays.CommandPalette(overlays.CommandPaletteProps{
			ID: "cmd-test",
			Groups: []overlays.CommandGroup{
				{Heading: "Nav", Items: []overlays.CommandItem{{Label: "Themes", Href: "#themes", Icon: icons.Palette, Shortcut: []string{"G", "T"}}}},
			},
		}),
		Toasts: overlays.ToastContainer(),
	})

	r := web.New()
	doc, err := r.RenderPage(ctx, "v2.3 Test", body)
	if err != nil {
		t.Fatalf("RenderPage error: %v", err)
	}

	checks := []string{
		`class="ui-skip-link"`,
		`id="main-content"`,
		`data-ui-cmd-palette="true"`,
		`data-ui-cmd-filter="cmd-test"`,
		`data-ui-set-density="compact"`,
		`data-ui-set-density="spacious"`,
		`data-ui-notif-read-all="n1"`,
		`class="ui-user-menu-trigger"`,
		`<meta name="theme-color" content="`,
		`data-theme-mode="auto"`,
		`<style nonce="test-nonce-123">`,
		`<script nonce="test-nonce-123">`,
		`id="ui-sr-announcer"`,
		`/* GoUILib · v`,
	}
	for _, want := range checks {
		if !strings.Contains(doc, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}

	// Verify handler persists density query param into attribute & cookie
	req := httptest.NewRequest(http.MethodGet, "/?density=compact&theme=auto", nil)
	rec := httptest.NewRecorder()
	r.Handler(func(*core.RenderContext) string { return "D" }, func(*core.RenderContext) core.Node { return body })(rec, req)
	respHTML := rec.Body.String()
	if !strings.Contains(respHTML, `data-density="compact"`) {
		t.Errorf("expected data-density=\"compact\" on HTML element")
	}
	if !strings.Contains(respHTML, `data-theme-mode="auto"`) {
		t.Errorf("expected data-theme-mode=\"auto\" on HTML element")
	}

	// Verify CSS & JS v2.3 features
	for _, tok := range []string{".ui-skip-link", ".ui-cmd-dialog", `[data-density="compact"]`, `[data-density="spacious"]`, "@media (forced-colors: active)", "@media print", ".ui-notif-badge", ".ui-user-menu-trigger"} {
		if !strings.Contains(assets.BaseCSS, tok) {
			t.Errorf("assets.BaseCSS missing %q", tok)
		}
	}
	for _, tok := range []string{"function announce(", "function applyDensity(", "function updateThemeColorMeta(", "function filterCommandPalette(", "FOCUSABLE_SEL", "prefers-color-scheme: dark", "data-ui-notif-read-all"} {
		if !strings.Contains(assets.BaseJS, tok) {
			t.Errorf("assets.BaseJS missing %q", tok)
		}
	}

	// Audit rendered page for zero FAIL / zero REFLEX
	rep := audit.FullAudit("v2.3 test", doc, theme.DefaultManager, i18n.DefaultCatalog)
	if !rep.Pass() {
		t.Errorf("FullAudit failed:\n%s", rep.FormatText())
	}
}
