package composite

import (
	"fmt"
	"math"
	"time"

	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/icons"
)

// InvoiceItem describes a single billed line item on a GST invoice.
type InvoiceItem struct {
	Description string
	HSN         string
	Qty         int
	Rate        float64
}

// InvoiceProps configures a print-ready Indian GST invoice card.
type InvoiceProps struct {
	Number      string
	Date        string
	SellerName  string
	SellerGSTIN string
	SellerAddr  string
	BuyerName   string
	BuyerGSTIN  string
	BuyerAddr   string
	Items       []InvoiceItem
	GSTRate     float64 // e.g. 18 for 18% GST
	InterState  bool    // true => IGST, false => CGST + SGST split
	UPIID       string  // optional UPI handle displayed alongside QR slot
	Note        string
}

func formatInvoiceINR(v float64, dev bool) string {
	return i18n.FormatINR(int64(math.Round(v)), dev)
}

// InvoiceCard renders a crisp, print-ready Indian GST invoice with INR formatting,
// automatic CGST/SGST or IGST tax calculation, GSTIN headers, and a UPI QR payment slot.
func InvoiceCard(p InvoiceProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		var sub float64
		rows := make([]core.Node, 0, len(p.Items))
		for _, it := range p.Items {
			qty := it.Qty
			if qty <= 0 {
				qty = 1
			}
			line := float64(qty) * it.Rate
			sub += line
			rows = append(rows, core.H("tr", nil,
				core.H("td", nil, core.Text(it.Description)),
				core.H("td", core.Attrs{"class": "ui-inv-num"}, core.Text(ctx.Digits(it.HSN))),
				core.H("td", core.Attrs{"class": "ui-inv-num"}, core.Text(ctx.Digits(fmt.Sprintf("%d", qty)))),
				core.H("td", core.Attrs{"class": "ui-inv-num"}, core.Text(formatInvoiceINR(it.Rate, ctx.DevanagariDigits))),
				core.H("td", core.Attrs{"class": "ui-inv-num"}, core.Text(formatInvoiceINR(line, ctx.DevanagariDigits))),
			))
		}
		gstRate := p.GSTRate
		if gstRate < 0 {
			gstRate = 0
		}
		tax := sub * (gstRate / 100.0)
		total := sub + tax

		var taxRows []core.Node
		taxRows = append(taxRows, core.H("div", core.Attrs{"class": "ui-inv-total-row"},
			core.H("span", nil, core.Text(ctx.T("inv.subtotal", "Subtotal"))),
			core.H("span", nil, core.Text(formatInvoiceINR(sub, ctx.DevanagariDigits))),
		))
		if p.InterState {
			taxRows = append(taxRows, core.H("div", core.Attrs{"class": "ui-inv-total-row"},
				core.H("span", nil, core.Text(fmt.Sprintf("IGST (%s%%)", ctx.Digits(fmt.Sprintf("%.0f", gstRate))))),
				core.H("span", nil, core.Text(formatInvoiceINR(tax, ctx.DevanagariDigits))),
			))
		} else {
			half := gstRate / 2.0
			halfAmt := tax / 2.0
			taxRows = append(taxRows,
				core.H("div", core.Attrs{"class": "ui-inv-total-row"},
					core.H("span", nil, core.Text(fmt.Sprintf("CGST (%s%%)", ctx.Digits(fmt.Sprintf("%.1f", half))))),
					core.H("span", nil, core.Text(formatInvoiceINR(halfAmt, ctx.DevanagariDigits))),
				),
				core.H("div", core.Attrs{"class": "ui-inv-total-row"},
					core.H("span", nil, core.Text(fmt.Sprintf("SGST (%s%%)", ctx.Digits(fmt.Sprintf("%.1f", half))))),
					core.H("span", nil, core.Text(formatInvoiceINR(halfAmt, ctx.DevanagariDigits))),
				),
			)
		}
		taxRows = append(taxRows, core.H("div", core.Attrs{"class": "ui-inv-total-row is-grand"},
			core.H("span", nil, core.Text(ctx.T("inv.total", "Grand Total"))),
			core.H("span", nil, core.Text(formatInvoiceINR(total, ctx.DevanagariDigits))),
		))

		qrSlot := core.If(p.UPIID != "", core.H("div", core.Attrs{"class": "ui-inv-qr"},
			core.H("span", core.Attrs{"class": "ui-inv-qr-box", "aria-hidden": "true"}, icons.Render(icons.QrUpi, icons.Options{PixelSize: 44})),
			core.H("div", core.Attrs{"class": "ui-imenu-text"},
				core.H("span", core.Attrs{"class": "ui-inv-qr-label"}, core.Text(ctx.T("inv.payUPI", "Scan & Pay via UPI"))),
				core.H("code", core.Attrs{"class": "ui-code"}, core.Text(p.UPIID)),
			),
		))

		return core.H("article", core.Attrs{"class": "ui-invoice"},
			core.H("div", core.Attrs{"class": "ui-inv-head"},
				core.H("div", nil,
					core.H("div", core.Attrs{"class": "ui-inv-brand"}, core.Text(p.SellerName)),
					core.If(p.SellerGSTIN != "", core.H("div", core.Attrs{"class": "ui-caption"}, core.Text("GSTIN: "+p.SellerGSTIN))),
					core.If(p.SellerAddr != "", core.H("div", core.Attrs{"class": "ui-caption"}, core.Text(p.SellerAddr))),
				),
				core.H("div", core.Attrs{"class": "ui-inv-meta"},
					core.H("div", core.Attrs{"class": "ui-inv-tag"}, core.Text(ctx.T("inv.taxInvoice", "Tax Invoice"))),
					core.H("div", core.Attrs{"class": "ui-inv-no"}, core.Text(ctx.Digits(p.Number))),
					core.If(p.Date != "", core.H("div", core.Attrs{"class": "ui-caption"}, core.Text(ctx.Digits(p.Date)))),
				),
			),
			core.H("div", core.Attrs{"class": "ui-inv-billto"},
				core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(ctx.T("inv.billTo", "Bill To"))),
				core.H("strong", nil, core.Text(p.BuyerName)),
				core.If(p.BuyerGSTIN != "", core.H("span", core.Attrs{"class": "ui-caption"}, core.Text("GSTIN: "+p.BuyerGSTIN))),
				core.If(p.BuyerAddr != "", core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(p.BuyerAddr))),
			),
			core.H("div", core.Attrs{"class": "ui-table-wrap"},
				core.H("table", core.Attrs{"class": "ui-table ui-inv-table"},
					core.H("thead", nil, core.H("tr", nil,
						core.H("th", core.Attrs{"scope": "col"}, core.Text(ctx.T("inv.item", "Item"))),
						core.H("th", core.Attrs{"scope": "col", "class": "ui-inv-num"}, core.Text("HSN")),
						core.H("th", core.Attrs{"scope": "col", "class": "ui-inv-num"}, core.Text(ctx.T("inv.qty", "Qty"))),
						core.H("th", core.Attrs{"scope": "col", "class": "ui-inv-num"}, core.Text(ctx.T("inv.rate", "Rate"))),
						core.H("th", core.Attrs{"scope": "col", "class": "ui-inv-num"}, core.Text(ctx.T("inv.amount", "Amount"))),
					)),
					core.H("tbody", nil, rows...),
				),
			),
			core.H("div", core.Attrs{"class": "ui-inv-foot"},
				core.IfElse(qrSlot != nil, qrSlot, core.H("div", nil, core.If(p.Note != "", core.H("p", core.Attrs{"class": "ui-caption"}, core.Text(p.Note))))),
				core.H("div", core.Attrs{"class": "ui-inv-totals"}, taxRows...),
			),
		).Render(ctx)
	})
}

// ChatMessage represents a single bubble inside ChatThread.
type ChatMessage struct {
	Sender    string
	Text      string
	Time      string
	Outgoing  bool
	Delivered bool
	Read      bool
	MediaTag  string   // optional media label e.g. "Image", "PDF", "Voice"
	MediaURL  string   // optional sanitized preview/download link
	Buttons   []string // optional interactive quick-reply button labels
}

// ChatThreadProps configures a support / WhatsApp-style conversation view.
type ChatThreadProps struct {
	Title    string
	Subtitle string
	Messages []ChatMessage
	Typing   bool
	SSEURL   string // optional live SSE URL to stream updates into the thread
}

// ChatThread renders responsive incoming/outgoing message bubbles with read-receipt ticks
// and an optional live typing indicator.
func ChatThread(p ChatThreadProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		bubbles := make([]core.Node, 0, len(p.Messages)+1)
		for _, m := range p.Messages {
			cls := "ui-chat-row"
			if m.Outgoing {
				cls = core.Classes(cls, "is-out")
			}
			var tick core.Node
			if m.Outgoing && (m.Delivered || m.Read) {
				tCls := "ui-chat-tick"
				if m.Read {
					tCls = core.Classes(tCls, "is-read")
				}
				ic := icons.Check
				if m.Read || m.Delivered {
					ic = icons.CheckDouble
				}
				tick = core.H("span", core.Attrs{"class": tCls, "aria-label": "Read"}, icons.Render(ic, icons.Options{Size: core.SizeXS}))
			}
			var mediaNode core.Node
			if m.MediaTag != "" {
				if safe := core.SafeURL(m.MediaURL); safe != "" {
					mediaNode = core.H("a", core.Attrs{"class": "ui-chat-media", "href": safe, "target": "_blank", "rel": "noopener noreferrer"},
						icons.Render(icons.FileText, icons.Options{Size: core.SizeXS}),
						core.Text(m.MediaTag),
					)
				} else {
					mediaNode = core.H("div", core.Attrs{"class": "ui-chat-media"},
						icons.Render(icons.FileText, icons.Options{Size: core.SizeXS}),
						core.Text(m.MediaTag),
					)
				}
			}
			var btnsNode core.Node
			if len(m.Buttons) > 0 {
				pills := make([]core.Node, 0, len(m.Buttons))
				for _, b := range m.Buttons {
					pills = append(pills, core.H("span", core.Attrs{"class": "ui-chat-btn-pill"}, core.Text(b)))
				}
				btnsNode = core.H("div", core.Attrs{"class": "ui-chat-buttons"}, pills...)
			}
			bubbles = append(bubbles, core.H("div", core.Attrs{"class": cls},
				core.H("div", core.Attrs{"class": "ui-chat-bubble"},
					core.If(m.Sender != "" && !m.Outgoing, core.H("div", core.Attrs{"class": "ui-chat-sender"}, core.Text(m.Sender))),
					mediaNode,
					core.If(m.Text != "", core.H("div", core.Attrs{"class": "ui-chat-text"}, core.Text(m.Text))),
					btnsNode,
					core.H("div", core.Attrs{"class": "ui-chat-meta"},
						core.If(m.Time != "", core.H("span", nil, core.Text(ctx.Digits(m.Time)))),
						tick,
					),
				),
			))
		}
		if p.Typing {
			bubbles = append(bubbles, core.H("div", core.Attrs{"class": "ui-chat-row"},
				core.H("div", core.Attrs{"class": "ui-chat-bubble ui-chat-typing", "aria-label": ctx.T("chat.typing", "Typing...")},
					core.H("span", nil), core.H("span", nil), core.H("span", nil),
				),
			))
		}
		bodyAttrs := core.Attrs{"class": "ui-chat-body", "role": "log", "aria-live": "polite"}
		if p.SSEURL != "" {
			bodyAttrs["data-ui-sse-url"] = p.SSEURL
		}
		return core.H("div", core.Attrs{"class": "ui-chat"},
			core.If(p.Title != "", core.H("div", core.Attrs{"class": "ui-chat-header"},
				core.H("div", core.Attrs{"class": "ui-imenu-text"},
					core.H("strong", nil, core.Text(p.Title)),
					core.If(p.Subtitle != "", core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(p.Subtitle))),
				),
			)),
			core.H("div", bodyAttrs, bubbles...),
		).Render(ctx)
	})
}

// KanbanCard represents one task card inside a KanbanColumn.
type KanbanCard struct {
	Title    string
	Tag      string
	TagTone  core.Tone
	Assignee string
	Meta     string
}

// KanbanColumn groups cards under a status column.
type KanbanColumn struct {
	Title string
	Tone  core.Tone
	Cards []KanbanCard
}

// KanbanBoard renders responsive status columns that swipe smoothly on narrow phones.
func KanbanBoard(id string, columns []KanbanColumn) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-kanban"
		}
		cols := make([]core.Node, 0, len(columns))
		for _, col := range columns {
			cards := make([]core.Node, 0, len(col.Cards))
			for _, c := range col.Cards {
				tone := c.TagTone
				if tone == "" {
					tone = core.TonePrimary
				}
				cards = append(cards, core.H("article", core.Attrs{"class": "ui-kanban-card"},
					core.If(c.Tag != "", core.H("span", core.Attrs{"class": core.Classes("ui-badge ui-badge-soft ui-badge-sm", "ui-tone-"+string(tone))}, core.Text(c.Tag))),
					core.H("div", core.Attrs{"class": "ui-kanban-card-title"}, core.Text(c.Title)),
					core.If(c.Assignee != "" || c.Meta != "", core.H("div", core.Attrs{"class": "ui-kanban-card-foot"},
						core.If(c.Assignee != "", core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(c.Assignee))),
						core.If(c.Meta != "", core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(ctx.Digits(c.Meta)))),
					)),
				))
			}
			cols = append(cols, core.H("section", core.Attrs{"class": "ui-kanban-col", "aria-label": col.Title},
				core.H("div", core.Attrs{"class": "ui-kanban-col-head"},
					core.H("strong", nil, core.Text(col.Title)),
					core.H("span", core.Attrs{"class": "ui-kanban-count"}, core.Text(ctx.Digits(fmt.Sprintf("%d", len(col.Cards))))),
				),
				core.H("div", core.Attrs{"class": "ui-kanban-cards"}, cards...),
			))
		}
		return core.H("div", core.Attrs{"id": id, "class": "ui-kanban"}, cols...).Render(ctx)
	})
}

// RelativeTime formats a timestamp as localized relative age ("2m ago" / "२ मिनिटांपूर्वी" / "२ मिनट पहले").
func RelativeTime(t time.Time) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		diff := time.Since(t)
		if diff < 0 {
			diff = 0
		}
		var out string
		switch {
		case diff < time.Minute:
			out = ctx.T("time.justNow", "Just now")
		case diff < time.Hour:
			n := int(diff.Minutes())
			out = fmt.Sprintf("%s %s", ctx.Digits(fmt.Sprintf("%d", n)), ctx.T("time.minsAgo", "m ago"))
		case diff < 24*time.Hour:
			n := int(diff.Hours())
			out = fmt.Sprintf("%s %s", ctx.Digits(fmt.Sprintf("%d", n)), ctx.T("time.hoursAgo", "h ago"))
		default:
			n := int(diff.Hours() / 24)
			out = fmt.Sprintf("%s %s", ctx.Digits(fmt.Sprintf("%d", n)), ctx.T("time.daysAgo", "d ago"))
		}
		return core.H("time", core.Attrs{"class": "ui-reltime", "datetime": t.UTC().Format(time.RFC3339)}, core.Text(out)).Render(ctx)
	})
}

// CountdownTimer renders a pure-JS live countdown pill (e.g. OTP resend, flash sale, SLA timer).
func CountdownTimer(id string, seconds int, label string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-countdown"
		}
		if seconds < 0 {
			seconds = 0
		}
		mm := seconds / 60
		ss := seconds % 60
		return core.H("span", core.Attrs{
			"id":                id,
			"class":             "ui-countdown",
			"data-ui-countdown": fmt.Sprintf("%d", seconds),
			"aria-live":         "off",
		},
			icons.Render(icons.Clock, icons.Options{Size: core.SizeXS}),
			core.If(label != "", core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(label+" "))),
			core.H("strong", core.Attrs{"class": "ui-countdown-val"}, core.Text(ctx.Digits(fmt.Sprintf("%02d:%02d", mm, ss)))),
		).Render(ctx)
	})
}

// TourStep defines one step of a lightweight SpotlightTour onboarding sequence.
type TourStep struct {
	TargetSelector string // CSS selector of element to highlight
	Title          string
	Body           string
}

// SpotlightTour renders a lightweight, keyboard-accessible onboarding overlay that stages
// focus on real buttons without any external tour library.
func SpotlightTour(id string, steps []TourStep) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if id == "" {
			id = "ui-tour"
		}
		if len(steps) == 0 {
			return ""
		}
		panels := make([]core.Node, 0, len(steps))
		for i, s := range steps {
			pa := core.Attrs{
				"class":            "ui-tour-step",
				"data-tour-step":   fmt.Sprintf("%d", i),
				"data-tour-target": s.TargetSelector,
			}
			if i > 0 {
				pa["hidden"] = core.BoolAttrValue
			}
			panels = append(panels, core.H("div", pa,
				core.H("div", core.Attrs{"class": "ui-caption"}, core.Text(fmt.Sprintf("%s / %s", ctx.Digits(fmt.Sprintf("%d", i+1)), ctx.Digits(fmt.Sprintf("%d", len(steps)))))),
				core.H("h4", core.Attrs{"class": "ui-tour-title"}, core.Text(s.Title)),
				core.H("p", core.Attrs{"class": "ui-tour-body"}, core.Text(s.Body)),
			))
		}
		return core.H("div", core.Attrs{
			"id":               id,
			"class":            "ui-tour",
			"data-ui-tour":     id,
			"data-tour-total":  fmt.Sprintf("%d", len(steps)),
			"data-tour-cur":    "0",
			"role":             "dialog",
			"aria-label":       ctx.T("tour.title", "Guided Tour"),
			"hidden":           core.BoolAttrValue,
		},
			core.H("div", core.Attrs{"class": "ui-tour-card"},
				core.Fragment(panels...),
				core.H("div", core.Attrs{"class": "ui-tour-actions"},
					core.H("button", core.Attrs{"type": "button", "class": "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-xs", "data-tour-close": id}, core.Text(ctx.T("tour.skip", "Skip"))),
					core.H("button", core.Attrs{"type": "button", "class": "ui-btn ui-btn-solid ui-tone-primary ui-btn-xs", "data-tour-next": id}, core.Text(ctx.T("action.next", "Next"))),
				),
			),
		).Render(ctx)
	})
}
