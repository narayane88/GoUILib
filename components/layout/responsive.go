package layout

import (
	"fmt"

	"github.com/narayane88/GoUILib/v4/core"
)

// BreakpointCols specifies column counts per device width tier.
// Zero values fall back to the previous smaller tier.
type BreakpointCols struct {
	Base int // < 480px (small phone)
	SM   int // >= 480px (large phone)
	MD   int // >= 640px (phablet / mini tablet)
	LG   int // >= 768px (tablet portrait)
	XL   int // >= 1024px (laptop / desktop)
}

// ResponsiveGrid creates a CSS grid adapting cleanly across every device breakpoint.
func ResponsiveGrid(cols BreakpointCols, gap string, children ...core.Node) core.Node {
	if gap == "" {
		gap = "1rem"
	}
	base := max1(cols.Base)
	sm := pick(cols.SM, base)
	md := pick(cols.MD, sm)
	lg := pick(cols.LG, md)
	xl := pick(cols.XL, lg)
	cls := core.Classes(
		"ui-rgrid",
		fmt.Sprintf("ui-rg-base-%d", clampCols(base)),
		fmt.Sprintf("ui-rg-sm-%d", clampCols(sm)),
		fmt.Sprintf("ui-rg-md-%d", clampCols(md)),
		fmt.Sprintf("ui-rg-lg-%d", clampCols(lg)),
		fmt.Sprintf("ui-rg-xl-%d", clampCols(xl)),
	)
	return core.H("div", core.Attrs{
		"class": cls,
		"style": core.Style("gap", gap),
	}, children...)
}

// ResponsiveStack stacks vertically on phones (< 768px) and arranges horizontally on tablet/desktop (>= 768px).
func ResponsiveStack(p StackProps, children ...core.Node) core.Node {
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
		"class": core.Classes("ui-rstack", p.Class),
		"style": style,
	}, p.Attrs)
	return core.H("div", attrs, children...)
}

// HideOn hides child on the given device tier: "mobile" (<768px), "tablet" (768-1023px), "desktop" (>=1024px).
func HideOn(tier string, child core.Node) core.Node {
	if child == nil {
		return nil
	}
	cls := "ui-hide-" + tier
	return core.H("div", core.Attrs{"class": cls}, child)
}

// ShowOn shows child only on the given device tier: "mobile" (<768px), "tablet" (768-1023px), "desktop" (>=1024px).
func ShowOn(tier string, child core.Node) core.Node {
	if child == nil {
		return nil
	}
	cls := "ui-show-" + tier
	return core.H("div", core.Attrs{"class": cls}, child)
}

// ResponsiveRail renders a sticky side rail on desktop (>= 1024px) and a collapsible
// <details> disclosure panel above main content on phones/tablets (< 1024px).
func ResponsiveRail(toggleLabel string, rail, main core.Node) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		if toggleLabel == "" {
			toggleLabel = ctx.T("nav.showRail", "Show panel")
		}
		return core.H("div", core.Attrs{"class": "ui-split-studio ui-rrail"},
			core.H("aside", core.Attrs{"class": "ui-studio-rail ui-hide-until-lg"}, rail),
			core.H("details", core.Attrs{"class": "ui-rrail-mobile ui-show-until-lg"},
				core.H("summary", core.Attrs{"class": "ui-acc-trigger"}, core.Text(toggleLabel)),
				core.H("div", core.Attrs{"class": "ui-acc-body"}, rail),
			),
			core.H("div", core.Attrs{"class": "ui-studio-main"}, main),
		).Render(ctx)
	})
}

func max1(v int) int {
	if v < 1 {
		return 1
	}
	return v
}

func pick(v, fallback int) int {
	if v <= 0 {
		return fallback
	}
	return v
}

func clampCols(v int) int {
	if v < 1 {
		return 1
	}
	if v > 4 {
		return 4
	}
	return v
}
