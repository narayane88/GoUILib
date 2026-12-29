package audit

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/theme"
)

// Tier classifies how strictly an audit gate binds.
type Tier string

const (
	TierFloor  Tier = "FAIL"   // Must never ship failing (security, a11y, contrast, Devanagari lang)
	TierReflex Tier = "REFLEX" // Design hygiene warning / AI-slop tell
	TierNote   Tier = "NOTE"   // Informational check
)

// Finding describes one triggered quality gate rule.
type Finding struct {
	Gate    string
	Tier    Tier
	Message string
	Hint    string
}

// Report aggregates all findings from an audit run.
type Report struct {
	Target      string
	FailCount   int
	ReflexCount int
	NoteCount   int
	Findings    []Finding
}

// Pass returns true when zero Floor (FAIL) findings were recorded.
func (r *Report) Pass() bool {
	return r.FailCount == 0
}

func (r *Report) add(gate string, tier Tier, msg, hint string) {
	r.Findings = append(r.Findings, Finding{Gate: gate, Tier: tier, Message: msg, Hint: hint})
	switch tier {
	case TierFloor:
		r.FailCount++
	case TierReflex:
		r.ReflexCount++
	default:
		r.NoteCount++
	}
}

// FormatText returns a concise human/CI-readable summary of the audit report.
func (r *Report) FormatText() string {
	var b strings.Builder
	status := "PASS"
	if !r.Pass() {
		status = "FAIL"
	}
	fmt.Fprintf(&b, "GoUILib Audit [%s] — %s (%d FAIL, %d REFLEX, %d NOTE)\n",
		status, r.Target, r.FailCount, r.ReflexCount, r.NoteCount)
	for _, f := range r.Findings {
		fmt.Fprintf(&b, "  [%s] %s: %s", f.Tier, f.Gate, f.Message)
		if f.Hint != "" {
			fmt.Fprintf(&b, " — %s", f.Hint)
		}
		b.WriteByte('\n')
	}
	return b.String()
}

var (
	reHTMLTag    = regexp.MustCompile(`(?i)<html\b[^>]*>`)
	reLangAttr   = regexp.MustCompile(`(?i)\blang="[^"]+"`)
	reScriptOpen = regexp.MustCompile(`(?i)<script\b[^>]*>`)
	reJSURL      = regexp.MustCompile(`(?i)(href|src)="\s*javascript:`)
	reIconBtn    = regexp.MustCompile(`(?is)<button\b[^>]*class="[^"]*\bui-btn-icon\b[^"]*"[^>]*>`)
	reToggleBtn  = regexp.MustCompile(`(?is)<button\b[^>]*data-ui-toggle="true"[^>]*>`)
	reAriaLabel  = regexp.MustCompile(`(?i)\baria-label="[^"]+"`)
	reAriaPress  = regexp.MustCompile(`(?i)\baria-pressed="(true|false)"`)
	reImgTag     = regexp.MustCompile(`(?i)<img\b[^>]*>`)
	reAltAttr    = regexp.MustCompile(`(?i)\balt="`)
	reIDAttr     = regexp.MustCompile(`\sid="([^"]+)"`)
	reDataTheme  = regexp.MustCompile(`\bdata-theme="([^"]+)"`)
	reSwatchSpan = regexp.MustCompile(`(?is)<span\b[^>]*class="[^"]*\bui-(?:imenu|theme)-swatch\b[^"]*"[^>]*aria-hidden="true"[^>]*>.*?</span>\s*</span>|<span\b[^>]*aria-hidden="true"[^>]*class="[^"]*\bui-(?:imenu|theme)-swatch\b[^"]*"[^>]*>.*?</span>\s*</span>`)
	reAriaSwatch = regexp.MustCompile(`(?is)<span\b[^>]*aria-hidden="true"[^>]*style="[^"]*(?:background(?:-color)?|color)\s*:\s*#[0-9a-f]{3,8}[^"]*"[^>]*>`)
	reInlineHex  = regexp.MustCompile(`(?i)style="[^"]*(?:background(?:-color)?|color)\s*:\s*#[0-9a-f]{3,8}`)
	reGradient   = regexp.MustCompile(`\bui-btn-gradient\b`)
	reAllCaps    = regexp.MustCompile(`(?i)text-transform\s*:\s*uppercase`)
	reStamp      = regexp.MustCompile(`(?s)/\*\s*GoUILib\s*·`)
	reViewport   = regexp.MustCompile(`(?i)<meta\b[^>]*name="viewport"[^>]*width=device-width[^>]*>`)
	reLargeWidth = regexp.MustCompile(`(?i)style="[^"]*(?:min-width|width)\s*:\s*([4-9]\d\d|\d{4,})px`)
	re100vh      = regexp.MustCompile(`(?i)style="[^"]*height\s*:\s*100vh\b`)
)

// CheckHTML runs Floor and Reflex quality checks on rendered HTML.
func CheckHTML(target, htmlDoc string) *Report {
	r := &Report{Target: target}

	// G01: Dangerous javascript: URLs
	if reJSURL.MatchString(htmlDoc) {
		r.add("G01", TierFloor, "found unsafe javascript: URL in href/src", "sanitize URLs with core.SafeURL")
	}

	// G02: Icon-only buttons must expose aria-label
	for _, m := range reIconBtn.FindAllString(htmlDoc, -1) {
		if !reAriaLabel.MatchString(m) {
			r.add("G02", TierFloor, "icon-only button missing aria-label", "pass a descriptive aria-label to buttons.Icon")
		}
	}

	// G03: Toggle buttons must expose aria-pressed
	for _, m := range reToggleBtn.FindAllString(htmlDoc, -1) {
		if !reAriaPress.MatchString(m) {
			r.add("G03", TierFloor, "toggle button missing aria-pressed", "use buttons.ToggleButton or set aria-pressed")
		}
	}

	// G05: Duplicate element IDs break labels, modals, and ARIA wiring
	seenIDs := make(map[string]int)
	for _, sub := range reIDAttr.FindAllStringSubmatch(htmlDoc, -1) {
		if len(sub) > 1 {
			seenIDs[sub[1]]++
		}
	}
	for id, cnt := range seenIDs {
		if cnt > 1 {
			r.add("G05", TierFloor, fmt.Sprintf("duplicate id %q appears %d times", id, cnt), "ensure unique IDs per rendered page")
		}
	}

	// G06: Full HTML documents must declare lang attribute for Devanagari shaping
	if hm := reHTMLTag.FindString(htmlDoc); hm != "" {
		if !reLangAttr.MatchString(hm) {
			r.add("G06", TierFloor, "<html> tag missing lang attribute", "set lang=\"en\", \"hi\", or \"mr\" for OpenType Devanagari shaping")
		}
		if !reStamp.MatchString(htmlDoc) {
			r.add("R06", TierNote, "page CSS missing GoUILib design stamp comment", "use render/web v2.0+ to emit the theme/locale decision stamp")
		}
		if !reViewport.MatchString(htmlDoc) {
			r.add("G08", TierFloor, "HTML document missing responsive <meta name=\"viewport\" content=\"width=device-width,...\">", "use render/web to emit responsive viewport metadata")
		}
	}

	// R07: Large fixed inline pixel widths risk horizontal overflow on phones
	if len(reLargeWidth.FindAllString(htmlDoc, -1)) > 0 {
		r.add("R07", TierReflex, "large fixed inline pixel width/min-width (>= 400px) detected", "use max-width, relative units, or layout.ResponsiveGrid")
	}

	// R08: Prefer 100dvh over 100vh for mobile virtual keyboard & browser-bar safety
	if len(re100vh.FindAllString(htmlDoc, -1)) > 0 {
		r.add("R08", TierReflex, "inline height: 100vh detected", "use 100dvh or var(--ui-vv-height, 100dvh) for mobile keyboard safety")
	}

	// G07: Images must carry alt attribute
	for _, img := range reImgTag.FindAllString(htmlDoc, -1) {
		if !reAltAttr.MatchString(img) {
			r.add("G07", TierFloor, "<img> element missing alt attribute", "add alt text (or alt=\"\" for decorative images)")
		}
	}

	// R01: Hardcoded inline hex colors bypass semantic theme tokens
	// (ignore theme swatch preview dots marked aria-hidden="true")
	cleanedForHex := reSwatchSpan.ReplaceAllString(htmlDoc, "")
	cleanedForHex = reAriaSwatch.ReplaceAllString(cleanedForHex, "")
	if len(reInlineHex.FindAllString(cleanedForHex, -1)) > 24 {
		r.add("R01", TierReflex, "many hardcoded inline hex colors detected", fmt.Sprintf("prefer semantic var(--ui-*) tokens so all %d themes switch cleanly", len(theme.DefaultManager.List())))
	}

	// R09: Warn when a data-theme attribute holds an unregistered theme ID (e.g. label passed to layout.Panel)
	for _, sub := range reDataTheme.FindAllStringSubmatch(htmlDoc, -1) {
		if len(sub) < 2 {
			continue
		}
		tid := strings.TrimSpace(sub[1])
		if tid == "" || tid == "auto" {
			continue
		}
		if _, ok := theme.DefaultManager.Get(tid); !ok {
			r.add("R09", TierReflex, fmt.Sprintf("unregistered data-theme=%q detected", tid), "use a registered theme ID (or use layout.Card / neutral container for titled panels)")
		}
	}

	// R03: Overuse of competing gradient hero buttons
	if gradCount := len(reGradient.FindAllString(htmlDoc, -1)); gradCount > 3 {
		r.add("R03", TierReflex, fmt.Sprintf("%d gradient buttons compete for emphasis", gradCount), "keep at most 1-2 high-emphasis gradient actions per view")
	}

	// R04: Tracked all-caps inline overuse
	if capsCount := len(reAllCaps.FindAllString(htmlDoc, -1)); capsCount > 4 {
		r.add("R04", TierReflex, fmt.Sprintf("%d uppercase inline transforms detected", capsCount), "prefer sentence-case labels (essential for Devanagari readability)")
	}

	// Note: count inline scripts
	if sc := len(reScriptOpen.FindAllString(htmlDoc, -1)); sc > 3 {
		r.add("N01", TierNote, fmt.Sprintf("%d <script> blocks in document", sc), "consider bundling progressive-enhancement JS into assets.BaseJS")
	}

	return r
}

// CheckThemeContrast runs G04 WCAG contrast checks across every registered theme.
func CheckThemeContrast(mgr *theme.Manager, r *Report) {
	if mgr == nil {
		mgr = theme.DefaultManager
	}
	for _, f := range mgr.AuditContrast() {
		if !f.Passed {
			r.add("G04", TierFloor,
				fmt.Sprintf("theme %q %s contrast %.2f:1 below target %.1f:1", f.ThemeID, f.Pair, f.Ratio, f.Target),
				"adjust foreground/background tokens to meet WCAG AA (AAA for high-contrast)")
		}
	}
}

// CheckI18nParity runs R05 key-parity checks across en, hi, and mr.
func CheckI18nParity(cat *i18n.Catalog, r *Report) {
	if cat == nil {
		cat = i18n.DefaultCatalog
	}
	en := cat.RawKeys("en")
	hi := cat.RawKeys("hi")
	mr := cat.RawKeys("mr")
	for k := range en {
		if _, ok := hi[k]; !ok {
			r.add("R05", TierFloor, fmt.Sprintf("locale \"hi\" missing translation key %q", k), "add to i18n.MessagesHI")
		}
		if _, ok := mr[k]; !ok {
			r.add("R05", TierFloor, fmt.Sprintf("locale \"mr\" missing translation key %q", k), "add to i18n.MessagesMR")
		}
	}
}

// FullAudit runs HTML checks plus theme contrast and i18n parity checks together.
func FullAudit(target, htmlDoc string, mgr *theme.Manager, cat *i18n.Catalog) *Report {
	r := CheckHTML(target, htmlDoc)
	CheckThemeContrast(mgr, r)
	CheckI18nParity(cat, r)
	return r
}

// CheckNode renders node with ctx and audits the output HTML.
func CheckNode(target string, ctx *core.RenderContext, node core.Node) *Report {
	if ctx == nil {
		ctx = core.NewRenderContext()
	}
	return CheckHTML(target, node.Render(ctx))
}
