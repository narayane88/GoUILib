package composite

import (
	"fmt"

	"github.com/narayane88/GoUILib/v3/components/typography"
	"github.com/narayane88/GoUILib/v3/core"
	"github.com/narayane88/GoUILib/v3/icons"
)

// UserMenuItem describes a single action or link inside UserMenu.
type UserMenuItem struct {
	Label   string
	Href    string
	Icon    icons.Name
	Danger  bool
	Divider bool
	Action  string // optional IPC action name (data-ui-on-click)
	Payload string
}

// UserMenuProps configures the account/profile dropdown menu.
type UserMenuProps struct {
	ID       string
	Name     string
	Role     string // email or role subtitle
	ImageURL string
	Status   string // "online", "busy", "away", "offline"
	Items    []UserMenuItem
	Align    string // "right" (default) or "left"
}

// UserMenu renders a compact avatar trigger that opens an accessible account menu
// showing user identity, role/email, and action links.
func UserMenu(p UserMenuProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		id := p.ID
		if id == "" {
			id = "ui-user-menu"
		}
		alignCls := "ui-menu-panel ui-icon-menu-panel ui-user-menu-panel"
		if p.Align == "left" {
			alignCls = core.Classes(alignCls, "is-left")
		}
		name := p.Name
		if name == "" {
			name = ctx.T("nav.profile", "Profile")
		}

		trigger := core.H("button", core.Attrs{
			"type":                 "button",
			"class":                "ui-user-menu-trigger",
			"aria-haspopup":        "menu",
			"aria-expanded":        "false",
			"aria-controls":        id,
			"aria-label":           name,
			"data-ui-dropdown-btn": id,
		},
			typography.Avatar(typography.AvatarProps{
				Name:   name,
				Src:    p.ImageURL,
				Size:   core.SizeSM,
				Status: p.Status,
				Tone:   core.TonePrimary,
			}),
			core.H("span", core.Attrs{"class": "ui-user-menu-name ui-hide-mobile"}, core.Text(name)),
			core.H("span", core.Attrs{"class": "ui-user-menu-caret ui-hide-mobile", "aria-hidden": "true"}, icons.Render(icons.ChevronDown, icons.Options{Size: core.SizeXS})),
		)

		header := core.H("div", core.Attrs{"class": "ui-user-menu-header"},
			typography.Avatar(typography.AvatarProps{
				Name:   name,
				Src:    p.ImageURL,
				Size:   core.SizeMD,
				Status: p.Status,
				Tone:   core.TonePrimary,
			}),
			core.H("div", core.Attrs{"class": "ui-imenu-text"},
				core.H("span", core.Attrs{"class": "ui-imenu-title"}, core.Text(name)),
				core.If(p.Role != "", core.H("span", core.Attrs{"class": "ui-imenu-sub"}, core.Text(p.Role))),
			),
		)

		rows := make([]core.Node, 0, len(p.Items))
		for _, it := range p.Items {
			if it.Divider {
				rows = append(rows, core.H("div", core.Attrs{"class": "ui-menu-divider", "role": "separator"}))
				continue
			}
			cls := "ui-menu-item ui-imenu-row"
			if it.Danger {
				cls = core.Classes(cls, "is-danger")
			}
			kids := make([]core.Node, 0, 2)
			if it.Icon != "" {
				kids = append(kids, core.H("span", core.Attrs{"aria-hidden": "true", "style": "display:inline-flex;flex-shrink:0;"}, icons.Render(it.Icon, icons.Options{Size: core.SizeSM})))
			}
			kids = append(kids, core.H("span", core.Attrs{"class": "ui-imenu-title"}, core.Text(it.Label)))

			attrs := core.Attrs{"class": cls, "role": "menuitem"}
			if it.Action != "" {
				attrs["data-ui-on-click"] = it.Action
				if it.Payload != "" {
					attrs["data-ui-click-payload"] = it.Payload
				}
			}
			if it.Href != "" {
				attrs["href"] = core.SafeURL(it.Href)
				rows = append(rows, core.H("a", attrs, kids...))
			} else {
				attrs["type"] = "button"
				rows = append(rows, core.H("button", attrs, kids...))
			}
		}

		panel := core.H("div", core.Attrs{
			"id":     id,
			"class":  alignCls,
			"role":   "menu",
			"hidden": core.BoolAttrValue,
		}, header, core.H("div", core.Attrs{"class": "ui-imenu-list"}, rows...))

		return core.H("div", core.Attrs{"class": "ui-dropdown ui-imenu ui-user-menu"}, trigger, panel).Render(ctx)
	})
}

// NotificationItem describes one entry inside NotificationCenter.
type NotificationItem struct {
	ID      string
	Title   string
	Message string
	Time    string
	Tone    core.Tone
	Icon    icons.Name
	Unread  bool
	Href    string
}

// NotificationCenterProps configures the bell notification popover.
type NotificationCenterProps struct {
	ID    string
	Items []NotificationItem
	Align string // "right" (default) or "left"
}

// NotificationCenter renders a bell button with an unread count badge opening
// a feed popover with mark-all-read action and localized empty state.
func NotificationCenter(p NotificationCenterProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		id := p.ID
		if id == "" {
			id = "ui-notif-center"
		}
		unreadCount := 0
		for _, it := range p.Items {
			if it.Unread {
				unreadCount++
			}
		}
		alignCls := "ui-menu-panel ui-icon-menu-panel ui-notif-panel"
		if p.Align == "left" {
			alignCls = core.Classes(alignCls, "is-left")
		}
		title := ctx.T("notif.title", "Notifications")
		markRead := ctx.T("notif.markRead", "Mark all read")
		emptyText := ctx.T("notif.empty", "You're all caught up")

		badge := core.If(unreadCount > 0, core.H("span", core.Attrs{
			"class":              "ui-notif-badge",
			"data-ui-notif-count": id,
			"aria-hidden":        "true",
		}, core.Text(ctx.Digits(fmt.Sprintf("%d", unreadCount)))))

		triggerLabel := title
		if unreadCount > 0 {
			triggerLabel = fmt.Sprintf("%s (%d)", title, unreadCount)
		}
		bellIcon := icons.Bell
		if unreadCount > 0 {
			bellIcon = icons.BellRing
		}

		trigger := core.H("button", core.Attrs{
			"type":                  "button",
			"class":                 "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-sm ui-btn-icon ui-notif-trigger",
			"aria-haspopup":         "menu",
			"aria-expanded":         "false",
			"aria-controls":         id,
			"aria-label":            triggerLabel,
			"data-notif-base-label": title,
			"title":                 title,
			"data-ui-dropdown-btn":  id,
		}, icons.Render(bellIcon, icons.Options{Size: core.SizeSM}), badge)

		header := core.H("div", core.Attrs{"class": "ui-imenu-header ui-notif-header"},
			core.H("span", nil, core.Text(title)),
			core.If(unreadCount > 0, core.H("button", core.Attrs{
				"type":                  "button",
				"class":                 "ui-notif-read-all",
				"data-ui-notif-read-all": id,
			}, core.Text(markRead))),
		)

		var body core.Node
		if len(p.Items) == 0 {
			body = core.H("div", core.Attrs{"class": "ui-notif-empty"},
				icons.Render(icons.CheckCircle, icons.Options{Size: core.SizeMD}),
				core.H("span", nil, core.Text(emptyText)),
			)
		} else {
			rows := make([]core.Node, 0, len(p.Items))
			for _, it := range p.Items {
				tone := it.Tone
				if tone == "" {
					tone = core.ToneInfo
				}
				ic := it.Icon
				if ic == "" {
					ic = icons.Bell
				}
				cls := "ui-notif-item"
				if it.Unread {
					cls = core.Classes(cls, "is-unread")
				}
				inner := []core.Node{
					core.H("span", core.Attrs{"class": core.Classes("ui-notif-icon", "ui-tone-"+string(tone)), "aria-hidden": "true"}, icons.Render(ic, icons.Options{Size: core.SizeXS})),
					core.H("span", core.Attrs{"class": "ui-imenu-text"},
						core.H("span", core.Attrs{"class": "ui-imenu-title"}, core.Text(it.Title)),
						core.If(it.Message != "", core.H("span", core.Attrs{"class": "ui-notif-msg"}, core.Text(it.Message))),
						core.If(it.Time != "", core.H("span", core.Attrs{"class": "ui-notif-time"}, core.Text(ctx.Digits(it.Time)))),
					),
					core.If(it.Unread, core.H("span", core.Attrs{"class": "ui-notif-dot", "aria-label": "Unread"})),
				}
				if it.Href != "" {
					rows = append(rows, core.H("a", core.Attrs{"class": cls, "href": core.SafeURL(it.Href), "role": "menuitem"}, inner...))
				} else {
					rows = append(rows, core.H("div", core.Attrs{"class": cls, "role": "menuitem"}, inner...))
				}
			}
			body = core.H("div", core.Attrs{"class": "ui-imenu-list ui-notif-list"}, rows...)
		}

		panel := core.H("div", core.Attrs{
			"id":     id,
			"class":  alignCls,
			"role":   "menu",
			"hidden": core.BoolAttrValue,
		}, header, body)

		return core.H("div", core.Attrs{"class": "ui-dropdown ui-imenu ui-notif"}, trigger, panel).Render(ctx)
	})
}

// DensitySwitcher renders a compact segmented control allowing users to switch
// global UI spacing density between Compact (data-dense), Comfortable (default), and Spacious (touch/kiosk).
func DensitySwitcher() core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		opts := []struct {
			val   string
			key   string
			def   string
			short string
		}{
			{"compact", "density.compact", "Compact", "S"},
			{"comfortable", "density.comfortable", "Comfortable", "M"},
			{"spacious", "density.spacious", "Spacious", "L"},
		}
		btns := make([]core.Node, 0, len(opts))
		for _, o := range opts {
			lbl := ctx.T(o.key, o.def)
			isDef := o.val == "comfortable"
			cls := "ui-segment-item ui-density-btn"
			if isDef {
				cls = core.Classes(cls, "is-active")
			}
			btns = append(btns, core.H("button", core.Attrs{
				"type":                 "button",
				"class":                cls,
				"role":                 "radio",
				"aria-checked":         fmt.Sprintf("%v", isDef),
				"aria-label":           lbl,
				"title":                lbl,
				"data-ui-set-density":  o.val,
			}, core.Text(lbl)))
		}
		return core.H("div", core.Attrs{
			"class":      "ui-segmented ui-density-switcher",
			"role":       "radiogroup",
			"aria-label": ctx.T("density.label", "Density"),
		}, btns...).Render(ctx)
	})
}
