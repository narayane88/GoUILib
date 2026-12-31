package main

import (
	"fmt"
	"html"
	"os"
	"path/filepath"
	"strings"

	"github.com/narayane88/GoUILib/v4/icons"
	"github.com/narayane88/GoUILib/v4/theme"
)

func main() {
	if err := os.MkdirAll("docs", 0o755); err != nil {
		panic(err)
	}
	writeFile(filepath.Join("docs", "hero-banner.svg"), buildHeroBanner())
	writeFile(filepath.Join("docs", "themes-palette.svg"), buildThemesPalette())
	writeFile(filepath.Join("docs", "icons-showcase.svg"), buildIconsShowcase())
	fmt.Println("Generated docs/hero-banner.svg, docs/themes-palette.svg, docs/icons-showcase.svg")
}

func writeFile(path, content string) {
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		panic(err)
	}
}

func buildHeroBanner() string {
	mgr := theme.DefaultManager
	themes := mgr.List()
	var b strings.Builder
	const w, h = 1200, 300
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="GoUILib v4.5.0 Banner">`, w, h, w, h)
	b.WriteString(`<defs>
  <linearGradient id="bg" x1="0" y1="0" x2="1" y2="1">
    <stop offset="0%" stop-color="#0f172a"/>
    <stop offset="55%" stop-color="#132238"/>
    <stop offset="100%" stop-color="#1e1b3a"/>
  </linearGradient>
  <pattern id="grid" width="32" height="32" patternUnits="userSpaceOnUse">
    <path d="M 32 0 L 0 0 0 32" fill="none" stroke="rgba(148,163,184,0.08)" stroke-width="1"/>
  </pattern>
</defs>`)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="18" fill="url(#bg)"/>`, w, h)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="18" fill="url(#grid)"/>`, w, h)
	b.WriteString(`<rect x="0.75" y="0.75" width="1198.5" height="298.5" rx="17.5" fill="none" stroke="rgba(148,163,184,0.22)" stroke-width="1.5"/>`)

	// Pill badge
	b.WriteString(`<rect x="56" y="46" width="236" height="30" rx="15" fill="rgba(56,189,248,0.14)" stroke="rgba(56,189,248,0.45)"/>`)
	b.WriteString(`<circle cx="75" cy="61" r="4.5" fill="#34d399"/>`)
	b.WriteString(`<text x="89" y="66" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="13" font-weight="600" fill="#bae6fd">Go 1.26  ·  Zero Dependencies  ·  v4.5.0</text>`)

	// Title & subtitle
	b.WriteString(`<text x="56" y="132" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="56" font-weight="800" fill="#f8fafc" letter-spacing="-1.5">GoUILib</text>`)
	b.WriteString(`<text x="56" y="168" font-family="Nirmala UI, Noto Sans Devanagari, Segoe UI, system-ui, sans-serif" font-size="19" fill="#cbd5e1">Web + Desktop Go UI Library  ·  English  ·  हिन्दी  ·  मराठी</text>`)

	// Stats cards on right
	stats := []struct{ val, lbl, col string }{
		{fmt.Sprintf("%d", len(themes)), "Material Themes", "#38bdf8"},
		{fmt.Sprintf("%d", icons.Count()), "Vector Icons", "#a78bfa"},
		{"3", "Languages", "#34d399"},
		{"0", "External Deps", "#fbbf24"},
	}
	sx := 640
	for _, st := range stats {
		fmt.Fprintf(&b, `<rect x="%d" y="54" width="122" height="106" rx="12" fill="rgba(255,255,255,0.05)" stroke="rgba(255,255,255,0.12)"/>`, sx)
		fmt.Fprintf(&b, `<text x="%d" y="106" text-anchor="middle" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="34" font-weight="800" fill="%s">%s</text>`, sx+61, st.col, st.val)
		fmt.Fprintf(&b, `<text x="%d" y="134" text-anchor="middle" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="12.5" font-weight="500" fill="#cbd5e1">%s</text>`, sx+61, st.lbl)
		sx += 134
	}

	// Feature chips row
	chips := []string{"Buttons & Controls", "Editorial Layouts", "WhatsApp / Social Icons", "Everyday Life Icons", "WCAG Audit CLI", "Motion Effects"}
	cx := 56
	for _, ch := range chips {
		cw := len(ch)*7 + 28
		fmt.Fprintf(&b, `<rect x="%d" y="200" width="%d" height="30" rx="8" fill="rgba(255,255,255,0.07)" stroke="rgba(255,255,255,0.14)"/>`, cx, cw)
		fmt.Fprintf(&b, `<text x="%d" y="220" text-anchor="middle" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="12.5" font-weight="500" fill="#e2e8f0">%s</text>`, cx+cw/2, html.EscapeString(ch))
		cx += cw + 10
	}

	// All 58 theme primary color ribbon across the bottom
	fmt.Fprintf(&b, `<text x="56" y="262" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="11" fill="#94a3b8" letter-spacing="0.6">ALL %d THEME PRIMARY SIGNALS</text>`, len(themes))
	stripX := 56.0
	stripW := float64(w-112) / float64(len(themes))
	for i, th := range themes {
		x := stripX + float64(i)*stripW
		fmt.Fprintf(&b, `<rect x="%.1f" y="271" width="%.1f" height="12" fill="%s"/>`, x, stripW+0.6, html.EscapeString(th.Colors.Primary.Base))
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func buildThemesPalette() string {
	mgr := theme.DefaultManager
	genres := []struct {
		g     theme.Genre
		title string
	}{
		{theme.GenreModernMinimal, "Modern Minimal"},
		{theme.GenreEditorial, "Editorial"},
		{theme.GenreAtmospheric, "Atmospheric"},
		{theme.GenrePlayful, "Playful"},
		{theme.GenreClassic, "Classic Presets"},
	}

	const (
		w      = 1200
		padX   = 28
		cols   = 5
		cardW  = 218
		cardH  = 86
		gapX   = 13
		gapY   = 12
		hdrH   = 38
		secGap = 24
	)

	// Calculate total height first
	y := 76
	for _, grp := range genres {
		list := mgr.ByGenre(grp.g)
		if len(list) == 0 {
			continue
		}
		rows := (len(list) + cols - 1) / cols
		y += hdrH + rows*(cardH+gapY) + secGap
	}
	totalH := y + 20

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="GoUILib 58 Themes Color Palette">`, w, totalH, w, totalH)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="16" fill="#0f172a"/>`, w, totalH)
	fmt.Fprintf(&b, `<text x="%d" y="42" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="22" font-weight="800" fill="#f8fafc">All %d Material Themes — Live Color Palettes (WCAG AA/AAA Verified)</text>`, padX, len(mgr.List()))
	fmt.Fprintf(&b, `<text x="%d" y="62" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="12.5" fill="#94a3b8">Each swatch card renders with its real BgCanvas, Primary, Accent, Success, and FgPrimary hex tokens from theme.DefaultManager.</text>`, padX)

	curY := 82
	for _, grp := range genres {
		list := mgr.ByGenre(grp.g)
		if len(list) == 0 {
			continue
		}
		fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="15" font-weight="700" fill="#e2e8f0">%s (%d)</text>`, padX, curY+22, html.EscapeString(grp.title), len(list))
		fmt.Fprintf(&b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#334155" stroke-width="1"/>`, padX, curY+30, w-padX, curY+30)
		curY += hdrH

		for i, th := range list {
			col := i % cols
			row := i / cols
			x := padX + col*(cardW+gapX)
			cy := curY + row*(cardH+gapY)

			// Card background = theme's real canvas
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="10" fill="%s" stroke="%s" stroke-width="1.2"/>`,
				x, cy, cardW, cardH, html.EscapeString(th.Colors.BgCanvas), html.EscapeString(th.Colors.BorderDefault))

			// 4-color swatch bar
			swY := cy + 10
			swW := (cardW - 20) / 4
			colors := []string{th.Colors.BgSurface, th.Colors.Primary.Base, th.Colors.Accent.Base, th.Colors.Success.Base}
			for j, c := range colors {
				fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="22" rx="3" fill="%s" stroke="rgba(128,128,128,0.22)" stroke-width="0.6"/>`,
					x+10+j*swW, swY, swW-3, html.EscapeString(c))
			}

			// Theme name & polarity badge
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="13.5" font-weight="700" fill="%s">%s</text>`,
				x+10, cy+54, html.EscapeString(th.Colors.FgPrimary), html.EscapeString(th.Name))
			fmt.Fprintf(&b, `<text x="%d" y="%d" text-anchor="end" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="10.5" font-weight="600" fill="%s">%s</text>`,
				x+cardW-10, cy+54, html.EscapeString(th.Colors.FgMuted), strings.ToUpper(string(th.Polarity)))

			// ID + primary hex
			fmt.Fprintf(&b, `<text x="%d" y="%d" font-family="Cascadia Code, Consolas, ui-monospace, monospace" font-size="10.5" fill="%s">%s  %s</text>`,
				x+10, cy+73, html.EscapeString(th.Colors.FgSecondary), html.EscapeString(th.ID), html.EscapeString(th.Colors.Primary.Base))
		}
		rows := (len(list) + cols - 1) / cols
		curY += rows*(cardH+gapY) + secGap
	}
	b.WriteString(`</svg>`)
	return b.String()
}

func buildIconsShowcase() string {
	social := icons.ByCategory(icons.CatSocial)
	everyday := icons.ByCategory(icons.CatEveryday)
	if len(everyday) > 40 {
		everyday = everyday[:40]
	}

	const (
		w     = 1200
		padX  = 28
		cols  = 10
		cellW = 108
		cellH = 74
		gap   = 7
	)
	renderGrid := func(b *strings.Builder, title string, list []icons.Meta, startY int) int {
		fmt.Fprintf(b, `<text x="%d" y="%d" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="15" font-weight="700" fill="#e2e8f0">%s</text>`, padX, startY+22, html.EscapeString(title))
		fmt.Fprintf(b, `<line x1="%d" y1="%d" x2="%d" y2="%d" stroke="#334155" stroke-width="1"/>`, padX, startY+30, w-padX, startY+30)
		y := startY + 40
		for i, m := range list {
			col := i % cols
			row := i / cols
			x := padX + col*(cellW+gap)
			cy := y + row*(cellH+gap)
			fmt.Fprintf(b, `<rect x="%d" y="%d" width="%d" height="%d" rx="9" fill="#162235" stroke="#283a54" stroke-width="1"/>`, x, cy, cellW, cellH)
			fmt.Fprintf(b, `<svg x="%d" y="%d" width="24" height="24" viewBox="0 0 24 24" fill="none" stroke="#bae6fd" stroke-width="1.75" stroke-linecap="round" stroke-linejoin="round">%s</svg>`, x+(cellW-24)/2, cy+13, m.Body)
			fmt.Fprintf(b, `<text x="%d" y="%d" text-anchor="middle" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="10.5" fill="#94a3b8">%s</text>`, x+cellW/2, cy+58, html.EscapeString(string(m.Name)))
		}
		rows := (len(list) + cols - 1) / cols
		return y + rows*(cellH+gap) + 20
	}

	sRows := (len(social) + cols - 1) / cols
	eRows := (len(everyday) + cols - 1) / cols
	totalH := 82 + (40 + sRows*(cellH+gap) + 20) + (40 + eRows*(cellH+gap) + 24)

	var b strings.Builder
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 %d %d" role="img" aria-label="GoUILib 303 Vector Icons Showcase">`, w, totalH, w, totalH)
	fmt.Fprintf(&b, `<rect width="%d" height="%d" rx="16" fill="#0f172a"/>`, w, totalH)
	fmt.Fprintf(&b, `<text x="%d" y="42" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="22" font-weight="800" fill="#f8fafc">%d Scalable Vector SVG Icons (12 Categories)</text>`, padX, icons.Count())
	fmt.Fprintf(&b, `<text x="%d" y="62" font-family="Segoe UI, Inter, system-ui, sans-serif" font-size="12.5" fill="#94a3b8">Previewing Social &amp; Brands (%d) + Everyday Life highlight (40 of %d) — all tint automatically with currentColor across every theme.</text>`, padX, len(social), len(icons.ByCategory(icons.CatEveryday)))

	nextY := renderGrid(&b, fmt.Sprintf("Social & Brands (%d)", len(social)), social, 82)
	renderGrid(&b, fmt.Sprintf("Everyday Life — Highlight (40 of %d)", len(icons.ByCategory(icons.CatEveryday))), everyday, nextY)

	b.WriteString(`</svg>`)
	return b.String()
}
