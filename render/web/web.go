package web

import (
	"fmt"
	"html"
	"net/http"
	"strings"

	"github.com/narayane88/GoUILib/v4/assets"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/theme"
)

// Options configures the GoUILib Web renderer.
type Options struct {
	Themes       *theme.Manager
	Catalog      *i18n.Catalog
	GoogleFonts  bool                            // opt-in CDN link for Noto Sans Devanagari + Inter
	FontCSS      string                          // self-hosted @font-face CSS (offline Inter + Noto Sans Devanagari)
	CustomCSS    string                          // optional extra CSS appended after BaseCSS
	CustomJS     string                          // optional extra JS appended after BaseJS
	FaviconSVG   string                          // optional inline SVG favicon markup
	CSPNonce     string                          // optional default CSP nonce applied to inline <style> and <script> tags
	StaticCSSURL string                          // external immutable CSS URL (pairs with assets.WriteStaticDir)
	StaticJSURL  string                          // external immutable JS URL (pairs with assets.WriteStaticDir)
	StaticCSSSRI string                          // optional integrity="sha384-..." for StaticCSSURL
	StaticJSSRI  string                          // optional integrity="sha384-..." for StaticJSURL
	OnlyThemes   []string                        // emit CSS only for curated theme IDs in production
	CSRFTokenFn  func(req *http.Request) string  // optional CSRF token injected via <meta name="csrf-token">
	OnError      func(req *http.Request, err error) // optional structured error/logging hook (e.g. log/slog)
}

// Renderer implements core.Renderer for Web HTTP/SSR apps.
type Renderer struct {
	opts Options
}

// New creates a new Web Renderer with default theme manager and i18n catalog.
func New(opts ...Options) *Renderer {
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	if o.Themes == nil {
		o.Themes = theme.DefaultManager
	}
	if o.Catalog == nil {
		o.Catalog = i18n.DefaultCatalog
	}
	return &Renderer{opts: o}
}

// Name satisfies core.Renderer.
func (r *Renderer) Name() string { return "web" }

// ContextFromRequest builds a RenderContext honoring ?theme=, ?lang=, ?digits=, ?density= query params
// and falling back to persistent cookies (gouilib_theme, gouilib_lang, gouilib_digits, gouilib_density).
func (r *Renderer) ContextFromRequest(req *http.Request) *core.RenderContext {
	themeID := r.opts.Themes.Default().ID
	locale := "en"
	devDigits := false
	density := ""

	if req != nil {
		if c, err := req.Cookie("gouilib_theme"); err == nil && c.Value != "" {
			if c.Value == "auto" {
				themeID = "auto"
			} else {
				themeID = r.opts.Themes.Resolve(c.Value).ID
			}
		}
		if q := req.URL.Query().Get("theme"); q != "" {
			if q == "auto" {
				themeID = "auto"
			} else {
				themeID = r.opts.Themes.Resolve(q).ID
			}
		}
		if c, err := req.Cookie("gouilib_lang"); err == nil && c.Value != "" {
			locale = r.opts.Catalog.Normalize(c.Value)
		}
		if q := req.URL.Query().Get("lang"); q != "" {
			locale = r.opts.Catalog.Normalize(q)
		}
		if c, err := req.Cookie("gouilib_digits"); err == nil {
			devDigits = c.Value == "1"
		}
		if q := req.URL.Query().Get("digits"); q != "" {
			devDigits = q == "1"
		}
		if c, err := req.Cookie("gouilib_density"); err == nil && isValidDensity(c.Value) {
			density = c.Value
		}
		if q := req.URL.Query().Get("density"); isValidDensity(q) {
			density = q
		}
	}
	ctx := core.NewRenderContext()
	ctx.ThemeID = themeID
	ctx.Density = density
	ctx.CSPNonce = r.opts.CSPNonce
	r.opts.Catalog.ConfigureContext(ctx, locale, devDigits)
	return ctx
}

func isValidDensity(d string) bool {
	return d == "compact" || d == "comfortable" || d == "spacious"
}

// RenderPage wraps body inside a complete HTML5 document with active theme tokens,
// lang attribute (for Devanagari/Marathi OpenType glyph selection), theme-color meta,
// optional CSP nonce, SR live region, CSS, and JS.
func (r *Renderer) RenderPage(ctx *core.RenderContext, title string, body core.Node) (string, error) {
	density := ""
	if ctx != nil && isValidDensity(ctx.Density) {
		density = ctx.Density
	}
	return r.renderPageInternal(ctx, title, body, density, "")
}

func (r *Renderer) renderPageInternal(ctx *core.RenderContext, title string, body core.Node, density, csrfToken string) (string, error) {
	if ctx == nil {
		ctx = core.NewRenderContext()
		r.opts.Catalog.ConfigureContext(ctx, "en", false)
	}
	rawTheme := ctx.Theme()
	isAutoTheme := rawTheme == "auto"
	activeTheme := r.opts.Themes.Resolve(rawTheme)
	dataTheme := activeTheme.ID
	dataPolarity := string(activeTheme.Polarity)
	themeModeAttr := ""
	if isAutoTheme {
		dataTheme = r.opts.Themes.Resolve("light").ID
		dataPolarity = "light"
		themeModeAttr = ` data-theme-mode="auto"`
	}
	lang := r.opts.Catalog.Normalize(ctx.Lang())
	dir := ctx.Dir
	if dir == "" {
		dir = "ltr"
	}
	densityAttr := ""
	if isValidDensity(density) {
		densityAttr = fmt.Sprintf(` data-density="%s"`, html.EscapeString(density))
	}
	nonce := ctx.CSPNonce
	if nonce == "" {
		nonce = r.opts.CSPNonce
	}
	nonceAttr := ""
	if nonce != "" {
		nonceAttr = fmt.Sprintf(` nonce="%s"`, html.EscapeString(nonce))
	}
	themeColor := activeTheme.Colors.BgSurface
	if isAutoTheme {
		themeColor = r.opts.Themes.Resolve("light").Colors.BgSurface
	}

	var head strings.Builder
	if r.opts.GoogleFonts {
		head.WriteString(`<link rel="preconnect" href="https://fonts.googleapis.com">` + "\n")
		head.WriteString(`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>` + "\n")
		head.WriteString(`<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&family=Noto+Sans+Devanagari:wght@400;500;600;700;800&display=swap" rel="stylesheet">` + "\n")
	}

	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n")
	fmt.Fprintf(&b, `<html lang="%s" dir="%s" data-theme="%s" data-theme-polarity="%s"%s%s>`+"\n",
		html.EscapeString(lang), html.EscapeString(dir), html.EscapeString(dataTheme), html.EscapeString(dataPolarity), themeModeAttr, densityAttr)
	b.WriteString("<head>\n")
	b.WriteString(`<meta charset="utf-8">` + "\n")
	b.WriteString(`<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover, interactive-widget=resizes-content">` + "\n")
	fmt.Fprintf(&b, `<meta name="theme-color" content="%s">`+"\n", html.EscapeString(themeColor))
	if csrfToken != "" {
		fmt.Fprintf(&b, `<meta name="csrf-token" content="%s">`+"\n", html.EscapeString(csrfToken))
	}
	fmt.Fprintf(&b, "<title>%s</title>\n", html.EscapeString(title))
	if r.opts.FaviconSVG != "" {
		fmt.Fprintf(&b, `<link rel="icon" type="image/svg+xml" href="data:image/svg+xml,%s">`+"\n",
			strings.ReplaceAll(r.opts.FaviconSVG, `"`, `'`))
	}
	b.WriteString(head.String())
	digitsMode := "ascii"
	if ctx.DevanagariDigits {
		digitsMode = "devanagari"
	}
	themeCSS := r.opts.Themes.EmitSubsetCSS(r.opts.OnlyThemes)
	if r.opts.StaticCSSURL != "" {
		sri := ""
		if r.opts.StaticCSSSRI != "" {
			sri = fmt.Sprintf(` integrity="%s" crossorigin="anonymous"`, html.EscapeString(r.opts.StaticCSSSRI))
		}
		fmt.Fprintf(&b, `<link rel="stylesheet" href="%s"%s>`+"\n", html.EscapeString(core.SafeURL(r.opts.StaticCSSURL)), sri)
		fmt.Fprintf(&b, "<style%s>\n", nonceAttr)
		fmt.Fprintf(&b, "/* GoUILib · v4.0.0 · theme=%s · genre=%s · posture=%s · surface=%s · lang=%s · digits=%s */\n",
			activeTheme.ID, activeTheme.Genre, activeTheme.Posture, activeTheme.Surface, lang, digitsMode)
		b.WriteString(themeCSS)
		if r.opts.FontCSS != "" {
			b.WriteString("\n")
			b.WriteString(r.opts.FontCSS)
		}
		if r.opts.CustomCSS != "" {
			b.WriteString("\n")
			b.WriteString(r.opts.CustomCSS)
		}
		b.WriteString("\n</style>\n</head>\n<body>\n")
	} else {
		fmt.Fprintf(&b, "<style%s>\n", nonceAttr)
		fmt.Fprintf(&b, "/* GoUILib · v4.0.0 · theme=%s · genre=%s · posture=%s · surface=%s · lang=%s · digits=%s */\n",
			activeTheme.ID, activeTheme.Genre, activeTheme.Posture, activeTheme.Surface, lang, digitsMode)
		b.WriteString(themeCSS)
		if r.opts.FontCSS != "" {
			b.WriteString("\n")
			b.WriteString(r.opts.FontCSS)
		}
		b.WriteString("\n")
		b.WriteString(assets.BaseCSS)
		if r.opts.CustomCSS != "" {
			b.WriteString("\n")
			b.WriteString(r.opts.CustomCSS)
		}
		b.WriteString("\n</style>\n</head>\n<body>\n")
	}
	b.WriteString(`<div id="ui-sr-announcer" class="ui-sr-only" aria-live="polite" aria-atomic="true"></div>` + "\n")
	if body != nil {
		b.WriteString(body.Render(ctx))
	}
	if r.opts.StaticJSURL != "" {
		sri := ""
		if r.opts.StaticJSSRI != "" {
			sri = fmt.Sprintf(` integrity="%s" crossorigin="anonymous"`, html.EscapeString(r.opts.StaticJSSRI))
		}
		fmt.Fprintf(&b, "\n<script src=\"%s\" defer%s%s></script>", html.EscapeString(core.SafeURL(r.opts.StaticJSURL)), sri, nonceAttr)
		if r.opts.CustomJS != "" {
			fmt.Fprintf(&b, "\n<script%s>\n%s\n</script>", nonceAttr, r.opts.CustomJS)
		}
		b.WriteString("\n</body>\n</html>\n")
	} else {
		fmt.Fprintf(&b, "\n<script%s>\n", nonceAttr)
		b.WriteString(assets.BaseJS)
		if r.opts.CustomJS != "" {
			b.WriteString("\n")
			b.WriteString(r.opts.CustomJS)
		}
		b.WriteString("\n</script>\n</body>\n</html>\n")
	}
	return b.String(), nil
}

// Handler adapts a page-building function into a standard http.HandlerFunc.
func (r *Renderer) Handler(title func(ctx *core.RenderContext) string, page func(ctx *core.RenderContext) core.Node) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := r.ContextFromRequest(req)
		density := ""
		if c, err := req.Cookie("gouilib_density"); err == nil && isValidDensity(c.Value) {
			density = c.Value
		}
		if q := req.URL.Query().Get("density"); isValidDensity(q) {
			density = q
			http.SetCookie(w, &http.Cookie{Name: "gouilib_density", Value: density, Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
		}
		if q := req.URL.Query().Get("theme"); q != "" {
			http.SetCookie(w, &http.Cookie{Name: "gouilib_theme", Value: ctx.Theme(), Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
		}
		if q := req.URL.Query().Get("lang"); q != "" {
			http.SetCookie(w, &http.Cookie{Name: "gouilib_lang", Value: ctx.Lang(), Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
		}
		if q := req.URL.Query().Get("digits"); q != "" {
			v := "0"
			if ctx.DevanagariDigits {
				v = "1"
			}
			http.SetCookie(w, &http.Cookie{Name: "gouilib_digits", Value: v, Path: "/", MaxAge: 31536000, SameSite: http.SameSiteLaxMode})
		}
		t := "GoUILib"
		if title != nil {
			t = title(ctx)
		}
		var body core.Node
		if page != nil {
			body = page(ctx)
		}
		csrf := ""
		if r.opts.CSRFTokenFn != nil {
			csrf = r.opts.CSRFTokenFn(req)
		}
		doc, err := r.renderPageInternal(ctx, t, body, density, csrf)
		if err != nil {
			if r.opts.OnError != nil {
				r.opts.OnError(req, err)
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(doc))
	}
}
