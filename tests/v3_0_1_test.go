package tests

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/composite"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func TestV301FixesAndHygiene(t *testing.T) {
	// 1. R01 must NOT false-positive on ThemeIconMenu's 58 aria-hidden swatch previews
	ctx := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctx, "en", false)
	r := web.New()
	doc, err := r.RenderPage(ctx, "Menu Test", composite.ThemeIconMenu(theme.DefaultManager, "cobalt"))
	if err != nil {
		t.Fatalf("RenderPage error: %v", err)
	}
	rep := audit.CheckHTML("theme-icon-menu", doc)
	for _, f := range rep.Findings {
		if f.Gate == "R01" {
			t.Errorf("unexpected R01 false positive on ThemeIconMenu: %+v", f)
		}
	}

	// 2. R09 must flag unregistered data-theme values
	bad := `<div data-theme="Billing Panel">oops</div>`
	badRep := audit.CheckHTML("bad-theme", bad)
	foundR09 := false
	for _, f := range badRep.Findings {
		if f.Gate == "R09" {
			foundR09 = true
		}
	}
	if !foundR09 {
		t.Errorf("expected R09 warning for unregistered data-theme=\"Billing Panel\", got %+v", badRep.Findings)
	}

	// 3. buttons.WithType sets HTML type attribute
	btnHTML := buttons.Primary("Submit", buttons.WithType("submit")).Render(ctx)
	if !strings.Contains(btnHTML, `type="submit"`) {
		t.Errorf("expected type=\"submit\" in button HTML, got %q", btnHTML)
	}

	// 4. RenderContext.Density is populated by ContextFromRequest & honored by RenderPage
	req := httptest.NewRequest(http.MethodGet, "/?density=spacious", nil)
	rctx := r.ContextFromRequest(req)
	if rctx.Density != "spacious" {
		t.Fatalf("expected ctx.Density=\"spacious\", got %q", rctx.Density)
	}
	dDoc, err := r.RenderPage(rctx, "Density", core.Text("ok"))
	if err != nil {
		t.Fatalf("RenderPage error: %v", err)
	}
	if !strings.Contains(dDoc, `data-density="spacious"`) {
		t.Errorf("expected data-density=\"spacious\" on <html>")
	}

	// 5. Optional Indic script glyphs appear in LanguageIconMenu
	cat := i18n.NewCatalog()
	for _, code := range []string{"gu", "bn", "ta", "te", "kn"} {
		cat.RegisterIndicLocale(code, nil)
	}
	menuHTML := composite.LanguageIconMenu(cat).Render(ctx)
	for _, glyph := range []string{"અ", "অ", "அ", "అ", "ಅ"} {
		if !strings.Contains(menuHTML, glyph) {
			t.Errorf("expected Indic script glyph %q in LanguageIconMenu", glyph)
		}
	}
}
