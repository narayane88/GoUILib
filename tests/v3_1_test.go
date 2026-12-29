package tests

import (
	"bytes"
	"compress/gzip"
	"context"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/narayane88/GoUILib/v3/assets"
	"github.com/narayane88/GoUILib/v3/components/composite"
	"github.com/narayane88/GoUILib/v3/components/data"
	"github.com/narayane88/GoUILib/v3/components/overlays"
	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/i18n"
	"github.com/narayane88/GoUILib/v3/render/web"
	"github.com/narayane88/GoUILib/v3/theme"
)

func TestV31ProductionPerfReactivityAndSecurity(t *testing.T) {
	// 1. WriteStaticDir emits sha384 SRI hashes in manifest
	tmp := t.TempDir()
	man, err := assets.WriteStaticDir(tmp)
	if err != nil {
		t.Fatalf("WriteStaticDir failed: %v", err)
	}
	if !strings.HasPrefix(man.CSSSRI, "sha384-") || !strings.HasPrefix(man.JSSRI, "sha384-") {
		t.Errorf("expected sha384 SRI hashes, got css=%q js=%q", man.CSSSRI, man.JSSRI)
	}
	if _, err := os.Stat(filepath.Join(tmp, man.CSS)); err != nil {
		t.Fatalf("missing bundled CSS: %v", err)
	}

	// 2. External static assets + SRI + OnlyThemes + CSRFTokenFn + FontCSS + OnError
	r := web.New(web.Options{
		StaticCSSURL: "/static/" + man.CSS,
		StaticJSURL:  "/static/" + man.JS,
		StaticCSSSRI: man.CSSSRI,
		StaticJSSRI:  man.JSSRI,
		OnlyThemes:   []string{"cobalt", "dracula"},
		FontCSS:      "@font-face { font-family: 'LocalInter'; }",
		CSRFTokenFn:  func(*http.Request) string { return "csrf-xyz-99" },
	})
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()
	r.Handler(
		func(*core.RenderContext) string { return "Prod App" },
		func(*core.RenderContext) core.Node {
			return core.Fragment(
				composite.ThemeIconMenu(theme.DefaultManager, "cobalt", composite.IconMenuOptions{AllowedThemes: []string{"cobalt", "dracula"}}),
				composite.ThemeSwatchGrid(theme.DefaultManager, "cobalt", composite.SwatchGridOptions{AllowedThemes: []string{"cobalt", "dracula"}}),
				overlays.ActionToastTrigger("Archive", "Archived!", core.ToneWarning, "Undo", "/undo/1"),
				data.DataGrid(data.DataGridProps{ID: "srv-dg", Searchable: true, RemoteURL: "/api/rows", Columns: []data.GridColumn{{Key: "a", Header: "A"}}}),
			)
		},
	)(rec, req)

	doc := rec.Body.String()
	for _, want := range []string{
		`/static/` + man.CSS,
		`/static/` + man.JS,
		`integrity="` + man.CSSSRI + `"`,
		`integrity="` + man.JSSRI + `"`,
		`<meta name="csrf-token" content="csrf-xyz-99">`,
		`LocalInter`,
		`data-toast-action-label="Undo"`,
		`data-ui-dg-remote="/api/rows"`,
		`data-ui-debounce="300"`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("prod HTML missing %q", want)
		}
	}
	// Ensure external mode does NOT inline full assets.BaseCSS (~120KB)
	if len(doc) > 35000 {
		t.Errorf("expected small HTML response when external assets + OnlyThemes are active, got %d bytes", len(doc))
	}
	// Ensure subset CSS contains cobalt & dracula, not unrelated nord
	if !strings.Contains(doc, `[data-theme="cobalt"]`) || !strings.Contains(doc, `[data-theme="dracula"]`) {
		t.Errorf("expected cobalt & dracula in subset CSS")
	}
	if strings.Contains(doc, `[data-theme="nord"]`) {
		t.Errorf("did not expect nord in OnlyThemes subset CSS")
	}

	// 3. Shared SSE Hub broadcast & cleanup
	hub := web.NewHub(web.HubOptions{KeepAlive: 50 * time.Millisecond, Buffer: 4})
	defer hub.Close()
	cctx, cancel := context.WithCancel(context.Background())
	sreq := httptest.NewRequest(http.MethodGet, "/events", nil).WithContext(cctx)
	srec := httptest.NewRecorder()
	done := make(chan struct{})
	go func() {
		defer close(done)
		hub.Handler(web.New())(srec, sreq)
	}()
	deadline := time.Now().Add(time.Second)
	for hub.ClientCount() == 0 && time.Now().Before(deadline) {
		time.Sleep(5 * time.Millisecond)
	}
	if hub.ClientCount() != 1 {
		t.Fatalf("expected 1 connected SSE client, got %d", hub.ClientCount())
	}
	hub.Broadcast("ping", "live-ok")
	hub.BroadcastNode("badge", core.Text("node-ok"))
	time.Sleep(30 * time.Millisecond)
	cancel()
	<-done
	if hub.ClientCount() != 0 {
		t.Errorf("expected 0 clients after disconnect, got %d", hub.ClientCount())
	}
	body := srec.Body.String()
	if !strings.Contains(body, "event: ping") || !strings.Contains(body, "data: live-ok") || !strings.Contains(body, "event: badge") {
		t.Errorf("unexpected SSE Hub output: %q", body)
	}

	// 4. Declarative JS v3.1 tokens present
	for _, tok := range []string{"data-ui-form-swap", "data-ui-swap-mode", "data-ui-debounce", "data-ui-sse-url", "startViewTransition", "X-CSRF-Token", "visibilitychange", "aria-busy"} {
		if !strings.Contains(assets.BaseJS, tok) {
			t.Errorf("BaseJS missing %q", tok)
		}
	}

	// 5. Asset byte-size budgets (guard against accidental bloat)
	const maxCSSRaw = 160 * 1024
	const maxJSRaw = 95 * 1024
	if len(assets.BaseCSS) > maxCSSRaw {
		t.Errorf("BaseCSS exceeded budget: %d > %d bytes", len(assets.BaseCSS), maxCSSRaw)
	}
	if len(assets.BaseJS) > maxJSRaw {
		t.Errorf("BaseJS exceeded budget: %d > %d bytes", len(assets.BaseJS), maxJSRaw)
	}
	t.Logf("Asset sizes: CSS=%d B (gzip=%d B), JS=%d B (gzip=%d B)", len(assets.BaseCSS), gzipLen(assets.BaseCSS), len(assets.BaseJS), gzipLen(assets.BaseJS))

	// Ensure i18n parity unaffected
	if len(i18n.DefaultCatalog.RawKeys("en")) == 0 {
		t.Fatal("empty i18n catalog")
	}
}

func gzipLen(s string) int {
	var buf bytes.Buffer
	gw := gzip.NewWriter(&buf)
	_, _ = gw.Write([]byte(s))
	_ = gw.Close()
	return buf.Len()
}
