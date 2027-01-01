// Package printkit provides a reusable, zero-dependency HTML print preview &
// headless Chrome/Edge PDF export engine suitable for bilingual (English + Indic)
// business reports, invoices, ledgers, statements, and consent letters.
package printkit

import (
	"bytes"
	"context"
	"fmt"
	"html"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

// OrgHeader carries reusable letterhead metadata rendered on print documents.
type OrgHeader struct {
	NameEN      string
	NameMR      string
	Tagline     string
	Phone       string
	RegNo       string
	Address     string
	LogoURI     string // optional data:image/... URI (renders cleanly offline in PDF!)
	EmblemURI   string
	PrintedBy   string
	Lang        string // "en" | "mr"
	FooterNote  string // defaults to "<NameEN> — Confidential Record"
	AccentColor string // defaults to "#0f766e"
}

// DocumentOptions configures a printable HTML/PDF document.
type DocumentOptions struct {
	Title          string
	PageSize       string // "A4" (default), "A5", "Letter"
	Orientation    string // "portrait" (default), "landscape"
	Margin         string // defaults to "12mm"
	BodyHTML       string
	Org            OrgHeader
	ShowPreviewBar bool
	RawQuery       string // query string without leading "?" for lang/pdf toolbar links
	BasePath       string // defaults to "/print"
	ExtraCSS       string
}

// RenderHTML wraps any report body HTML inside a standalone print-ready A4/A5/Letter
// document with optional sticky preview toolbar (Language switch, Print, Export PDF, Close Esc).
func RenderHTML(opts DocumentOptions) string {
	pageSize := opts.PageSize
	if pageSize == "" {
		pageSize = "A4"
	}
	orientation := opts.Orientation
	if orientation == "" {
		orientation = "portrait"
	}
	margin := opts.Margin
	if margin == "" {
		margin = "12mm"
	}
	basePath := opts.BasePath
	if basePath == "" {
		basePath = "/print"
	}
	accent := opts.Org.AccentColor
	if accent == "" {
		accent = "#0f766e"
	}
	lang := opts.Org.Lang
	if lang != "mr" {
		lang = "en"
	}
	footerNote := opts.Org.FooterNote
	if footerNote == "" {
		footerNote = opts.Org.NameEN + " — Confidential Financial Record"
	}

	toolbar := ""
	if opts.ShowPreviewBar {
		pdfHref := basePath + "?" + ReplaceQueryParam(opts.RawQuery, "format", "pdf")
		enHref := basePath + "?" + ReplaceQueryParam(ReplaceQueryParam(opts.RawQuery, "lang", "en"), "format", "preview")
		mrHref := basePath + "?" + ReplaceQueryParam(ReplaceQueryParam(opts.RawQuery, "lang", "mr"), "format", "preview")
		toolbar = fmt.Sprintf(`
<div class="no-print toolbar">
  <div class="tb-title">%s</div>
  <div class="tb-actions">
    <a class="tb-btn" href="%s">English</a>
    <a class="tb-btn" href="%s">मराठी</a>
    <button class="tb-btn primary" type="button" onclick="window.print()">Print</button>
    <a class="tb-btn success" href="%s">Export PDF</a>
    <button class="tb-btn close" type="button" onclick="closePrintTab()">Close (Esc)</button>
  </div>
</div>`, html.EscapeString(opts.Title), html.EscapeString(enHref), html.EscapeString(mrHref), html.EscapeString(pdfHref))
	}

	nowStr := time.Now().Format("02 Jan 2006 03:04 PM")
	return fmt.Sprintf(`<!DOCTYPE html>
<html lang="%s">
<head>
<meta charset="utf-8">
<title>%s</title>
<link href="https://fonts.googleapis.com/css2?family=Inter:wght@400;600;700;800&family=Noto+Sans+Devanagari:wght@400;600;700;800&display=swap" rel="stylesheet">
<style>
  @page { size: %s %s; margin: %s; }
  * { box-sizing: border-box; }
  body { margin: 0; font-family: 'Inter', 'Noto Sans Devanagari', sans-serif; color: #0f172a; background: %s; font-size: 11.5px; line-height: 1.45; }
  .toolbar { position: sticky; top: 0; z-index: 20; display: flex; justify-content: space-between; align-items: center; gap: 12px; padding: 10px 18px; background: #0f172a; color: #fff; }
  .tb-title { font-weight: 700; font-size: 14px; }
  .tb-actions { display: flex; gap: 8px; flex-wrap: wrap; }
  .tb-btn { padding: 6px 12px; border-radius: 6px; border: 1px solid #475569; background: #1e293b; color: #fff; text-decoration: none; font-size: 12px; font-weight: 600; cursor: pointer; }
  .tb-btn.primary { background: %s; border-color: %s; }
  .tb-btn.success { background: #15803d; border-color: #15803d; }
  .tb-btn.close { background: #b91c1c; border-color: #b91c1c; }
  .sheet { max-width: %s; margin: %s; background: #fff; padding: %s; box-shadow: %s; }
  .lh { display: flex; justify-content: space-between; align-items: center; border-bottom: 2.5px solid %s; padding-bottom: 8px; margin-bottom: 12px; gap: 12px; }
  .lh-left { display: flex; align-items: center; gap: 12px; }
  .lh-logo { max-height: 52px; max-width: 140px; object-fit: contain; }
  .lh-emblem { width: 46px; height: 46px; border-radius: 999px; object-fit: cover; border: 1px solid #cbd5e1; }
  .lh-name { font-size: 19px; font-weight: 800; color: %s; margin: 0; }
  .lh-sub { font-size: 10.5px; color: #475569; }
  .lh-right { text-align: right; font-size: 10.5px; color: #334155; }
  .report-title { background: #f0fdfa; border: 1px solid #99f6e4; color: %s; padding: 6px 10px; font-weight: 800; font-size: 13.5px; text-transform: uppercase; letter-spacing: 0.3px; margin-bottom: 10px; display: flex; justify-content: space-between; }
  table { width: 100%%; border-collapse: collapse; margin-top: 6px; font-size: 10.8px; }
  th, td { border: 1px solid #cbd5e1; padding: 4px 6px; vertical-align: middle; }
  th { background: #f1f5f9; font-weight: 700; color: #0f172a; }
  thead { display: table-header-group; }
  tr { page-break-inside: avoid; }
  .num { text-align: right; font-variant-numeric: tabular-nums; white-space: nowrap; }
  .ctr { text-align: center; }
  .pos { color: #15803d; font-weight: 700; }
  .neg { color: #b91c1c; font-weight: 700; }
  .sum-row { background: #fef9c3 !important; font-weight: 800; }
  .meta-grid { display: grid; grid-template-columns: repeat(2, minmax(0,1fr)); gap: 6px 16px; margin-bottom: 10px; padding: 8px 10px; border: 1px solid #cbd5e1; border-radius: 6px; background: #f8fafc; font-size: 11px; }
  .meta-grid-4 { display: grid; grid-template-columns: repeat(4, minmax(0,1fr)); gap: 8px; margin-bottom: 10px; }
  .kpi { border: 1px solid #cbd5e1; border-radius: 6px; padding: 6px 8px; background: #fff; }
  .kpi-l { font-size: 9.5px; color: #64748b; text-transform: uppercase; }
  .kpi-v { font-size: 14px; font-weight: 800; color: #0f172a; margin-top: 2px; }
  .badge { display: inline-block; padding: 1px 6px; border-radius: 999px; font-size: 9.5px; font-weight: 700; }
  .b-ok { background: #dcfce7; color: #166534; }
  .b-warn { background: #fef3c7; color: #92400e; }
  .b-err { background: #fee2e2; color: #991b1b; }
  .b-info { background: #e0f2fe; color: #075985; }
  .page-break { page-break-before: always; break-before: page; }
  .sig-row { display: flex; justify-content: space-between; align-items: flex-end; margin-top: 24px; padding-top: 8px; }
  .sig-box { min-width: 180px; border-top: 1px solid #334155; padding-top: 4px; text-align: center; font-weight: 700; font-size: 11px; }
  .sig-img { max-height: 46px; max-width: 160px; display: block; margin: 0 auto 2px; }
  .photo-box { width: 76px; height: 96px; border: 1px solid #94a3b8; object-fit: cover; border-radius: 4px; }
  .terms-list { padding-left: 0; list-style: none; margin: 8px 0; }
  .terms-list li { margin-bottom: 6px; font-size: 11.2px; line-height: 1.55; }
  .slab-tbl th { background: #fef08a; color: #0f172a; }
  .footer { margin-top: 14px; padding-top: 6px; border-top: 1px dashed #94a3b8; display: flex; justify-content: space-between; font-size: 9.5px; color: #64748b; }
  @media print {
    body { background: #fff; }
    .no-print { display: none !important; }
    .sheet { max-width: none; margin: 0; padding: 0; box-shadow: none; }
  }
  %s
</style>
</head>
<body>
%s
<div class="sheet">
%s
<div class="footer">
  <span>%s</span>
  <span>Printed: %s • By: %s</span>
</div>
</div>
<script>
function closePrintTab() {
  window.close();
  setTimeout(function() {
    if (!window.closed && window.history.length > 1) {
      window.history.back();
    }
  }, 120);
}
document.addEventListener('keydown', function(e) {
  if (e.key === 'Escape' || e.keyCode === 27) {
    e.preventDefault();
    closePrintTab();
  }
});
</script>
</body>
</html>`,
		lang, html.EscapeString(opts.Title),
		pageSize, orientation, margin,
		ifStr(opts.ShowPreviewBar, "#e2e8f0", "#fff"),
		accent, accent,
		ifStr(orientation == "landscape", "1120px", "820px"),
		ifStr(opts.ShowPreviewBar, "16px auto", "0"),
		ifStr(opts.ShowPreviewBar, "22px 26px", "0"),
		ifStr(opts.ShowPreviewBar, "0 8px 30px rgba(15,23,42,0.12)", "none"),
		accent, accent, accent,
		opts.ExtraCSS,
		toolbar, opts.BodyHTML,
		html.EscapeString(footerNote),
		nowStr, html.EscapeString(opts.Org.PrintedBy),
	)
}

// Letterhead renders the reusable organization brand header block.
func Letterhead(org OrgHeader) string {
	name := org.NameEN
	if org.Lang == "mr" && org.NameMR != "" {
		name = org.NameMR
	}
	logo := ""
	if org.LogoURI != "" {
		logo = fmt.Sprintf(`<img src="%s" class="lh-logo" alt="Logo">`, org.LogoURI)
	}
	if org.EmblemURI != "" {
		logo = fmt.Sprintf(`<img src="%s" class="lh-emblem" alt="Emblem">`, org.EmblemURI) + logo
	}
	return fmt.Sprintf(`
<div class="lh">
  <div class="lh-left">
    %s
    <div>
      <div class="lh-name">%s</div>
      <div class="lh-sub">%s</div>
    </div>
  </div>
  <div class="lh-right">
    <div><strong>%s</strong></div>
    <div>%s</div>
    <div>%s</div>
  </div>
</div>`, logo, html.EscapeString(name), html.EscapeString(org.Tagline),
		html.EscapeString(org.Phone), html.EscapeString(org.RegNo), html.EscapeString(org.Address))
}

// FindBrowser locates an installed Chromium/Chrome/Edge binary for headless PDF export.
func FindBrowser() string {
	var candidates []string
	if runtime.GOOS == "windows" {
		candidates = []string{
			`C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Microsoft\Edge\Application\msedge.exe`,
			`C:\Program Files\Google\Chrome\Application\chrome.exe`,
			`C:\Program Files (x86)\Google\Chrome\Application\chrome.exe`,
		}
	} else {
		candidates = []string{
			"chromium", "chromium-browser", "google-chrome", "google-chrome-stable", "microsoft-edge",
		}
	}
	for _, c := range candidates {
		if runtime.GOOS == "windows" {
			if _, err := os.Stat(c); err == nil {
				return c
			}
			continue
		}
		if p, err := exec.LookPath(c); err == nil {
			return p
		}
	}
	return ""
}

// RenderPDF converts a standalone HTML document string into PDF bytes via headless Chrome/Edge.
// Automatically retries both --headless=new and classic --headless with isolated temp profiles.
func RenderPDF(ctx context.Context, browserPath, htmlContent string) ([]byte, error) {
	if browserPath == "" {
		browserPath = FindBrowser()
	}
	if browserPath == "" {
		return nil, fmt.Errorf("no headless browser (Edge/Chrome/Chromium) found")
	}
	tmpDir, err := os.MkdirTemp("", "gouilib-pdf-*")
	if err != nil {
		return nil, err
	}
	defer func() { _ = os.RemoveAll(tmpDir) }()

	inHTML := filepath.Join(tmpDir, "doc.html")
	outPDF := filepath.Join(tmpDir, "doc.pdf")
	if err := os.WriteFile(inHTML, []byte(htmlContent), 0o600); err != nil {
		return nil, err
	}

	modes := []string{"--headless=new", "--headless"}
	var lastErr string
	for i, mode := range modes {
		profileDir := filepath.Join(tmpDir, fmt.Sprintf("profile-%d", i))
		_ = os.MkdirAll(profileDir, 0o700)
		_ = os.Remove(outPDF)
		pctx, cancel := context.WithTimeout(ctx, 45*time.Second)
		cmd := exec.CommandContext(pctx, browserPath,
			mode,
			"--disable-gpu",
			"--disable-dev-shm-usage",
			"--no-sandbox",
			"--disable-extensions",
			"--disable-background-networking",
			"--disable-sync",
			"--no-first-run",
			"--run-all-compositor-stages-before-draw",
			"--virtual-time-budget=4000",
			"--user-data-dir="+profileDir,
			"--no-pdf-header-footer",
			"--print-to-pdf="+outPDF,
			"file:///"+filepath.ToSlash(inHTML),
		)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		runErr := cmd.Run()
		cancel()
		for retry := 0; retry < 5; retry++ {
			if data, readErr := os.ReadFile(outPDF); readErr == nil && len(data) > 0 {
				return data, nil
			}
			time.Sleep(150 * time.Millisecond)
		}
		if runErr != nil {
			lastErr = fmt.Sprintf("%s: %v %s", mode, runErr, strings.TrimSpace(stderr.String()))
		} else {
			lastErr = fmt.Sprintf("%s exited without output %s", mode, strings.TrimSpace(stderr.String()))
		}
	}
	return nil, fmt.Errorf("PDF file not created (%s)", lastErr)
}

// ServeDocument writes either an interactive HTML preview or a downloadable PDF attachment
// depending on ?format=pdf. Falls back gracefully with HTTP 503 if headless PDF is unavailable.
func ServeDocument(w http.ResponseWriter, r *http.Request, opts DocumentOptions, pdfFilename, browserPath string) {
	if strings.EqualFold(r.URL.Query().Get("format"), "pdf") {
		opts.ShowPreviewBar = false
		doc := RenderHTML(opts)
		pdfBytes, err := RenderPDF(r.Context(), browserPath, doc)
		if err != nil {
			http.Error(w, fmt.Sprintf("PDF export unavailable (%v). Use browser Print preview instead.", err), http.StatusServiceUnavailable)
			return
		}
		if pdfFilename == "" {
			pdfFilename = "report.pdf"
		}
		w.Header().Set("Content-Type", "application/pdf")
		w.Header().Set("Content-Disposition", `attachment; filename="`+strings.ReplaceAll(pdfFilename, `"`, "")+`"`)
		_, _ = w.Write(pdfBytes)
		return
	}
	opts.ShowPreviewBar = true
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write([]byte(RenderHTML(opts)))
}

// Esc escapes HTML safely.
func Esc(s string) string { return html.EscapeString(s) }

// ReplaceQueryParam replaces or appends a query string parameter cleanly.
func ReplaceQueryParam(q, key, val string) string {
	q = strings.TrimPrefix(q, "?")
	var out []string
	prefix := key + "="
	found := false
	for _, part := range strings.Split(q, "&") {
		if part == "" {
			continue
		}
		if strings.HasPrefix(part, prefix) {
			if !found {
				out = append(out, prefix+val)
				found = true
			}
			continue
		}
		out = append(out, part)
	}
	if !found {
		out = append(out, prefix+val)
	}
	return strings.Join(out, "&")
}

func ifStr(cond bool, a, b string) string {
	if cond {
		return a
	}
	return b
}
