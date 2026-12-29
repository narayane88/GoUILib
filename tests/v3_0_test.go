package tests

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/narayane88/GoUILib/v4/assets"
	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/composite"
	"github.com/narayane88/GoUILib/v4/components/forms"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func TestV30PlatformReactivityAndWidgets(t *testing.T) {
	ctx := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctx, "mr", true)

	// 1. Typed form validation (localized EN/HI/MR)
	vals := url.Values{"name": {"A"}, "email": {"bad-email"}, "age": {"12"}}
	vr := forms.Validate(ctx, vals, []forms.FieldRule{
		{Name: "name", Label: "नाव", Required: true, MinLen: 3},
		{Name: "email", Label: "ईमेल", Email: true},
		{Name: "age", Label: "वय", HasMin: true, MinNum: 18},
	})
	if vr.Valid() {
		t.Fatal("expected validation errors")
	}
	if !strings.Contains(vr.Error("name"), "३") {
		t.Errorf("expected Devanagari minLen in Marathi error, got %q", vr.Error("name"))
	}
	if vr.Error("email") == "" || vr.Error("age") == "" {
		t.Errorf("expected email and age errors, got %+v", vr.Errors)
	}

	// 2. PartialHandler + SSE Stream
	r := web.New()
	ph := r.PartialHandler(func(_ *core.RenderContext, _ *http.Request) core.Node {
		return core.H("span", core.Attrs{"id": "ok"}, core.Text("partial-ok"))
	})
	req := httptest.NewRequest(http.MethodGet, "/partial", nil)
	rec := httptest.NewRecorder()
	ph(rec, req)
	if !strings.Contains(rec.Body.String(), "partial-ok") {
		t.Fatalf("expected partial-ok, got %q", rec.Body.String())
	}

	srec := httptest.NewRecorder()
	stream, ok := r.NewStream(srec, httptest.NewRequest(http.MethodGet, "/sse", nil))
	if !ok {
		t.Fatal("expected Stream to initialize on httptest.ResponseRecorder")
	}
	if err := stream.SendNode("tick", core.Text("hello-sse")); err != nil {
		t.Fatalf("SendNode error: %v", err)
	}
	if !strings.Contains(srec.Body.String(), "event: tick") || !strings.Contains(srec.Body.String(), "data: hello-sse") {
		t.Errorf("unexpected SSE body: %q", srec.Body.String())
	}

	// 3. Domain widgets render + audit cleanly
	body := core.Fragment(
		composite.InvoiceCard(composite.InvoiceProps{
			Number: "INV-9", Date: "28 Dec 2026", SellerName: "Acme", SellerGSTIN: "27AABCA", BuyerName: "Client", GSTRate: 18, UPIID: "acme@upi",
			Items: []composite.InvoiceItem{{Description: "Service", HSN: "9983", Qty: 1, Rate: 1000}},
		}),
		composite.ChatThread(composite.ChatThreadProps{
			Title: "Chat", Typing: true,
			Messages: []composite.ChatMessage{
				{Sender: "A", Text: "Hi", Time: "10:00"},
				{Text: "Hello", Time: "10:01", Outgoing: true, Read: true},
			},
		}),
		composite.KanbanBoard("kb-test", []composite.KanbanColumn{
			{Title: "Todo", Cards: []composite.KanbanCard{{Title: "Ship v3.0", Tag: "release", Assignee: "Team"}}},
		}),
		composite.RelativeTime(time.Now().Add(-5*time.Minute)),
		composite.CountdownTimer("cd-test", 120, "SLA"),
		composite.SpotlightTour("tour-test", []composite.TourStep{{TargetSelector: "#kb-test", Title: "Board", Body: "Swipe on mobile"}}),
	)
	doc, err := r.RenderPage(ctx, "v3.0 Test", body)
	if err != nil {
		t.Fatalf("RenderPage error: %v", err)
	}
	for _, tok := range []string{"ui-invoice", "CGST", "SGST", "acme@upi", "ui-chat-typing", "ui-kanban", "ui-reltime", "data-ui-countdown", "data-ui-tour", "/* GoUILib · v"} {
		if !strings.Contains(doc, tok) {
			t.Errorf("rendered HTML missing %q", tok)
		}
	}
	rep := audit.FullAudit("v3.0 test", doc, theme.DefaultManager, i18n.DefaultCatalog)
	if !rep.Pass() {
		t.Errorf("FullAudit failed:\n%s", rep.FormatText())
	}

	// 4. Optional Indic hooks
	cat := i18n.NewCatalog()
	if !cat.RegisterIndicLocale("gu", map[string]string{"action.save": "સાચવો"}) {
		t.Fatal("expected gu locale registration to succeed")
	}
	if got := i18n.FormatIndicDigits("2026", "gu"); got != "૨૦૨૬" {
		t.Errorf("expected Gujarati digits ૨૦૨૬, got %q", got)
	}
	if got := i18n.FormatIndicDigits("123", "bn"); got != "১২৩" {
		t.Errorf("expected Bengali digits ১২৩, got %q", got)
	}

	// 5. Theme exporters
	j, err := theme.DefaultManager.ExportJSON()
	if err != nil || len(j) < 100 {
		t.Fatalf("ExportJSON failed: err=%v len=%d", err, len(j))
	}
	if !strings.Contains(theme.DefaultManager.ExportTailwindV4(), "@theme {") {
		t.Errorf("ExportTailwindV4 missing @theme block")
	}
	if !strings.Contains(theme.DefaultManager.ExportCSSFile(), "--ui-primary") {
		t.Errorf("ExportCSSFile missing --ui-primary")
	}

	// 6. Static Asset Bundler
	tmp := t.TempDir()
	man, err := assets.WriteStaticDir(tmp)
	if err != nil {
		t.Fatalf("WriteStaticDir failed: %v", err)
	}
	for _, f := range []string{man.CSS, man.JS, "manifest.json"} {
		if _, err := os.Stat(filepath.Join(tmp, f)); err != nil {
			t.Errorf("expected bundled asset %s: %v", f, err)
		}
	}
}
