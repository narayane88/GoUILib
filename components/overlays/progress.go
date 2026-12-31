package overlays

import (
	"fmt"
	"math"

	"github.com/narayane88/GoUILib/v4/core"
)

// SpinnerVariant selects the visual animation style for RichSpinner and SpinnerOverlay.
type SpinnerVariant string

const (
	SpinnerRing     SpinnerVariant = "ring"
	SpinnerDualRing SpinnerVariant = "dual"
	SpinnerDots     SpinnerVariant = "dots"
	SpinnerPulse    SpinnerVariant = "pulse"
	SpinnerBars     SpinnerVariant = "bars"
)

// RichSpinner renders an animated loading spinner in one of 5 modern pure-CSS variants.
func RichSpinner(sz core.Size, tone core.Tone, variant SpinnerVariant, label string) core.Node {
	if sz == "" {
		sz = core.SizeMD
	}
	if tone == "" {
		tone = core.TonePrimary
	}
	if variant == "" {
		variant = SpinnerRing
	}
	szCls := "is-" + string(sz)
	var glyph core.Node
	switch variant {
	case SpinnerDualRing:
		glyph = core.H("span", core.Attrs{"class": core.Classes("ui-spin-dual", szCls), "aria-hidden": "true"})
	case SpinnerDots:
		glyph = core.H("span", core.Attrs{"class": core.Classes("ui-spin-dots", szCls), "aria-hidden": "true"},
			core.H("span", nil), core.H("span", nil), core.H("span", nil),
		)
	case SpinnerPulse:
		glyph = core.H("span", core.Attrs{"class": core.Classes("ui-spin-pulse", szCls), "aria-hidden": "true"})
	case SpinnerBars:
		glyph = core.H("span", core.Attrs{"class": core.Classes("ui-spin-bars", szCls), "aria-hidden": "true"},
			core.H("span", nil), core.H("span", nil), core.H("span", nil), core.H("span", nil),
		)
	default:
		glyph = core.H("span", core.Attrs{"class": core.Classes("ui-spin-ring", szCls), "aria-hidden": "true"})
	}
	return core.H("span", core.Attrs{
		"class": core.Classes("ui-spinner-wrap", "ui-tone-"+string(tone)),
		"role":  "status",
		"aria-live": "polite",
	},
		glyph,
		core.If(label != "", core.H("span", core.Attrs{"class": "ui-spinner-label"}, core.Text(label))),
	)
}

// SpinnerOverlay renders a hidden-by-default fullscreen loading overlay toggled via class "is-open".
func SpinnerOverlay(id, label string, variant SpinnerVariant, tone core.Tone) core.Node {
	if id == "" {
		id = "ui-spinner-overlay"
	}
	if label == "" {
		label = "Loading..."
	}
	if variant == "" {
		variant = SpinnerDualRing
	}
	if tone == "" {
		tone = core.TonePrimary
	}
	return core.H("div", core.Attrs{"id": id, "class": "ui-spinner-overlay", "role": "dialog", "aria-live": "polite", "aria-busy": "true"},
		core.H("div", core.Attrs{"class": "ui-spinner-overlay-card"},
			RichSpinner(core.SizeLG, tone, variant, ""),
			core.H("span", core.Attrs{"class": "ui-spinner-overlay-text"}, core.Text(label)),
		),
	)
}

// PageProgressBar renders a slim animated top bar for page transitions and async submits.
func PageProgressBar(id string) core.Node {
	if id == "" {
		id = "ui-page-loader"
	}
	return core.H("div", core.Attrs{"id": id, "class": "ui-page-loader", "aria-hidden": "true"},
		core.H("div", core.Attrs{"class": "ui-page-loader-bar"}),
	)
}

// ProgressRingProps configures a pure-SVG circular ProgressRing with optional word status label.
type ProgressRingProps struct {
	Percent   int
	WordLabel string // e.g. "Almost Complete", "Verified Complete", "Starter"
	SubLabel  string // e.g. "Add Bank & Nominee to reach 100%"
	Size      int    // px, default 96
	Stroke    int    // px, default 9
	Tone      core.Tone
}

// ProgressRing renders an animated pure-SVG circular progress ring alongside readable word status.
func ProgressRing(p ProgressRingProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		pct := p.Percent
		if pct < 0 {
			pct = 0
		} else if pct > 100 {
			pct = 100
		}
		sz := p.Size
		if sz <= 0 {
			sz = 96
		}
		sw := p.Stroke
		if sw <= 0 {
			sw = 9
		}
		tone := p.Tone
		if tone == "" {
			tone = core.TonePrimary
		}
		r := float64(sz-sw) / 2.0
		circ := 2.0 * math.Pi * r
		offset := circ * (1.0 - float64(pct)/100.0)
		cx := float64(sz) / 2.0

		svg := core.Raw(fmt.Sprintf(
			`<svg class="ui-ring-svg" width="%d" height="%d" viewBox="0 0 %d %d" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow="%d">`+
				`<circle class="ui-ring-track" cx="%.2f" cy="%.2f" r="%.2f" stroke-width="%d" fill="none"></circle>`+
				`<circle class="ui-ring-fill" cx="%.2f" cy="%.2f" r="%.2f" stroke-width="%d" fill="none" stroke-linecap="round" stroke-dasharray="%.2f" stroke-dashoffset="%.2f" transform="rotate(-90 %.2f %.2f)"></circle>`+
				`<text class="ui-ring-text" x="50%%" y="50%%" dominant-baseline="central" text-anchor="middle">%s</text>`+
				`</svg>`,
			sz, sz, sz, sz, pct,
			cx, cx, r, sw,
			cx, cx, r, sw, circ, offset, cx, cx,
			ctx.Digits(fmt.Sprintf("%d%%", pct)),
		))

		if p.WordLabel == "" && p.SubLabel == "" {
			return core.H("span", core.Attrs{"class": core.Classes("ui-ring-wrap", "ui-tone-"+string(tone))}, svg).Render(ctx)
		}
		return core.H("div", core.Attrs{"class": core.Classes("ui-ring-wrap", "ui-tone-"+string(tone))},
			svg,
			core.H("div", core.Attrs{"class": "ui-ring-copy"},
				core.If(p.WordLabel != "", core.H("div", core.Attrs{"class": "ui-ring-word"}, core.Text(p.WordLabel))),
				core.If(p.SubLabel != "", core.H("div", core.Attrs{"class": "ui-ring-sub"}, core.Text(p.SubLabel))),
			),
		).Render(ctx)
	})
}

// MilestoneStep represents one step in a ProgressMilestones track.
type MilestoneStep struct {
	Label  string
	Detail string
	Done   bool
	Active bool
}

// ProgressMilestones renders a visual horizontal milestone checklist track.
func ProgressMilestones(steps []MilestoneStep) core.Node {
	var nodes []core.Node
	for i, s := range steps {
		cls := "ui-ms-step"
		badgeTxt := fmt.Sprintf("%d", i+1)
		if s.Done {
			cls += " is-done"
			badgeTxt = "✓"
		} else if s.Active {
			cls += " is-active"
		}
		nodes = append(nodes, core.H("div", core.Attrs{"class": cls},
			core.H("span", core.Attrs{"class": "ui-ms-dot", "aria-hidden": "true"}, core.Text(badgeTxt)),
			core.H("span", core.Attrs{"class": "ui-ms-copy"},
				core.H("span", core.Attrs{"class": "ui-ms-label"}, core.Text(s.Label)),
				core.If(s.Detail != "", core.H("span", core.Attrs{"class": "ui-ms-detail"}, core.Text(s.Detail))),
			),
		))
	}
	return core.H("div", core.Attrs{"class": "ui-ms-track", "role": "list"}, nodes...)
}
