package tests

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/assets"
	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func TestV40ModernCSSAndCleanAPI(t *testing.T) {
	ctx := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctx, "en", false)

	// 1. layout.Panel is now neutral (no data-theme attribute); ThemedPanel sets data-theme
	neutral := layout.Panel(core.Text("Hello")).Render(ctx)
	if strings.Contains(neutral, "data-theme=") {
		t.Errorf("expected neutral layout.Panel without data-theme, got %q", neutral)
	}
	themed := layout.ThemedPanel("dracula", core.Text("Dark")).Render(ctx)
	if !strings.Contains(themed, `data-theme="dracula"`) {
		t.Errorf("expected layout.ThemedPanel to set data-theme=\"dracula\", got %q", themed)
	}

	// 2. Modern CSS features in modular assets.BaseCSS
	for _, tok := range []string{
		"@layer tokens, base, components, utilities;",
		"@layer base {",
		"@layer components {",
		"@layer utilities {",
		"@supports (color: oklch(from red l c h))",
		"container-type: inline-size;",
		"@container (max-width: 460px)",
		"@container (max-width: 520px)",
		"[hidden] { display: none !important; }",
	} {
		if !strings.Contains(assets.BaseCSS, tok) {
			t.Errorf("BaseCSS missing %q", tok)
		}
	}

	// 3. RenderPage stamp & clean FullAudit (incl. R09)
	doc, err := web.New().RenderPage(ctx, "v4.0 Test", core.Fragment(
		layout.Panel(core.Text("Neutral panel")),
		layout.ThemedPanel("cobalt", core.Text("Scoped cobalt")),
	))
	if err != nil {
		t.Fatalf("RenderPage error: %v", err)
	}
	if !strings.Contains(doc, "/* GoUILib · v4.0.0") {
		t.Errorf("expected v4.0.0 design decision stamp")
	}
	rep := audit.FullAudit("v4.0 test", doc, theme.DefaultManager, i18n.DefaultCatalog)
	if !rep.Pass() {
		t.Errorf("FullAudit failed:\n%s", rep.FormatText())
	}
}
