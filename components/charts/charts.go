package charts

import (
	"fmt"
	"html"
	"math"
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
)

func toneVar(t core.Tone) string {
	switch t {
	case core.ToneSecondary:
		return "var(--ui-fg-secondary)"
	case core.ToneSuccess:
		return "var(--ui-success)"
	case core.ToneWarning:
		return "var(--ui-warning)"
	case core.ToneDanger:
		return "var(--ui-danger)"
	case core.ToneInfo:
		return "var(--ui-info)"
	case core.ToneAccent:
		return "var(--ui-accent)"
	case core.ToneNeutral:
		return "var(--ui-fg-muted)"
	default:
		return "var(--ui-primary)"
	}
}

func formatVal(ctx *core.RenderContext, v float64) string {
	var s string
	if math.Abs(v-math.Round(v)) < 0.005 {
		s = fmt.Sprintf("%.0f", v)
	} else {
		s = fmt.Sprintf("%.1f", v)
	}
	return ctx.Digits(s)
}

// BarDatum represents a single labeled bar in BarChart.
type BarDatum struct {
	Label string
	Value float64
	Tone  core.Tone
	Color string // optional CSS color/var override
}

// BarChartProps configures a responsive pure-SVG bar chart.
type BarChartProps struct {
	Title      string
	Desc       string
	Data       []BarDatum
	Horizontal bool
	ShowValues bool
	Height     int // defaults to 220 (vertical) or auto-scaled (horizontal)
	Tone       core.Tone
	Unit       string // optional suffix e.g. "%", "k"
}

// BarChart renders an accessible, theme-aware pure-SVG vertical or horizontal bar chart.
func BarChart(p BarChartProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if len(p.Data) == 0 {
			return ""
		}
		maxV := 0.0
		for _, d := range p.Data {
			if d.Value > maxV {
				maxV = d.Value
			}
		}
		if maxV <= 0 {
			maxV = 1
		}
		baseTone := p.Tone
		if baseTone == "" {
			baseTone = core.TonePrimary
		}

		title := p.Title
		if title == "" {
			title = "Bar chart"
		}
		var b strings.Builder

		if p.Horizontal {
			w := 520
			rowH := 34
			padT := 14
			padL := 112
			padR := 56
			h := padT + len(p.Data)*rowH + 10
			barWMax := float64(w - padL - padR)
			fmt.Fprintf(&b, `<svg class="ui-chart ui-bar-chart is-horizontal" viewBox="0 0 %d %d" role="img" aria-label="%s">`, w, h, html.EscapeString(title))
			fmt.Fprintf(&b, `<title>%s</title>`, html.EscapeString(title))
			if p.Desc != "" {
				fmt.Fprintf(&b, `<desc>%s</desc>`, html.EscapeString(p.Desc))
			}
			for i, d := range p.Data {
				val := math.Max(0, d.Value)
				bw := (val / maxV) * barWMax
				y := padT + i*rowH
				col := d.Color
				if col == "" {
					t := d.Tone
					if t == "" {
						t = baseTone
					}
					col = toneVar(t)
				}
				fmt.Fprintf(&b, `<text class="ui-chart-label" x="%d" y="%d" text-anchor="end" dominant-baseline="middle">%s</text>`, padL-10, y+11, html.EscapeString(d.Label))
				fmt.Fprintf(&b, `<rect class="ui-chart-track" x="%d" y="%d" width="%.1f" height="20" rx="5"/>`, padL, y+1, barWMax)
				fmt.Fprintf(&b, `<rect class="ui-chart-bar" x="%d" y="%d" width="%.1f" height="20" rx="5" fill="%s"><title>%s: %s%s</title></rect>`,
					padL, y+1, bw, html.EscapeString(col), html.EscapeString(d.Label), html.EscapeString(formatVal(ctx, d.Value)), html.EscapeString(p.Unit))
				if p.ShowValues {
					fmt.Fprintf(&b, `<text class="ui-chart-val" x="%.1f" y="%d" dominant-baseline="middle">%s%s</text>`, float64(padL)+barWMax+8, y+11, html.EscapeString(formatVal(ctx, d.Value)), html.EscapeString(p.Unit))
				}
			}
			b.WriteString(`</svg>`)
			return b.String()
		}

		w := 560
		h := p.Height
		if h <= 0 {
			h = 220
		}
		padL := 44
		padR := 18
		padT := 24
		padB := 34
		plotW := float64(w - padL - padR)
		plotH := float64(h - padT - padB)

		fmt.Fprintf(&b, `<svg class="ui-chart ui-bar-chart" viewBox="0 0 %d %d" role="img" aria-label="%s">`, w, h, html.EscapeString(title))
		fmt.Fprintf(&b, `<title>%s</title>`, html.EscapeString(title))
		if p.Desc != "" {
			fmt.Fprintf(&b, `<desc>%s</desc>`, html.EscapeString(p.Desc))
		}
		// Horizontal gridlines (0, 25, 50, 75, 100%)
		for step := 0; step <= 4; step++ {
			frac := float64(step) / 4.0
			gy := float64(padT) + (1.0-frac)*plotH
			fmt.Fprintf(&b, `<line class="ui-chart-grid" x1="%d" y1="%.1f" x2="%d" y2="%.1f"/>`, padL, gy, w-padR, gy)
			fmt.Fprintf(&b, `<text class="ui-chart-axis" x="%d" y="%.1f" text-anchor="end" dominant-baseline="middle">%s</text>`, padL-8, gy, html.EscapeString(formatVal(ctx, maxV*frac)))
		}
		slot := plotW / float64(len(p.Data))
		bw := math.Min(48, slot*0.62)
		for i, d := range p.Data {
			val := math.Max(0, d.Value)
			bh := (val / maxV) * plotH
			bx := float64(padL) + float64(i)*slot + (slot-bw)/2
			by := float64(padT) + plotH - bh
			col := d.Color
			if col == "" {
				t := d.Tone
				if t == "" {
					t = baseTone
				}
				col = toneVar(t)
			}
			fmt.Fprintf(&b, `<rect class="ui-chart-bar" x="%.1f" y="%.1f" width="%.1f" height="%.1f" rx="5" fill="%s"><title>%s: %s%s</title></rect>`,
				bx, by, bw, bh, html.EscapeString(col), html.EscapeString(d.Label), html.EscapeString(formatVal(ctx, d.Value)), html.EscapeString(p.Unit))
			if p.ShowValues {
				fmt.Fprintf(&b, `<text class="ui-chart-val" x="%.1f" y="%.1f" text-anchor="middle">%s%s</text>`, bx+bw/2, math.Max(12, by-6), html.EscapeString(formatVal(ctx, d.Value)), html.EscapeString(p.Unit))
			}
			fmt.Fprintf(&b, `<text class="ui-chart-label" x="%.1f" y="%d" text-anchor="middle">%s</text>`, bx+bw/2, h-12, html.EscapeString(d.Label))
		}
		b.WriteString(`</svg>`)
		return b.String()
	})
}

// Series represents one line/area series in LineChart.
type Series struct {
	Name   string
	Values []float64
	Tone   core.Tone
	Color  string
}

// LineChartProps configures a multi-series pure-SVG line or area chart.
type LineChartProps struct {
	Title      string
	Desc       string
	Labels     []string
	Series     []Series
	Area       bool
	ShowDots   bool
	ShowLegend bool
	Height     int // defaults to 230
}

// LineChart renders a crisp responsive pure-SVG multi-series line/area chart.
func LineChart(p LineChartProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if len(p.Series) == 0 {
			return ""
		}
		n := 0
		minV, maxV := math.Inf(1), math.Inf(-1)
		for _, s := range p.Series {
			if len(s.Values) > n {
				n = len(s.Values)
			}
			for _, v := range s.Values {
				if v < minV {
					minV = v
				}
				if v > maxV {
					maxV = v
				}
			}
		}
		if n < 2 {
			return ""
		}
		if minV > 0 {
			minV = 0
		}
		rng := maxV - minV
		if rng == 0 {
			rng = 1
		}
		w := 560
		h := p.Height
		if h <= 0 {
			h = 230
		}
		padL := 46
		padR := 18
		padT := 18
		padB := 34
		plotW := float64(w - padL - padR)
		plotH := float64(h - padT - padB)
		title := p.Title
		if title == "" {
			title = "Line chart"
		}

		palette := []core.Tone{core.TonePrimary, core.ToneAccent, core.ToneSuccess, core.ToneWarning, core.ToneInfo}
		var b strings.Builder
		b.WriteString(`<div class="ui-chart-wrap">`)
		fmt.Fprintf(&b, `<svg class="ui-chart ui-line-chart" viewBox="0 0 %d %d" role="img" aria-label="%s">`, w, h, html.EscapeString(title))
		fmt.Fprintf(&b, `<title>%s</title>`, html.EscapeString(title))
		if p.Desc != "" {
			fmt.Fprintf(&b, `<desc>%s</desc>`, html.EscapeString(p.Desc))
		}
		for step := 0; step <= 4; step++ {
			frac := float64(step) / 4.0
			gy := float64(padT) + (1.0-frac)*plotH
			fmt.Fprintf(&b, `<line class="ui-chart-grid" x1="%d" y1="%.1f" x2="%d" y2="%.1f"/>`, padL, gy, w-padR, gy)
			fmt.Fprintf(&b, `<text class="ui-chart-axis" x="%d" y="%.1f" text-anchor="end" dominant-baseline="middle">%s</text>`, padL-8, gy, html.EscapeString(formatVal(ctx, minV+rng*frac)))
		}
		for i, lbl := range p.Labels {
			if i >= n {
				break
			}
			x := float64(padL) + (float64(i)/float64(n-1))*plotW
			fmt.Fprintf(&b, `<text class="ui-chart-label" x="%.1f" y="%d" text-anchor="middle">%s</text>`, x, h-12, html.EscapeString(lbl))
		}

		for si, s := range p.Series {
			if len(s.Values) < 2 {
				continue
			}
			col := s.Color
			if col == "" {
				t := s.Tone
				if t == "" {
					t = palette[si%len(palette)]
				}
				col = toneVar(t)
			}
			var pts []string
			for i, v := range s.Values {
				x := float64(padL) + (float64(i)/float64(n-1))*plotW
				y := float64(padT) + (1.0-(v-minV)/rng)*plotH
				pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
			}
			if p.Area {
				firstX := float64(padL)
				lastX := float64(padL) + (float64(len(s.Values)-1)/float64(n-1))*plotW
				baseY := float64(padT) + plotH
				fmt.Fprintf(&b, `<polygon points="%.1f,%.1f %s %.1f,%.1f" fill="%s" opacity="0.14"/>`, firstX, baseY, strings.Join(pts, " "), lastX, baseY, html.EscapeString(col))
			}
			fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="%s" stroke-width="2.5" stroke-linecap="round" stroke-linejoin="round"/>`, strings.Join(pts, " "), html.EscapeString(col))
			if p.ShowDots {
				for i, v := range s.Values {
					x := float64(padL) + (float64(i)/float64(n-1))*plotW
					y := float64(padT) + (1.0-(v-minV)/rng)*plotH
					lbl := s.Name
					if i < len(p.Labels) {
						lbl = fmt.Sprintf("%s (%s)", s.Name, p.Labels[i])
					}
					fmt.Fprintf(&b, `<circle class="ui-chart-dot" cx="%.1f" cy="%.1f" r="3.8" fill="%s"><title>%s: %s</title></circle>`, x, y, html.EscapeString(col), html.EscapeString(lbl), html.EscapeString(formatVal(ctx, v)))
				}
			}
		}
		b.WriteString(`</svg>`)

		if p.ShowLegend && len(p.Series) > 0 {
			b.WriteString(`<div class="ui-chart-legend">`)
			for si, s := range p.Series {
				col := s.Color
				if col == "" {
					t := s.Tone
					if t == "" {
						t = palette[si%len(palette)]
					}
					col = toneVar(t)
				}
				fmt.Fprintf(&b, `<span class="ui-chart-legend-item"><span class="ui-chart-swatch" style="background:%s"></span><span>%s</span></span>`, html.EscapeString(col), html.EscapeString(s.Name))
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div>`)
		return b.String()
	})
}

// Slice represents one segment of a DonutChart or PieChart.
type Slice struct {
	Label string
	Value float64
	Tone  core.Tone
	Color string
}

// DonutChartProps configures a pure-SVG donut or pie chart with legend.
type DonutChartProps struct {
	Title       string
	Slices      []Slice
	CenterValue string
	CenterLabel string
	Size        int  // SVG square size in px (defaults to 176)
	Pie         bool // true renders solid pie instead of ring
	ShowLegend  bool
}

// DonutChart renders a crisp theme-aware pure-SVG donut (or pie) chart.
func DonutChart(p DonutChartProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		total := 0.0
		for _, s := range p.Slices {
			if s.Value > 0 {
				total += s.Value
			}
		}
		if total <= 0 {
			return ""
		}
		sz := p.Size
		if sz <= 0 {
			sz = 176
		}
		title := p.Title
		if title == "" {
			title = "Donut chart"
		}
		palette := []core.Tone{core.TonePrimary, core.ToneAccent, core.ToneSuccess, core.ToneWarning, core.ToneDanger, core.ToneInfo}
		const r = 64.0
		const cx, cy = 88.0, 88.0
		circ := 2 * math.Pi * r
		strokeW := 24.0
		if p.Pie {
			strokeW = r * 2
		}
		rad := r
		if p.Pie {
			rad = r / 2
			circ = 2 * math.Pi * rad
		}

		var b strings.Builder
		b.WriteString(`<div class="ui-donut-wrap">`)
		fmt.Fprintf(&b, `<svg class="ui-chart ui-donut-chart" width="%d" height="%d" viewBox="0 0 176 176" role="img" aria-label="%s">`, sz, sz, html.EscapeString(title))
		fmt.Fprintf(&b, `<title>%s</title>`, html.EscapeString(title))
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="none" stroke="var(--ui-bg-subtle)" stroke-width="%.1f"/>`, cx, cy, rad, strokeW)

		offset := 0.0
		for i, s := range p.Slices {
			if s.Value <= 0 {
				continue
			}
			col := s.Color
			if col == "" {
				t := s.Tone
				if t == "" {
					t = palette[i%len(palette)]
				}
				col = toneVar(t)
			}
			seg := (s.Value / total) * circ
			pct := (s.Value / total) * 100
			fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="%.1f" fill="none" stroke="%s" stroke-width="%.1f" stroke-dasharray="%.2f %.2f" stroke-dashoffset="%.2f" transform="rotate(-90 %.1f %.1f)"><title>%s: %s (%s%%)</title></circle>`,
				cx, cy, rad, html.EscapeString(col), strokeW, seg, circ-seg, -offset, cx, cy, html.EscapeString(s.Label), html.EscapeString(formatVal(ctx, s.Value)), html.EscapeString(formatVal(ctx, pct)))
			offset += seg
		}
		if !p.Pie && (p.CenterValue != "" || p.CenterLabel != "") {
			if p.CenterValue != "" {
				fmt.Fprintf(&b, `<text class="ui-donut-center-val" x="%.1f" y="%.1f" text-anchor="middle" dominant-baseline="middle">%s</text>`, cx, cy-6, html.EscapeString(ctx.Digits(p.CenterValue)))
			}
			if p.CenterLabel != "" {
				fmt.Fprintf(&b, `<text class="ui-donut-center-lbl" x="%.1f" y="%.1f" text-anchor="middle" dominant-baseline="middle">%s</text>`, cx, cy+14, html.EscapeString(p.CenterLabel))
			}
		}
		b.WriteString(`</svg>`)

		if p.ShowLegend {
			b.WriteString(`<div class="ui-chart-legend is-vertical">`)
			for i, s := range p.Slices {
				if s.Value <= 0 {
					continue
				}
				col := s.Color
				if col == "" {
					t := s.Tone
					if t == "" {
						t = palette[i%len(palette)]
					}
					col = toneVar(t)
				}
				pct := (s.Value / total) * 100
				fmt.Fprintf(&b, `<div class="ui-chart-legend-item"><span class="ui-chart-swatch" style="background:%s"></span><span>%s</span><span class="ui-chart-legend-pct">%s%%</span></div>`,
					html.EscapeString(col), html.EscapeString(s.Label), html.EscapeString(formatVal(ctx, pct)))
			}
			b.WriteString(`</div>`)
		}
		b.WriteString(`</div>`)
		return b.String()
	})
}

// RadialGauge renders a circular SLA/goal progress ring.
func RadialGauge(label string, percent float64, tone core.Tone, size int) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if percent < 0 {
			percent = 0
		} else if percent > 100 {
			percent = 100
		}
		if size <= 0 {
			size = 112
		}
		if tone == "" {
			tone = core.TonePrimary
		}
		const r = 44.0
		circ := 2 * math.Pi * r
		dash := (percent / 100.0) * circ
		title := label
		if title == "" {
			title = "Gauge"
		}
		var b strings.Builder
		fmt.Fprintf(&b, `<div class="ui-gauge"><svg class="ui-chart" width="%d" height="%d" viewBox="0 0 112 112" role="img" aria-label="%s: %s%%">`, size, size, html.EscapeString(title), html.EscapeString(formatVal(ctx, percent)))
		fmt.Fprintf(&b, `<title>%s</title>`, html.EscapeString(title))
		b.WriteString(`<circle cx="56" cy="56" r="44" fill="none" stroke="var(--ui-bg-subtle)" stroke-width="10"/>`)
		fmt.Fprintf(&b, `<circle cx="56" cy="56" r="44" fill="none" stroke="%s" stroke-width="10" stroke-linecap="round" stroke-dasharray="%.2f %.2f" transform="rotate(-90 56 56)"/>`, toneVar(tone), dash, circ-dash)
		fmt.Fprintf(&b, `<text class="ui-gauge-val" x="56" y="56" text-anchor="middle" dominant-baseline="middle">%s%%</text>`, html.EscapeString(formatVal(ctx, percent)))
		b.WriteString(`</svg>`)
		if label != "" {
			fmt.Fprintf(&b, `<span class="ui-gauge-lbl">%s</span>`, html.EscapeString(label))
		}
		b.WriteString(`</div>`)
		return b.String()
	})
}

// Heatmap renders a compact GitHub-style activity/attendance contribution matrix.
// values are intensities (0..4 recommended; auto-clamped).
func Heatmap(title string, values []int, cols int, tone core.Tone) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if len(values) == 0 {
			return ""
		}
		if cols <= 0 {
			cols = 14
		}
		if tone == "" {
			tone = core.ToneSuccess
		}
		rows := int(math.Ceil(float64(len(values)) / float64(cols)))
		cell := 14
		gap := 3
		w := cols*(cell+gap) + gap
		h := rows*(cell+gap) + gap
		if title == "" {
			title = "Activity heatmap"
		}
		col := toneVar(tone)
		opacities := []string{"0.08", "0.28", "0.52", "0.76", "1"}
		var b strings.Builder
		b.WriteString(`<div class="ui-heatmap-wrap">`)
		fmt.Fprintf(&b, `<svg class="ui-chart ui-heatmap" viewBox="0 0 %d %d" width="%d" role="img" aria-label="%s">`, w, h, w, html.EscapeString(title))
		fmt.Fprintf(&b, `<title>%s</title>`, html.EscapeString(title))
		for i, v := range values {
			if v < 0 {
				v = 0
			} else if v > 4 {
				v = 4
			}
			r := i / cols
			c := i % cols
			x := gap + c*(cell+gap)
			y := gap + r*(cell+gap)
			fill := "var(--ui-bg-subtle)"
			op := "1"
			if v > 0 {
				fill = col
				op = opacities[v]
			}
			fmt.Fprintf(&b, `<rect x="%d" y="%d" width="%d" height="%d" rx="3" fill="%s" opacity="%s"><title>%s</title></rect>`, x, y, cell, cell, html.EscapeString(fill), op, html.EscapeString(ctx.Digits(fmt.Sprintf("Level %d", v))))
		}
		b.WriteString(`</svg></div>`)
		return b.String()
	})
}

// MeterSegment represents one slice of a segmented MeterBar.
type MeterSegment struct {
	Label string
	Value float64
	Tone  core.Tone
	Color string
}

// MeterBar renders a horizontal segmented capacity/quota bar with legend.
func MeterBar(title string, segments []MeterSegment, total float64) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		sum := 0.0
		for _, s := range segments {
			if s.Value > 0 {
				sum += s.Value
			}
		}
		if total <= 0 {
			total = sum
		}
		if total <= 0 {
			total = 1
		}
		palette := []core.Tone{core.TonePrimary, core.ToneAccent, core.ToneSuccess, core.ToneWarning, core.ToneDanger}
		segs := make([]core.Node, 0, len(segments))
		leg := make([]core.Node, 0, len(segments))
		for i, s := range segments {
			if s.Value <= 0 {
				continue
			}
			col := s.Color
			if col == "" {
				t := s.Tone
				if t == "" {
					t = palette[i%len(palette)]
				}
				col = toneVar(t)
			}
			pct := (s.Value / total) * 100
			segs = append(segs, core.H("div", core.Attrs{
				"class": "ui-meter-seg",
				"style": core.Style("width", fmt.Sprintf("%.2f%%", pct), "background", col),
				"title": fmt.Sprintf("%s: %s (%.0f%%)", s.Label, formatVal(ctx, s.Value), pct),
			}))
			leg = append(leg, core.H("span", core.Attrs{"class": "ui-chart-legend-item"},
				core.H("span", core.Attrs{"class": "ui-chart-swatch", "style": core.Style("background", col)}),
				core.H("span", nil, core.Text(s.Label)),
				core.H("span", core.Attrs{"class": "ui-chart-legend-pct"}, core.Text(formatVal(ctx, s.Value))),
			))
		}
		return core.H("div", core.Attrs{"class": "ui-meter"},
			core.If(title != "", core.H("div", core.Attrs{"class": "ui-meter-header"},
				core.H("span", core.Attrs{"class": "ui-meter-title"}, core.Text(title)),
				core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(formatVal(ctx, sum)+" / "+formatVal(ctx, total))),
			)),
			core.H("div", core.Attrs{"class": "ui-meter-track", "role": "img", "aria-label": title}, segs...),
			core.H("div", core.Attrs{"class": "ui-chart-legend"}, leg...),
		).Render(ctx)
	})
}
