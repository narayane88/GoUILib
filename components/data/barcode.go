package data

import (
	"fmt"
	"html"
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
)

// code128Patterns contains the ISO/IEC 15417 bar/space module-width patterns for Code 128
// symbols 0..105 (each 6 digits: bar, space, bar, space, bar, space = 11 modules)
// plus symbol 106 (Stop = 7 digits = 13 modules).
var code128Patterns = [107]string{
	"212222", "222122", "222221", "121223", "121322", "131222", "122213", "122312", "132212", "221213",
	"221312", "231212", "112232", "122132", "122231", "113222", "123122", "123221", "223211", "221132",
	"221231", "213212", "223112", "312131", "311222", "321122", "321221", "312212", "322112", "322211",
	"212123", "212321", "232121", "111323", "131123", "131321", "112313", "132113", "132311", "211313",
	"231113", "231311", "112133", "112331", "132131", "113123", "113321", "133121", "313121", "211331",
	"231131", "213113", "213311", "213131", "311123", "311321", "331121", "312113", "312311", "332111",
	"314111", "221411", "431111", "111224", "111422", "121124", "121421", "141122", "141221", "112214",
	"112412", "122114", "122411", "142112", "142211", "241211", "221114", "413111", "241112", "134111",
	"111242", "121142", "121241", "114212", "124112", "124211", "411212", "421112", "421211", "212141",
	"214121", "412121", "111143", "111341", "131141", "114113", "114311", "411113", "411311", "113141",
	"114131", "311141", "411131", "211412", "211214", "211232", "2331112",
}

// BarcodeProps configures a crisp pure-SVG Code 128B barcode.
type BarcodeProps struct {
	Value     string  // Printable ASCII (32..126) code to encode
	Height    int     // Bar height in px (default 44)
	BarWidth  float64 // Width of 1 module in px (default 1.6)
	QuietZone int     // Left/right quiet-zone modules (default 10)
	ShowText  bool    // Render human-readable text below bars
	Label     string  // Optional title above barcode
	Class     string
}

// BarcodeLabelProps configures a printable retail sticker / garment tag card.
type BarcodeLabelProps struct {
	Company  string // Shop / Company name header
	ItemName string // Stock item title
	Meta     string // Optional variant info (e.g. "Size: L · Blue · D-104")
	Code     string // Barcode value encoded in Code 128B
	MRP      string // Optional formatted MRP (e.g. "MRP ₹999.00")
	Price    string // Optional formatted selling price (e.g. "₹799.00")
	Height   int    // Barcode bar height in px (default 36)
	Class    string
}

// EncodeCode128B encodes printable ASCII text into ISO/IEC 15417 Code 128B symbol indices
// including Start Code B (104), modulo-103 checksum, and Stop (106).
func EncodeCode128B(value string) []int {
	var clean strings.Builder
	for _, r := range value {
		if r >= 32 && r <= 126 {
			clean.WriteRune(r)
		}
	}
	s := clean.String()
	if s == "" {
		return nil
	}
	codes := make([]int, 0, len(s)+3)
	codes = append(codes, 104) // Start Code B
	checksum := 104
	for i := 0; i < len(s); i++ {
		val := int(s[i]) - 32
		codes = append(codes, val)
		checksum += val * (i + 1)
	}
	codes = append(codes, checksum%103)
	codes = append(codes, 106) // Stop
	return codes
}

// BarcodeSVG returns a standalone, scannable ISO/IEC 15417 Code 128B inline SVG string.
func BarcodeSVG(value string, height int, barWidth float64, showText bool) string {
	return barcodeSVGRender(BarcodeProps{
		Value:     value,
		Height:    height,
		BarWidth:  barWidth,
		QuietZone: 10,
		ShowText:  showText,
	})
}

func barcodeSVGRender(p BarcodeProps) string {
	codes := EncodeCode128B(strings.TrimSpace(p.Value))
	if len(codes) == 0 {
		return ""
	}
	h := p.Height
	if h <= 0 {
		h = 44
	}
	bw := p.BarWidth
	if bw <= 0 {
		bw = 1.6
	}
	qz := p.QuietZone
	if qz <= 0 {
		qz = 10
	}

	totalModules := qz * 2
	for _, c := range codes {
		pat := code128Patterns[c]
		for i := 0; i < len(pat); i++ {
			totalModules += int(pat[i] - '0')
		}
	}

	svgW := float64(totalModules) * bw
	textExtra := 0
	if p.ShowText {
		textExtra = 15
	}
	svgH := float64(h + textExtra + 4)

	var sb strings.Builder
	fmt.Fprintf(&sb,
		`<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 %.2f %.2f" width="100%%" height="%.0f" role="img" aria-label="Barcode %s" preserveAspectRatio="xMidYMid meet">`,
		svgW, svgH, svgH, html.EscapeString(p.Value),
	)
	fmt.Fprintf(&sb, `<rect x="0" y="0" width="%.2f" height="%.2f" fill="#ffffff"/>`, svgW, svgH)

	x := float64(qz) * bw
	for _, c := range codes {
		pat := code128Patterns[c]
		for i := 0; i < len(pat); i++ {
			w := float64(pat[i]-'0') * bw
			if i%2 == 0 {
				fmt.Fprintf(&sb, `<rect x="%.2f" y="2" width="%.2f" height="%d" fill="#000000"/>`, x, w, h)
			}
			x += w
		}
	}
	if p.ShowText {
		fmt.Fprintf(&sb,
			`<text x="%.2f" y="%d" text-anchor="middle" font-family="ui-monospace,Consolas,monospace" font-size="11" font-weight="700" letter-spacing="1.2" fill="#000000">%s</text>`,
			svgW/2, h+14, html.EscapeString(strings.TrimSpace(p.Value)),
		)
	}
	sb.WriteString(`</svg>`)
	return sb.String()
}

// Barcode renders a responsive, print-safe Code 128B vector barcode component.
func Barcode(p BarcodeProps) core.Node {
	svg := barcodeSVGRender(p)
	if svg == "" {
		return core.Fragment()
	}
	return core.H("div", core.Attrs{"class": core.Classes("ui-barcode", p.Class)},
		core.If(p.Label != "", core.H("div", core.Attrs{"class": "ui-barcode-title"}, core.Text(p.Label))),
		core.H("div", core.Attrs{"class": "ui-barcode-svg"}, core.Raw(svg)),
	)
}

// BarcodeLabel renders a ready-to-print retail/garment sticker card containing
// company header, item title, optional size/color/design line, Code 128B SVG, and MRP/Rate.
func BarcodeLabel(p BarcodeLabelProps) core.Node {
	h := p.Height
	if h <= 0 {
		h = 36
	}
	svg := BarcodeSVG(p.Code, h, 1.5, true)
	return core.H("div", core.Attrs{"class": core.Classes("ui-barcode-label", p.Class)},
		core.If(p.Company != "", core.H("div", core.Attrs{"class": "ui-bl-company"}, core.Text(p.Company))),
		core.H("div", core.Attrs{"class": "ui-bl-item"}, core.Text(p.ItemName)),
		core.If(p.Meta != "", core.H("div", core.Attrs{"class": "ui-bl-meta"}, core.Text(p.Meta))),
		core.H("div", core.Attrs{"class": "ui-bl-svg"}, core.Raw(svg)),
		core.If(p.MRP != "" || p.Price != "", core.H("div", core.Attrs{"class": "ui-bl-prices"},
			core.If(p.MRP != "", core.H("span", core.Attrs{"class": "ui-bl-mrp"}, core.Text(p.MRP))),
			core.If(p.Price != "", core.H("strong", core.Attrs{"class": "ui-bl-price"}, core.Text(p.Price))),
		)),
	)
}
