package web

import (
	"fmt"
	"html"
	"net/http"
	"strings"

	"github.com/narayane88/GoUILib/assets"
	"github.com/narayane88/GoUILib/core"
	"github.com/narayane88/GoUILib/i18n"
	"github.com/narayane88/GoUILib/theme"
)

// Options configures the GoUILib Web renderer.
type Options struct {
	Themes      *theme.Manager
	Catalog     *i18n.Catalog
	GoogleFonts bool   // opt-in CDN link for Noto Sans Devanagari + Inter
	CustomCSS   string // optional extra CSS appended after BaseCSS (e.g. @font-face rules)
	CustomJS    string // optional extra JS appended after BaseJS
	FaviconSVG  string // optional inline SVG favicon markup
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

// ContextFromRequest builds a RenderContext honoring ?theme=, ?lang=, ?digits= query params
// and falling back to persistent cookies (gouilib_theme, gouilib_lang, gouilib_digits).
func (r *Renderer) ContextFromRequest(req *http.Request) *core.RenderContext {
	themeID := r.opts.Themes.Default().ID
	locale := "en"
	devDigits := false

	if req != nil {
		if c, err := req.Cookie("gouilib_theme"); err == nil && c.Value != "" {
			themeID = r.opts.Themes.Resolve(c.Value).ID
		}
		if q := req.URL.Query().Get("theme"); q != "" {
			themeID = r.opts.Themes.Resolve(q).ID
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
	}
	ctx := core.NewRenderContext()
	ctx.ThemeID = themeID
	r.opts.Catalog.ConfigureContext(ctx, locale, devDigits)
	return ctx
}

// RenderPage wraps body inside a complete HTML5 document with active theme tokens,
// lang attribute (for Devanagari/Marathi OpenType glyph selection), CSS, and JS.
func (r *Renderer) RenderPage(ctx *core.RenderContext, title string, body core.Node) (string, error) {
	if ctx == nil {
		ctx = core.NewRenderContext()
		r.opts.Catalog.ConfigureContext(ctx, "en", false)
	}
	activeTheme := r.opts.Themes.Resolve(ctx.Theme())
	lang := r.opts.Catalog.Normalize(ctx.Lang())
	dir := ctx.Dir
	if dir == "" {
		dir = "ltr"
	}

	var head strings.Builder
	if r.opts.GoogleFonts {
		head.WriteString(`<link rel="preconnect" href="https://fonts.googleapis.com">` + "\n")
		head.WriteString(`<link rel="preconnect" href="https://fonts.gstatic.com" crossorigin>` + "\n")
		head.WriteString(`<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;500;600;700;800&family=Noto+Sans+Devanagari:wght@400;500;600;700;800&display=swap" rel="stylesheet">` + "\n")
	}

	var b strings.Builder
	b.WriteString("<!DOCTYPE html>\n")
	fmt.Fprintf(&b, `<html lang="%s" dir="%s" data-theme="%s" data-theme-polarity="%s">`+"\n",
		html.EscapeString(lang), html.EscapeString(dir), html.EscapeString(activeTheme.ID), html.EscapeString(string(activeTheme.Polarity)))
	b.WriteString("<head>\n")
	b.WriteString(`<meta charset="utf-8">` + "\n")
	b.WriteString(`<meta name="viewport" content="width=device-width, initial-scale=1, viewport-fit=cover, interactive-widget=resizes-content">` + "\n")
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
	b.WriteString("<style>\n")
	fmt.Fprintf(&b, "/* GoUILib · v2.0.0 · theme=%s · genre=%s · posture=%s · surface=%s · lang=%s · digits=%s */\n",
		activeTheme.ID, activeTheme.Genre, activeTheme.Posture, activeTheme.Surface, lang, digitsMode)
	b.WriteString(r.opts.Themes.EmitAllCSS())
	b.WriteString("\n")
	b.WriteString(assets.BaseCSS)
	if r.opts.CustomCSS != "" {
		b.WriteString("\n")
		b.WriteString(r.opts.CustomCSS)
	}
	b.WriteString("\n</style>\n</head>\n<body>\n")
	if body != nil {
		b.WriteString(body.Render(ctx))
	}
	b.WriteString("\n<script>\n")
	b.WriteString(assets.BaseJS)
	if r.opts.CustomJS != "" {
		b.WriteString("\n")
		b.WriteString(r.opts.CustomJS)
	}
	b.WriteString("\n</script>\n</body>\n</html>\n")
	return b.String(), nil
}

// Handler adapts a page-building function into a standard http.HandlerFunc.
func (r *Renderer) Handler(title func(ctx *core.RenderContext) string, page func(ctx *core.RenderContext) core.Node) http.HandlerFunc {
	return func(w http.ResponseWriter, req *http.Request) {
		ctx := r.ContextFromRequest(req)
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
		doc, err := r.RenderPage(ctx, t, body)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = w.Write([]byte(doc))
	}
}
