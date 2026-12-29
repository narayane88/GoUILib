package layout

import (
	"fmt"

	"github.com/narayane88/GoUILib/v4/core"
)

// Container constrains page content width with responsive horizontal padding.
func Container(maxWidth string, children ...core.Node) core.Node {
	cls := "ui-container"
	if maxWidth != "" {
		cls = core.Classes(cls, "ui-container-"+maxWidth)
	}
	return core.H("div", core.Attrs{"class": cls}, children...)
}

// Section renders a semantic vertical page section with optional title and description.
func Section(id, title, subtitle string, children ...core.Node) core.Node {
	var body []core.Node
	if title != "" || subtitle != "" {
		var hdr []core.Node
		if title != "" {
			hdr = append(hdr, core.H("h2", core.Attrs{"class": "ui-section-title"}, core.Text(title)))
		}
		if subtitle != "" {
			hdr = append(hdr, core.H("p", core.Attrs{"class": "ui-section-subtitle"}, core.Text(subtitle)))
		}
		body = append(body, core.H("header", core.Attrs{"class": "ui-section-header"}, hdr...))
	}
	body = append(body, children...)
	return core.H("section", core.Attrs{"id": id, "class": "ui-section"}, body...)
}

// StackProps configures HStack / VStack flex layout containers.
type StackProps struct {
	Gap     string // CSS gap, e.g. "0.5rem", "1rem"
	Align   string // start, center, end, stretch, baseline
	Justify string // start, center, end, between, around
	Wrap    bool
	Class   string
	Attrs   core.Attrs
}

// HStack arranges children horizontally using flexbox.
func HStack(p StackProps, children ...core.Node) core.Node {
	return stack("ui-hstack", p, children...)
}

// VStack arranges children vertically using flexbox.
func VStack(p StackProps, children ...core.Node) core.Node {
	return stack("ui-vstack", p, children...)
}

func stack(base string, p StackProps, children ...core.Node) core.Node {
	style := core.Style("gap", p.Gap)
	if p.Align != "" {
		style = core.Style("gap", p.Gap, "align-items", flexAlign(p.Align))
	}
	if p.Justify != "" {
		if style != "" {
			style += "; "
		}
		style += "justify-content: " + flexJustify(p.Justify)
	}
	if p.Wrap {
		if style != "" {
			style += "; "
		}
		style += "flex-wrap: wrap"
	}
	attrs := core.MergeAttrs(core.Attrs{
		"class": core.Classes(base, p.Class),
		"style": style,
	}, p.Attrs)
	return core.H("div", attrs, children...)
}

func flexAlign(v string) string {
	switch v {
	case "start":
		return "flex-start"
	case "end":
		return "flex-end"
	default:
		return v
	}
}

func flexJustify(v string) string {
	switch v {
	case "start":
		return "flex-start"
	case "end":
		return "flex-end"
	case "between":
		return "space-between"
	case "around":
		return "space-around"
	case "evenly":
		return "space-evenly"
	default:
		return v
	}
}

// Grid creates a responsive CSS grid container.
func Grid(cols int, gap string, children ...core.Node) core.Node {
	if cols <= 0 {
		cols = 2
	}
	if gap == "" {
		gap = "1rem"
	}
	return core.H("div", core.Attrs{
		"class": core.Classes("ui-grid", fmt.Sprintf("ui-grid-%d", cols)),
		"style": core.Style("gap", gap),
	}, children...)
}

// AutoGrid creates an auto-fitting responsive grid with minimum card width.
func AutoGrid(minWidth, gap string, children ...core.Node) core.Node {
	if minWidth == "" {
		minWidth = "220px"
	}
	if gap == "" {
		gap = "1rem"
	}
	return core.H("div", core.Attrs{
		"class": "ui-grid",
		"style": core.Style(
			"grid-template-columns", fmt.Sprintf("repeat(auto-fill, minmax(%s, 1fr))", minWidth),
			"gap", gap,
		),
	}, children...)
}

// CardProps configures a surface card container.
type CardProps struct {
	Title       string
	Subtitle    string
	HeaderRight core.Node
	Footer      core.Node
	Interactive bool
	Elevated    bool
	Flush       bool
	ThemeID     string // optional scoped sub-theme override (data-theme)
	Class       string
	Attrs       core.Attrs
}

// Card renders a themed surface card with optional header and footer.
func Card(p CardProps, children ...core.Node) core.Node {
	cls := core.Classes("ui-card", p.Class)
	if p.Interactive {
		cls = core.Classes(cls, "ui-card-interactive")
	}
	if p.Elevated {
		cls = core.Classes(cls, "ui-card-elevated")
	}
	if p.Flush {
		cls = core.Classes(cls, "ui-card-flush")
	}
	attrs := core.MergeAttrs(core.Attrs{"class": cls, "data-theme": p.ThemeID}, p.Attrs)
	var parts []core.Node
	if p.Title != "" || p.Subtitle != "" || p.HeaderRight != nil {
		var left []core.Node
		if p.Title != "" {
			left = append(left, core.H("h3", core.Attrs{"class": "ui-card-title"}, core.Text(p.Title)))
		}
		if p.Subtitle != "" {
			left = append(left, core.H("p", core.Attrs{"class": "ui-card-subtitle"}, core.Text(p.Subtitle)))
		}
		var hdrKids []core.Node
		hdrKids = append(hdrKids, core.H("div", core.Attrs{"class": "ui-card-heading"}, left...))
		if p.HeaderRight != nil {
			hdrKids = append(hdrKids, core.H("div", core.Attrs{"class": "ui-card-extra"}, p.HeaderRight))
		}
		parts = append(parts, core.H("div", core.Attrs{"class": "ui-card-header"}, hdrKids...))
	}
	parts = append(parts, core.H("div", core.Attrs{"class": "ui-card-body"}, children...))
	if p.Footer != nil {
		parts = append(parts, core.H("div", core.Attrs{"class": "ui-card-footer"}, p.Footer))
	}
	return core.H("div", attrs, parts...)
}

// Panel renders a neutral subtle bordered surface block.
// Use ThemedPanel(themeID, children...) when you need a scoped data-theme override.
func Panel(children ...core.Node) core.Node {
	return core.H("div", core.Attrs{"class": "ui-panel"}, children...)
}

// ThemedPanel renders a bordered surface block with an explicit scoped data-theme override.
func ThemedPanel(themeID string, children ...core.Node) core.Node {
	return core.H("div", core.Attrs{"class": "ui-panel", "data-theme": themeID}, children...)
}

// Divider renders a horizontal rule or labeled separator.
func Divider(label string) core.Node {
	if label == "" {
		return core.H("hr", core.Attrs{"class": "ui-divider", "role": "separator"})
	}
	return core.H("div", core.Attrs{"class": "ui-divider-labeled", "role": "separator"},
		core.H("span", nil, core.Text(label)),
	)
}

// VerticalDivider renders a thin vertical separator for toolbars and button rows.
func VerticalDivider() core.Node {
	return core.H("span", core.Attrs{"class": "ui-divider-v", "role": "separator", "aria-orientation": "vertical"})
}

// Spacer pushes flex siblings apart.
func Spacer() core.Node {
	return core.H("div", core.Attrs{"class": "ui-spacer", "aria-hidden": "true"})
}

// ScrollArea creates a bounded scrollable region.
func ScrollArea(maxHeight string, children ...core.Node) core.Node {
	if maxHeight == "" {
		maxHeight = "300px"
	}
	return core.H("div", core.Attrs{
		"class": "ui-scroll-area",
		"style": core.Style("max-height", maxHeight),
	}, children...)
}

// SplitPane renders a two-column split layout (e.g., sidebar + workspace).
func SplitPane(left, right core.Node, leftWidth string) core.Node {
	if leftWidth == "" {
		leftWidth = "260px"
	}
	return core.H("div", core.Attrs{
		"class": "ui-split-pane",
		"style": core.Style("grid-template-columns", leftWidth+" 1fr"),
	},
		core.H("div", core.Attrs{"class": "ui-split-left"}, left),
		core.H("div", core.Attrs{"class": "ui-split-right"}, right),
	)
}

// AspectRatio locks content to a CSS aspect-ratio (e.g., "16/9", "4/3", "1/1").
func AspectRatio(ratio string, child core.Node) core.Node {
	if ratio == "" {
		ratio = "16/9"
	}
	return core.H("div", core.Attrs{
		"class": "ui-aspect",
		"style": core.Style("aspect-ratio", ratio),
	}, child)
}
