package layout

import (
	"fmt"

	"github.com/narayane88/GoUILib/v4/core"
)

// BentoItem describes one cell in an asymmetric BentoGrid.
type BentoItem struct {
	Span    int // column span (1 or 2)
	Title   string
	Meta    string
	Content core.Node
	Accent  bool
	Class   string
}

// BentoGrid renders an asymmetric editorial bento grid (avoids monotonous equal card grids).
func BentoGrid(cols int, items []BentoItem) core.Node {
	if cols < 2 {
		cols = 3
	}
	cells := make([]core.Node, 0, len(items))
	for _, it := range items {
		span := it.Span
		if span < 1 {
			span = 1
		}
		if span > cols {
			span = cols
		}
		cls := core.Classes("ui-bento-cell", fmt.Sprintf("ui-bento-span-%d", span), it.Class)
		if it.Accent {
			cls = core.Classes(cls, "is-accent")
		}
		var kids []core.Node
		if it.Title != "" || it.Meta != "" {
			kids = append(kids, core.H("div", core.Attrs{"class": "ui-bento-head"},
				core.If(it.Title != "", core.H("h3", core.Attrs{"class": "ui-bento-title"}, core.Text(it.Title))),
				core.If(it.Meta != "", core.H("span", core.Attrs{"class": "ui-bento-meta"}, core.Text(it.Meta))),
			))
		}
		if it.Content != nil {
			kids = append(kids, core.H("div", core.Attrs{"class": "ui-bento-body"}, it.Content))
		}
		cells = append(cells, core.H("article", core.Attrs{"class": cls}, kids...))
	}
	return core.H("div", core.Attrs{
		"class": "ui-bento-grid",
		"style": core.Style("grid-template-columns", fmt.Sprintf("repeat(%d, minmax(0, 1fr))", cols)),
	}, cells...)
}

// LedgerRow represents one hairline-ruled specification/feature row in a FeatureLedger.
type LedgerRow struct {
	Index  string // e.g. "01", "02" (automatically converted to Devanagari digits when enabled)
	Title  string
	Detail string
	Meta   string
}

// FeatureLedger renders a clean, hairline-ruled editorial ledger (alternative to icon-box grids).
func FeatureLedger(rows []LedgerRow) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		items := make([]core.Node, 0, len(rows))
		for i, r := range rows {
			idx := r.Index
			if idx == "" {
				idx = fmt.Sprintf("%02d", i+1)
			}
			items = append(items, core.H("div", core.Attrs{"class": "ui-ledger-row"},
				core.H("span", core.Attrs{"class": "ui-ledger-idx"}, core.Text(ctx.Digits(idx))),
				core.H("div", core.Attrs{"class": "ui-ledger-main"},
					core.H("div", core.Attrs{"class": "ui-ledger-title"}, core.Text(r.Title)),
					core.If(r.Detail != "", core.H("p", core.Attrs{"class": "ui-ledger-detail"}, core.Text(r.Detail))),
				),
				core.If(r.Meta != "", core.H("span", core.Attrs{"class": "ui-ledger-meta"}, core.Text(ctx.Digits(r.Meta)))),
			))
		}
		return core.H("div", core.Attrs{"class": "ui-ledger", "role": "list"}, items...).Render(ctx)
	})
}

// StripMetric represents one tabular metric in a hairline-divided MetricStrip.
type StripMetric struct {
	Label string
	Value string
	Note  string
}

// MetricStrip renders a crisp horizontal band of tabular numbers separated by hairline rules (no boxed card clutter).
func MetricStrip(metrics []StripMetric) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		cells := make([]core.Node, 0, len(metrics))
		for _, m := range metrics {
			cells = append(cells, core.H("div", core.Attrs{"class": "ui-metric-cell"},
				core.H("div", core.Attrs{"class": "ui-metric-value"}, core.Text(ctx.Digits(m.Value))),
				core.H("div", core.Attrs{"class": "ui-metric-label"}, core.Text(m.Label)),
				core.If(m.Note != "", core.H("div", core.Attrs{"class": "ui-metric-note"}, core.Text(m.Note))),
			))
		}
		return core.H("div", core.Attrs{"class": "ui-metric-strip"}, cells...).Render(ctx)
	})
}

// SplitStudio renders an editorial asymmetric two-column layout with a sticky left meta rail.
func SplitStudio(rail, main core.Node) core.Node {
	return core.H("div", core.Attrs{"class": "ui-split-studio"},
		core.H("aside", core.Attrs{"class": "ui-studio-rail"}, rail),
		core.H("div", core.Attrs{"class": "ui-studio-main"}, main),
	)
}

// Specimen renders a framed material/typography specimen surface with label caption.
func Specimen(caption string, content core.Node) core.Node {
	return core.H("figure", core.Attrs{"class": "ui-specimen"},
		core.If(caption != "", core.H("figcaption", core.Attrs{"class": "ui-specimen-cap"}, core.Text(caption))),
		core.H("div", core.Attrs{"class": "ui-specimen-body"}, content),
	)
}
