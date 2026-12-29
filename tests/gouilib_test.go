package tests

import (
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v3/assets"
	"github.com/narayane88/GoUILib/v3/components/buttons"
	"github.com/narayane88/GoUILib/v3/components/composite"
	"github.com/narayane88/GoUILib/v3/components/data"
	"github.com/narayane88/GoUILib/v3/components/forms"
	"github.com/narayane88/GoUILib/v3/components/navigation"
	"github.com/narayane88/GoUILib/v3/components/overlays"
	"github.com/narayane88/GoUILib/v3/components/typography"
	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/i18n"
	"github.com/narayane88/GoUILib/v3/icons"
	"github.com/narayane88/GoUILib/v3/render/web"
	"github.com/narayane88/GoUILib/v3/theme"
)

func TestThemesAndWCAGContrast(t *testing.T) {
	mgr := theme.NewManager()
	list := mgr.List()
	if len(list) != 58 {
		t.Fatalf("expected 58 preset themes (50 material themes + 8 classic), got %d", len(list))
	}

	css := mgr.EmitAllCSS()
	for _, th := range list {
		if !strings.Contains(css, `[data-theme="`+th.ID+`"]`) {
			t.Errorf("missing CSS selector for theme %q", th.ID)
		}
		canvasRatio := theme.ContrastRatio(th.Colors.FgPrimary, th.Colors.BgCanvas)
		surfaceRatio := theme.ContrastRatio(th.Colors.FgPrimary, th.Colors.BgSurface)
		btnRatio := theme.ContrastRatio(th.Colors.Primary.Fg, th.Colors.Primary.Base)

		if canvasRatio < 4.5 {
			t.Errorf("theme %s FgPrimary/BgCanvas contrast too low: %.2f", th.ID, canvasRatio)
		}
		if surfaceRatio < 4.5 {
			t.Errorf("theme %s FgPrimary/BgSurface contrast too low: %.2f", th.ID, surfaceRatio)
		}
		if btnRatio < 4.5 {
			t.Errorf("theme %s Primary fg/base contrast too low: %.2f", th.ID, btnRatio)
		}
		if th.ID == "high-contrast" && surfaceRatio < 7.0 {
			t.Errorf("high-contrast theme should target AAA (>=7.0), got %.2f", surfaceRatio)
		}
	}

	// Test Extend
	custom, err := mgr.Extend("dark", "midnight", "Midnight", func(th *theme.Theme) {
		th.Colors.Primary.Base = "#06b6d4"
	})
	if err != nil || custom.ID != "midnight" {
		t.Fatalf("Extend failed: %v", err)
	}

	// Test LoadJSON
	jTheme, err := mgr.LoadJSON([]byte(`{"id":"custom-json","name":"Custom","polarity":"light","colors":{"bgCanvas":"#ffffff","fgPrimary":"#111111"}}`))
	if err != nil || jTheme.ID != "custom-json" {
		t.Fatalf("LoadJSON failed: %v", err)
	}
}

func TestI18nParityAndHelpers(t *testing.T) {
	cat := i18n.NewCatalog()
	en := cat.RawKeys("en")
	hi := cat.RawKeys("hi")
	mr := cat.RawKeys("mr")

	for k := range en {
		if _, ok := hi[k]; !ok {
			t.Errorf("Hindi (hi) missing key %q", k)
		}
		if _, ok := mr[k]; !ok {
			t.Errorf("Marathi (mr) missing key %q", k)
		}
	}

	if got := cat.T("mr", "action.save"); got != "जतन करा" {
		t.Errorf("unexpected Marathi save label: %q", got)
	}
	if got := cat.T("hi", "action.save"); got != "सहेजें" {
		t.Errorf("unexpected Hindi save label: %q", got)
	}
	if got := cat.T("mr", "table.showing", map[string]any{"from": 1, "to": 10, "total": 50}); !strings.Contains(got, "50") {
		t.Errorf("interpolation failed: %q", got)
	}
	if got := cat.Plural("en", "items", 1); got != "1 item" {
		t.Errorf("singular plural failed: %q", got)
	}
	if got := cat.Plural("en", "items", 5); got != "5 items" {
		t.Errorf("plural failed: %q", got)
	}
	if dev := i18n.ToDevanagariDigits("2026"); dev != "२०२६" {
		t.Errorf("ToDevanagariDigits failed: %q", dev)
	}
	if asc := i18n.ToASCIIDigits("२०२६"); asc != "2026" {
		t.Errorf("ToASCIIDigits failed: %q", asc)
	}
	if inr := i18n.FormatINR(1245680, false); inr != "₹12,45,680" {
		t.Errorf("FormatINR failed: %q", inr)
	}
	if inrDev := i18n.FormatINR(1245680, true); inrDev != "₹१२,४५,६८०" {
		t.Errorf("FormatINR Devanagari failed: %q", inrDev)
	}
}

func TestIconsCatalog(t *testing.T) {
	if icons.Count() < 180 {
		t.Fatalf("expected >= 180 built-in icons, got %d", icons.Count())
	}
	for _, m := range icons.List() {
		svg := icons.SVG(m.Name, icons.Options{Size: core.SizeMD})
		if !strings.HasPrefix(svg, "<svg ") || !strings.HasSuffix(svg, "</svg>") {
			t.Errorf("invalid SVG for icon %q", m.Name)
		}
	}
	matches := icons.Search("rupee")
	if len(matches) == 0 {
		t.Errorf("expected rupee icon search match")
	}
	icons.Register(icons.Meta{Name: "custom-star", Category: icons.CatMisc, Body: `<circle cx="12" cy="12" r="5"/>`})
	if !icons.Exists("custom-star") {
		t.Errorf("custom icon registration failed")
	}
}

func TestSecurityAndComponents(t *testing.T) {
	ctx := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctx, "mr", true)

	// XSS escaping check
	out := typography.Text(`<script>alert("xss")</script>`).Render(ctx)
	if strings.Contains(out, "<script>") {
		t.Fatalf("XSS not escaped: %s", out)
	}

	// SafeURL check
	if got := core.SafeURL("javascript:alert(1)"); got != "#" {
		t.Fatalf("expected javascript: URL blocked, got %q", got)
	}

	// Buttons check
	btnHTML := buttons.Icon(icons.Trash, "हटवा", buttons.WithTone(core.ToneDanger)).Render(ctx)
	if !strings.Contains(btnHTML, `aria-label="हटवा"`) || !strings.Contains(btnHTML, "<svg ") {
		t.Fatalf("icon button missing aria-label or svg: %s", btnHTML)
	}
	togHTML := buttons.ToggleButton("बुकमार्क", icons.Bookmark, true).Render(ctx)
	if !strings.Contains(togHTML, `aria-pressed="true"`) {
		t.Fatalf("toggle button missing aria-pressed: %s", togHTML)
	}

	// Verify key widgets render non-empty markup
	nodes := []core.Node{
		forms.PasswordInput(forms.InputProps{ID: "pw"}),
		forms.OTPInput("otp", "otp", 6),
		forms.Rating("r", 3, 5),
		navigation.Tabs("t1", navigation.TabsPill, []navigation.TabItem{{ID: "a", Label: "A", Content: core.Text("Hello")}}),
		overlays.Modal(overlays.ModalProps{ID: "m1", Title: "Title", Body: core.Text("Body")}),
		data.CalendarMonth(2026, 12, 2, 31, 22),
		composite.ThemeSwatchGrid(theme.DefaultManager, "dracula"),
		composite.LanguageSelector(i18n.DefaultCatalog, "pills"),
	}
	for i, n := range nodes {
		if rendered := n.Render(ctx); rendered == "" {
			t.Errorf("widget %d rendered empty string", i)
		}
	}

	// Verify Web Renderer query param switching
	r := web.New()
	req := httptest.NewRequest("GET", "/?theme=nord&lang=mr&digits=1", nil)
	w := httptest.NewRecorder()
	h := r.Handler(func(_ *core.RenderContext) string { return "Test" }, func(rc *core.RenderContext) core.Node {
		return buttons.Primary("", buttons.WithLabelKey("action.save"))
	})
	h(w, req)
	resp := w.Body.String()
	if !strings.Contains(resp, `lang="mr"`) || !strings.Contains(resp, `data-theme="nord"`) || !strings.Contains(resp, "जतन करा") {
		t.Fatalf("SSR response missing expected theme/lang/translation attributes")
	}

	// Verify inner inputs suppress global :focus-visible outline/shadow so icons aren't overlapped
	if !strings.Contains(assets.BaseCSS, ".ui-input:focus, .ui-input:focus-visible { outline: none; box-shadow: none; }") {
		t.Fatalf("missing focus-visible reset on .ui-input")
	}
	if !strings.Contains(assets.BaseCSS, ".ui-stepper-field:focus, .ui-stepper-field:focus-visible { outline: none; box-shadow: none; }") {
		t.Fatalf("missing focus-visible reset on .ui-stepper-field")
	}

	// Verify PasswordInput honors Size, Invalid, Disabled
	pwHTML := forms.PasswordInput(forms.InputProps{ID: "pw-err", Size: core.SizeLG, Invalid: true, Disabled: true}).Render(ctx)
	if !strings.Contains(pwHTML, "ui-input-lg") || !strings.Contains(pwHTML, "is-invalid") || !strings.Contains(pwHTML, "is-disabled") || !strings.Contains(pwHTML, `aria-invalid="true"`) {
		t.Fatalf("PasswordInput did not propagate Size/Invalid/Disabled: %s", pwHTML)
	}
}
