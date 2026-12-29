package data

import (
	"fmt"
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// Column describes a Table column definition.
type Column struct {
	Header string
	Align  string // left, center, right
	Width  string
}

// TableProps configures a responsive, themed data Table.
type TableProps struct {
	Columns       []Column
	Rows          [][]core.Node
	Striped       bool
	Compact       bool
	StackOnMobile bool // transforms rows into labeled key-value cards on phones (< 640px)
	EmptyText     string
	Caption       string
}

// Table renders a styled responsive HTML table with optional striping, empty state,
// and opt-in stacked card layout on mobile phones.
func Table(p TableProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		cls := "ui-table"
		if p.Striped {
			cls = core.Classes(cls, "is-striped")
		}
		if p.Compact {
			cls = core.Classes(cls, "is-compact")
		}
		if p.StackOnMobile {
			cls = core.Classes(cls, "is-stack-mobile")
		}
		ths := make([]core.Node, 0, len(p.Columns))
		for _, col := range p.Columns {
			a := core.Attrs{"scope": "col", "style": core.Style("text-align", col.Align, "width", col.Width)}
			ths = append(ths, core.H("th", a, core.Text(col.Header)))
		}
		var trs []core.Node
		if len(p.Rows) == 0 {
			msg := p.EmptyText
			if msg == "" {
				msg = ctx.T("table.empty", "No data available")
			}
			trs = append(trs, core.H("tr", nil,
				core.H("td", core.Attrs{"colspan": fmt.Sprintf("%d", max(1, len(p.Columns))), "class": "ui-table-empty"}, core.Text(msg)),
			))
		} else {
			for _, row := range p.Rows {
				tds := make([]core.Node, 0, len(row))
				for i, cell := range row {
					align := ""
					label := ""
					if i < len(p.Columns) {
						align = p.Columns[i].Align
						label = p.Columns[i].Header
					}
					tdAttrs := core.Attrs{"style": core.Style("text-align", align)}
					if p.StackOnMobile && label != "" {
						tdAttrs["data-label"] = label
					}
					tds = append(tds, core.H("td", tdAttrs, cell))
				}
				trs = append(trs, core.H("tr", nil, tds...))
			}
		}
		var tblKids []core.Node
		if p.Caption != "" {
			tblKids = append(tblKids, core.H("caption", core.Attrs{"class": "ui-sr-only"}, core.Text(p.Caption)))
		}
		tblKids = append(tblKids,
			core.H("thead", nil, core.H("tr", nil, ths...)),
			core.H("tbody", nil, trs...),
		)
		return core.H("div", core.Attrs{"class": "ui-table-wrap"},
			core.H("table", core.Attrs{"class": cls}, tblKids...),
		).Render(ctx)
	})
}

// ListItem describes one row in a structured List.
type ListItem struct {
	Icon     icons.Name
	Title    string
	Subtitle string
	Trailing core.Node
}

// List renders a clean bordered list of items.
func List(items []ListItem) core.Node {
	nodes := make([]core.Node, 0, len(items))
	for _, it := range items {
		var kids []core.Node
		if it.Icon != "" {
			kids = append(kids, core.H("span", core.Attrs{"class": "ui-list-icon"}, icons.Render(it.Icon, icons.Options{Size: core.SizeSM})))
		}
		kids = append(kids, core.H("div", core.Attrs{"class": "ui-list-body"},
			core.H("div", core.Attrs{"class": "ui-list-title"}, core.Text(it.Title)),
			core.If(it.Subtitle != "", core.H("div", core.Attrs{"class": "ui-list-subtitle"}, core.Text(it.Subtitle))),
		))
		if it.Trailing != nil {
			kids = append(kids, core.H("div", core.Attrs{"class": "ui-list-trailing"}, it.Trailing))
		}
		nodes = append(nodes, core.H("li", core.Attrs{"class": "ui-list-item"}, kids...))
	}
	return core.H("ul", core.Attrs{"class": "ui-list"}, nodes...)
}

// DescPair represents a key-value row in DescriptionList.
type DescPair struct {
	Key   string
	Value string
}

// DescriptionList renders a clean key-value metadata grid.
func DescriptionList(pairs []DescPair) core.Node {
	nodes := make([]core.Node, 0, len(pairs))
	for _, p := range pairs {
		nodes = append(nodes, core.H("div", core.Attrs{"class": "ui-dl-row"},
			core.H("dt", core.Attrs{"class": "ui-dl-dt"}, core.Text(p.Key)),
			core.H("dd", core.Attrs{"class": "ui-dl-dd"}, core.Text(p.Value)),
		))
	}
	return core.H("dl", core.Attrs{"class": "ui-dl"}, nodes...)
}

// AccordionItem defines one collapsible section.
type AccordionItem struct {
	Title   string
	Content core.Node
	Open    bool
}

// Accordion renders accessible native <details>/<summary> collapsible panels.
func Accordion(items []AccordionItem) core.Node {
	nodes := make([]core.Node, 0, len(items))
	for _, it := range items {
		da := core.Attrs{"class": "ui-acc-item"}
		da.SetBool("open", it.Open)
		nodes = append(nodes, core.H("details", da,
			core.H("summary", core.Attrs{"class": "ui-acc-trigger"},
				core.H("span", nil, core.Text(it.Title)),
				icons.Render(icons.ChevronDown, icons.Options{Size: core.SizeSM, Class: "ui-acc-chevron"}),
			),
			core.H("div", core.Attrs{"class": "ui-acc-body"}, it.Content),
		))
	}
	return core.H("div", core.Attrs{"class": "ui-accordion"}, nodes...)
}

// TimelineItem represents one event in a vertical Timeline.
type TimelineItem struct {
	Title       string
	Time        string
	Description string
	Icon        icons.Name
	Tone        core.Tone
}

// Timeline renders a vertical activity feed.
func Timeline(items []TimelineItem) core.Node {
	nodes := make([]core.Node, 0, len(items))
	for _, it := range items {
		tone := it.Tone
		if tone == "" {
			tone = core.TonePrimary
		}
		ic := it.Icon
		if ic == "" {
			ic = icons.Dot
		}
		nodes = append(nodes, core.H("div", core.Attrs{"class": "ui-timeline-item"},
			core.H("div", core.Attrs{"class": core.Classes("ui-timeline-node", "ui-tone-"+string(tone))},
				icons.Render(ic, icons.Options{Size: core.SizeXS}),
			),
			core.H("div", core.Attrs{"class": "ui-timeline-content"},
				core.H("div", core.Attrs{"class": "ui-timeline-top"},
					core.H("span", core.Attrs{"class": "ui-timeline-title"}, core.Text(it.Title)),
					core.If(it.Time != "", core.H("span", core.Attrs{"class": "ui-timeline-time"}, core.Text(it.Time))),
				),
				core.If(it.Description != "", core.H("p", core.Attrs{"class": "ui-timeline-desc"}, core.Text(it.Description))),
			),
		))
	}
	return core.H("div", core.Attrs{"class": "ui-timeline"}, nodes...)
}

// Sparkline renders a crisp inline SVG area/line sparkline using theme primary color.
func Sparkline(values []float64, width, height int, tone core.Tone) core.Node {
	if len(values) < 2 {
		return nil
	}
	if width <= 0 {
		width = 120
	}
	if height <= 0 {
		height = 36
	}
	if tone == "" {
		tone = core.TonePrimary
	}
	minV, maxV := values[0], values[0]
	for _, v := range values[1:] {
		if v < minV {
			minV = v
		}
		if v > maxV {
			maxV = v
		}
	}
	rng := maxV - minV
	if rng == 0 {
		rng = 1
	}
	var pts []string
	pad := 3.0
	w := float64(width) - pad*2
	h := float64(height) - pad*2
	for i, v := range values {
		x := pad + (float64(i)/float64(len(values)-1))*w
		y := pad + (1.0-(v-minV)/rng)*h
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
	}
	svg := fmt.Sprintf(`<svg class="ui-sparkline ui-tone-%s" width="%d" height="%d" viewBox="0 0 %d %d" fill="none" aria-hidden="true"><polyline points="%s" stroke="currentColor" stroke-width="2" stroke-linecap="round" stroke-linejoin="round"/></svg>`,
		tone, width, height, width, height, strings.Join(pts, " "))
	return core.Raw(svg)
}

// CalendarMonth renders a compact localized month grid (supports en, hi, mr weekdays & digits).
func CalendarMonth(year, month, startWeekday, daysInMonth, highlightDay int) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		mName := ctx.T(fmt.Sprintf("month.%d", month), fmt.Sprintf("Month %d", month))
		header := core.H("div", core.Attrs{"class": "ui-cal-header"},
			core.H("span", core.Attrs{"class": "ui-cal-title"}, core.Text(mName+" "+ctx.Digits(fmt.Sprintf("%d", year)))),
		)
		var wk []core.Node
		for d := 0; d < 7; d++ {
			wk = append(wk, core.H("div", core.Attrs{"class": "ui-cal-weekday"}, core.Text(ctx.T(fmt.Sprintf("weekday.%d", d), ""))))
		}
		var cells []core.Node
		for i := 0; i < startWeekday; i++ {
			cells = append(cells, core.H("div", core.Attrs{"class": "ui-cal-cell is-empty"}))
		}
		for day := 1; day <= daysInMonth; day++ {
			cls := "ui-cal-cell"
			if day == highlightDay {
				cls = core.Classes(cls, "is-today")
			}
			cells = append(cells, core.H("div", core.Attrs{"class": cls}, core.Text(ctx.Digits(fmt.Sprintf("%d", day)))))
		}
		return core.H("div", core.Attrs{"class": "ui-calendar"},
			header,
			core.H("div", core.Attrs{"class": "ui-cal-grid"}, append(wk, cells...)...),
		).Render(ctx)
	})
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
