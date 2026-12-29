package tests

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/icons"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func TestV2MaterialThemesAndDealer(t *testing.T) {
	mgr := theme.NewManager()
	for _, id := range []string{"cobalt", "studio", "atelier", "dusk", "kiln", "terminal"} {
		th, ok := mgr.Get(id)
		if !ok {
			t.Fatalf("missing material theme %q", id)
		}
		if th.Genre == "" || th.Material == "" || len(th.Keywords) == 0 {
			t.Errorf("theme %q missing material metadata", id)
		}
	}

	// Dealer picks matching themes and honors exclusions
	deals := mgr.Deal("developer api docs", 3)
	if len(deals) != 3 {
		t.Fatalf("expected 3 dealt themes, got %d", len(deals))
	}
	if deals[0].Theme.ID != "cobalt" {
		t.Errorf("expected cobalt as top deal for developer api docs, got %q", deals[0].Theme.ID)
	}
	dealsEx := mgr.Deal("developer api docs", 3, "cobalt")
	for _, d := range dealsEx {
		if d.Theme.ID == "cobalt" {
			t.Errorf("excluded theme cobalt was returned by Deal")
		}
	}

	// Verify social & everyday icons exist and total >= 300
	if icons.Count() < 300 {
		t.Fatalf("expected >= 300 vector icons, got %d", icons.Count())
	}
	for _, ic := range []icons.Name{
		icons.WhatsApp, icons.Facebook, icons.Instagram, icons.YouTube, icons.LinkedIn,
		icons.GitHub, icons.Telegram, icons.Car, icons.Hospital, icons.Coffee, icons.Fingerprint,
	} {
		if !icons.Exists(ic) {
			t.Errorf("missing expected social/everyday icon %q", ic)
		}
	}

	// Contrast audit passes across all 58 themes
	for _, f := range mgr.AuditContrast() {
		if !f.Passed {
			t.Errorf("contrast audit failed: theme=%s pair=%s ratio=%.2f target=%.1f",
				f.ThemeID, f.Pair, f.Ratio, f.Target)
		}
	}
}

func TestV2AuditGatesAndWebStamp(t *testing.T) {
	// Deliberately flawed HTML must trigger Floor FAILs
	badHTML := `<html><body><a href="javascript:alert(1)">bad</a><button class="ui-btn ui-btn-icon">x</button><img src="a.png"><div id="dup"></div><div id="dup"></div></body></html>`
	badRep := audit.CheckHTML("bad", badHTML)
	if badRep.Pass() {
		t.Fatalf("expected bad HTML to fail audit, got PASS")
	}
	if badRep.FailCount < 5 {
		t.Fatalf("expected >= 5 Floor failures, got %d:\n%s", badRep.FailCount, badRep.FormatText())
	}

	// Good rendered GoUILib v2 page with Marathi locale must pass all gates and include stamp
	ctx := core.NewRenderContext()
	ctx.ThemeID = "cobalt"
	i18n.DefaultCatalog.ConfigureContext(ctx, "mr", true)
	r := web.New()
	page := core.Fragment(
		layout.MetricStrip([]layout.StripMetric{{Value: "14", Label: "Themes"}}),
		layout.FeatureLedger([]layout.LedgerRow{{Title: "महाराष्ट्र", Detail: "देवनागरी चाचणी"}}),
		layout.BentoGrid(2, []layout.BentoItem{{Span: 1, Title: "A", Content: buttons.Icon(icons.Save, "जतन करा")}}),
		layout.SplitStudio(core.Text("Rail"), layout.Specimen("Spec", core.Text("Body"))),
	)
	doc, err := r.RenderPage(ctx, "GoUILib v2 Test", page)
	if err != nil {
		t.Fatalf("RenderPage error: %v", err)
	}
	if !strings.Contains(doc, "/* GoUILib · v") || !strings.Contains(doc, "· theme=cobalt · genre=modern-minimal") {
		t.Fatalf("missing GoUILib design decision stamp comment in rendered HTML")
	}
	if !strings.Contains(doc, "१४") {
		t.Errorf("expected Devanagari digits in MetricStrip output")
	}
	goodRep := audit.FullAudit("good", doc, theme.DefaultManager, i18n.DefaultCatalog)
	if !goodRep.Pass() {
		t.Fatalf("expected clean v2 page to pass audit:\n%s", goodRep.FormatText())
	}
}
