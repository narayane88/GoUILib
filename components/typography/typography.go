package typography

import (
	"fmt"
	"strings"
	"unicode/utf8"

	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// Heading renders h1..h6 with themed typography and Devanagari-safe line height.
func Heading(level int, text string, extraClass ...string) core.Node {
	if level < 1 {
		level = 1
	} else if level > 6 {
		level = 6
	}
	tag := fmt.Sprintf("h%d", level)
	cls := core.Classes("ui-heading", "ui-"+tag, strings.Join(extraClass, " "))
	return core.H(tag, core.Attrs{"class": cls}, core.Text(text))
}

// Text renders a styled paragraph or inline span.
func Text(s string, class ...string) core.Node {
	return core.H("p", core.Attrs{"class": core.Classes("ui-text", strings.Join(class, " "))}, core.Text(s))
}

// Muted renders secondary muted helper text.
func Muted(s string) core.Node {
	return core.H("p", core.Attrs{"class": "ui-text ui-text-muted"}, core.Text(s))
}

// Caption renders compact metadata caption text.
func Caption(s string) core.Node {
	return core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(s))
}

// Label renders a form label element.
func Label(forID, text string, required bool) core.Node {
	kids := []core.Node{core.Text(text)}
	if required {
		kids = append(kids, core.H("span", core.Attrs{"class": "ui-required", "aria-hidden": "true"}, core.Text(" *")))
	}
	return core.H("label", core.Attrs{"for": forID, "class": "ui-label"}, kids...)
}

// Code renders inline monospace code.
func Code(s string) core.Node {
	return core.H("code", core.Attrs{"class": "ui-code"}, core.Text(s))
}

// CodeBlock renders a themed code snippet block with language badge and copy button.
func CodeBlock(language, code string) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		copyLabel := ctx.T("action.copy", "Copy")
		copiedLabel := ctx.T("action.copied", "Copied!")
		hdr := core.H("div", core.Attrs{"class": "ui-codeblock-header"},
			core.H("span", core.Attrs{"class": "ui-codeblock-lang"}, core.Text(language)),
			core.H("button", core.Attrs{
				"type":                 "button",
				"class":                "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-xs",
				"data-ui-copy":         code,
				"data-ui-copied-label": copiedLabel,
			},
				icons.Render(icons.Copy, icons.Options{Size: core.SizeXS}),
				core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(copyLabel)),
			),
		)
		return core.H("div", core.Attrs{"class": "ui-codeblock"},
			hdr,
			core.H("pre", nil, core.H("code", nil, core.Text(code))),
		).Render(ctx)
	})
}

// Blockquote renders a styled quotation with optional attribution.
func Blockquote(quote, cite string) core.Node {
	kids := []core.Node{core.H("p", nil, core.Text(quote))}
	if cite != "" {
		kids = append(kids, core.H("footer", core.Attrs{"class": "ui-quote-cite"}, core.Text("— "+cite)))
	}
	return core.H("blockquote", core.Attrs{"class": "ui-blockquote"}, kids...)
}

// Kbd renders a keyboard shortcut cap (e.g., Ctrl, K).
func Kbd(keys ...string) core.Node {
	nodes := make([]core.Node, 0, len(keys))
	for _, k := range keys {
		nodes = append(nodes, core.H("kbd", core.Attrs{"class": "ui-kbd"}, core.Text(k)))
	}
	return core.H("span", core.Attrs{"class": "ui-kbd-group"}, nodes...)
}

// BadgeVariant controls badge fill style.
type BadgeVariant string

const (
	BadgeSoft    BadgeVariant = "soft"
	BadgeSolid   BadgeVariant = "solid"
	BadgeOutline BadgeVariant = "outline"
)

// Badge renders a compact status label with optional leading dot or icon.
func Badge(label string, tone core.Tone, variant BadgeVariant, icon ...icons.Name) core.Node {
	if tone == "" {
		tone = core.TonePrimary
	}
	if variant == "" {
		variant = BadgeSoft
	}
	cls := core.Classes("ui-badge", "ui-badge-"+string(variant), "ui-tone-"+string(tone))
	var kids []core.Node
	if len(icon) > 0 && icon[0] != "" {
		kids = append(kids, icons.Render(icon[0], icons.Options{Size: core.SizeXS}))
	}
	kids = append(kids, core.Text(label))
	return core.H("span", core.Attrs{"class": cls}, kids...)
}

// DotBadge renders a status dot next to a label.
func DotBadge(label string, tone core.Tone) core.Node {
	if tone == "" {
		tone = core.ToneSuccess
	}
	return core.H("span", core.Attrs{"class": core.Classes("ui-badge ui-badge-soft", "ui-tone-"+string(tone))},
		core.H("span", core.Attrs{"class": "ui-status-dot", "aria-hidden": "true"}),
		core.Text(label),
	)
}

// Tag renders a pill-shaped category tag with optional icon and remove button.
func Tag(label string, tone core.Tone, removable bool) core.Node {
	if tone == "" {
		tone = core.ToneSecondary
	}
	kids := []core.Node{core.Text(label)}
	if removable {
		kids = append(kids, core.H("button", core.Attrs{
			"type":       "button",
			"class":      "ui-tag-close",
			"aria-label": "Remove " + label,
			"data-ui-dismiss": "parent",
		}, icons.Render(icons.X, icons.Options{Size: core.SizeXS})))
	}
	return core.H("span", core.Attrs{"class": core.Classes("ui-tag", "ui-tone-"+string(tone))}, kids...)
}

// AvatarProps configures an Avatar display.
type AvatarProps struct {
	Src    string
	Name   string
	Size   core.Size
	Status string // online, away, busy, offline
	Tone   core.Tone
}

// Avatar renders a circular user image or rune-safe initials (works for Devanagari too).
func Avatar(p AvatarProps) core.Node {
	sz := p.Size
	if sz == "" {
		sz = core.SizeMD
	}
	tone := p.Tone
	if tone == "" {
		tone = core.TonePrimary
	}
	cls := core.Classes("ui-avatar", "ui-avatar-"+string(sz), "ui-tone-"+string(tone))
	var inner core.Node
	if p.Src != "" {
		inner = core.H("img", core.Attrs{"src": core.SafeURL(p.Src), "alt": p.Name, "loading": "lazy"})
	} else {
		inner = core.H("span", core.Attrs{"class": "ui-avatar-initials"}, core.Text(initials(p.Name)))
	}
	kids := []core.Node{inner}
	if p.Status != "" {
		kids = append(kids, core.H("span", core.Attrs{
			"class":      core.Classes("ui-avatar-status", "is-"+p.Status),
			"aria-label": p.Status,
		}))
	}
	return core.H("div", core.Attrs{"class": cls, "title": p.Name}, kids...)
}

// AvatarGroup stacks multiple avatars overlapping cleanly.
func AvatarGroup(avatars ...core.Node) core.Node {
	return core.H("div", core.Attrs{"class": "ui-avatar-group"}, avatars...)
}

func initials(name string) string {
	words := strings.Fields(strings.TrimSpace(name))
	if len(words) == 0 {
		return "?"
	}
	if len(words) == 1 {
		r, _ := utf8.DecodeRuneInString(words[0])
		return strings.ToUpper(string(r))
	}
	r1, _ := utf8.DecodeRuneInString(words[0])
	r2, _ := utf8.DecodeRuneInString(words[len(words)-1])
	return strings.ToUpper(string(r1) + string(r2))
}

// StatProps configures a KPI / Stat card.
type StatProps struct {
	Label    string
	Value    string
	Delta    string
	Hint     string
	Progress int // 1..100 draws a subtle tonal progress bar at card bottom
	Positive bool
	Negative bool
	Icon     icons.Name
	Tone     core.Tone
}

// Stat renders a modern KPI metric card with tonal accent stripe, radial wash,
// tinted icon badge, trend indicator, and optional bottom micro progress bar.
func Stat(p StatProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		tone := p.Tone
		if tone == "" {
			tone = core.TonePrimary
		}
		var top []core.Node
		top = append(top, core.H("span", core.Attrs{"class": "ui-stat-label"}, core.Text(p.Label)))
		if p.Icon != "" {
			top = append(top, core.H("span", core.Attrs{"class": core.Classes("ui-stat-icon", "ui-tone-"+string(tone))},
				icons.Render(p.Icon, icons.Options{Size: core.SizeSM}),
			))
		}
		kids := []core.Node{
			core.H("div", core.Attrs{"class": "ui-stat-top"}, top...),
			core.H("div", core.Attrs{"class": "ui-stat-value"}, core.Text(ctx.Digits(p.Value))),
		}
		if p.Delta != "" {
			dCls := "ui-stat-delta"
			var ic icons.Name
			if p.Positive {
				dCls = core.Classes(dCls, "is-up")
				ic = icons.TrendingUp
			} else if p.Negative {
				dCls = core.Classes(dCls, "is-down")
				ic = icons.TrendingDown
			}
			var dk []core.Node
			if ic != "" {
				dk = append(dk, icons.Render(ic, icons.Options{Size: core.SizeXS}))
			}
			dk = append(dk, core.Text(ctx.Digits(p.Delta)))
			kids = append(kids, core.H("div", core.Attrs{"class": dCls}, dk...))
		}
		if p.Hint != "" {
			kids = append(kids, core.H("div", core.Attrs{"class": "ui-stat-hint"}, core.Text(p.Hint)))
		}
		if p.Progress > 0 {
			pct := p.Progress
			if pct > 100 {
				pct = 100
			}
			kids = append(kids, core.H("div", core.Attrs{"class": "ui-stat-bar", "aria-hidden": "true"},
				core.H("div", core.Attrs{"class": "ui-stat-bar-fill", "style": core.Style("width", fmt.Sprintf("%d%%", pct))}),
			))
		}
		return core.H("div", core.Attrs{"class": core.Classes("ui-stat", "ui-tone-"+string(tone))}, kids...).Render(ctx)
	})
}

// EmptyState renders a friendly zero-data placeholder with icon, title, subtitle, and optional CTA.
func EmptyState(icon icons.Name, title, subtitle string, action core.Node) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if icon == "" {
			icon = icons.Inbox
		}
		if title == "" {
			title = ctx.T("empty.title", "Nothing here yet")
		}
		if subtitle == "" {
			subtitle = ctx.T("empty.subtitle", "Get started by adding your first item.")
		}
		kids := []core.Node{
			core.H("div", core.Attrs{"class": "ui-empty-icon"}, icons.Render(icon, icons.Options{Size: core.SizeXL})),
			core.H("h3", core.Attrs{"class": "ui-empty-title"}, core.Text(title)),
			core.H("p", core.Attrs{"class": "ui-empty-subtitle"}, core.Text(subtitle)),
		}
		if action != nil {
			kids = append(kids, core.H("div", core.Attrs{"class": "ui-empty-action"}, action))
		}
		return core.H("div", core.Attrs{"class": "ui-empty"}, kids...).Render(ctx)
	})
}
