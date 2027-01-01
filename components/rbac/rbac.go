// Package rbac provides a reusable Role-Wise Menu Accessibility Matrix component
// with color-coded toggle switches, expandable sub-category chips, master module
// checkboxes, and granular-to-legacy permission expansion.
package rbac

import (
	"fmt"

	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/forms"
	"github.com/narayane88/GoUILib/v4/components/typography"
	"github.com/narayane88/GoUILib/v4/core"
)

// Action defines one granular toggle column (e.g., Read, Write, Edit, Delete, Print, Export, Share).
type Action struct {
	Key   string // lowercase slug, e.g. "read"
	Label string // display label, e.g. "Read"
	Color string // CSS hex/color accent when toggled ON
}

// DefaultActions returns the canonical 7 color-coded RBAC actions.
func DefaultActions() []Action {
	return []Action{
		{Key: "read", Label: "Read", Color: "#22c55e"},     // green
		{Key: "write", Label: "Write", Color: "#eab308"},   // yellow
		{Key: "edit", Label: "Edit", Color: "#3b82f6"},     // blue
		{Key: "delete", Label: "Delete", Color: "#ef4444"}, // red
		{Key: "print", Label: "Print", Color: "#6366f1"},   // indigo
		{Key: "export", Label: "Export", Color: "#14b8a6"}, // teal
		{Key: "share", Label: "Share", Color: "#a855f7"},   // purple
	}
}

// Module defines a single menu/module row in the accessibility matrix.
// Adding a new Module to your app registry automatically adds it to the matrix UI.
type Module struct {
	Code      string
	Label     string
	SubMenus  []string
	LegacyMap map[string][]string // optional action key -> legacy permission code(s)
}

// PermCode returns the canonical granular permission string ("<module>.<action>").
func PermCode(moduleCode, actionKey string) string {
	return moduleCode + "." + actionKey
}

// ExpandPermissions merges checked granular "<module>.<action>" codes with any
// mapped LegacyMap codes declared on each Module.
func ExpandPermissions(modules []Module, actions []Action, checked map[string]bool) map[string]bool {
	if len(actions) == 0 {
		actions = DefaultActions()
	}
	out := make(map[string]bool, len(checked))
	for _, mod := range modules {
		for _, act := range actions {
			code := PermCode(mod.Code, act.Key)
			if !checked[code] {
				continue
			}
			out[code] = true
			for _, lc := range mod.LegacyMap[act.Key] {
				if lc != "" {
					out[lc] = true
				}
			}
		}
	}
	return out
}

// RoleTab represents a selectable role pill above the matrix.
type RoleTab struct {
	Label  string
	Href   string
	Active bool
}

// MatrixProps configures the reusable Role-Wise Menu Accessibility Matrix.
type MatrixProps struct {
	ID           string
	FormAction   string
	CSRFToken    string
	CSRFName     string // defaults to "csrf_token"
	RoleID       string
	RoleCode     string
	RoleName     string
	IsNew        bool
	Locked       bool   // e.g. true for super_admin (renders read-only checked switches)
	LockedNotice string // message shown when Locked is true
	SaveLabel    string
	CancelHref   string
	RoleTabs     []RoleTab
	NewRoleHref  string
	NewRoleLabel string
	Modules      []Module
	Actions      []Action // defaults to DefaultActions()
	Granted      map[string]bool
	InputName    string // defaults to "matrix_perms"
	Placeholder  string
}

// Matrix renders a theme-aware Role-Wise Menu Accessibility Matrix with role tabs,
// Role Name input, Select All / Clear All controls, master row checkboxes,
// expandable sub-categories, and color-coded pill toggle switches.
func Matrix(props MatrixProps) core.Node {
	actions := props.Actions
	if len(actions) == 0 {
		actions = DefaultActions()
	}
	inputName := props.InputName
	if inputName == "" {
		inputName = "matrix_perms"
	}
	csrfName := props.CSRFName
	if csrfName == "" {
		csrfName = "csrf_token"
	}
	placeholder := props.Placeholder
	if placeholder == "" {
		placeholder = "Role Name"
	}
	saveLabel := props.SaveLabel
	if saveLabel == "" {
		if props.IsNew {
			saveLabel = "Create"
		} else {
			saveLabel = "Save Permissions"
		}
	}
	newRoleLabel := props.NewRoleLabel
	if newRoleLabel == "" {
		newRoleLabel = "+ New Custom Role"
	}

	var chipNodes []core.Node
	for _, rt := range props.RoleTabs {
		if rt.Active {
			chipNodes = append(chipNodes, buttons.Primary(rt.Label, buttons.WithHref(rt.Href), buttons.WithSize(core.SizeXS)))
		} else {
			chipNodes = append(chipNodes, buttons.Outline(rt.Label, buttons.WithHref(rt.Href), buttons.WithSize(core.SizeXS)))
		}
	}
	if props.NewRoleHref != "" {
		if props.IsNew {
			chipNodes = append(chipNodes, buttons.Primary(newRoleLabel, buttons.WithHref(props.NewRoleHref), buttons.WithSize(core.SizeXS)))
		} else {
			chipNodes = append(chipNodes, buttons.Outline(newRoleLabel, buttons.WithHref(props.NewRoleHref), buttons.WithSize(core.SizeXS)))
		}
	}

	moduleRows := make([]core.Node, 0, len(props.Modules))
	for _, mod := range props.Modules {
		anyChecked := false
		toggles := make([]core.Node, 0, len(actions))
		for _, act := range actions {
			code := PermCode(mod.Code, act.Key)
			checked := props.Locked || props.Granted[code]
			if !checked && !props.IsNew {
				for _, lc := range mod.LegacyMap[act.Key] {
					if props.Granted[lc] {
						checked = true
						break
					}
				}
			}
			if checked {
				anyChecked = true
			}
			inAttrs := core.Attrs{
				"type":  "checkbox",
				"name":  inputName,
				"value": code,
				"class": "ui-rbac-chk",
			}
			if checked {
				inAttrs["checked"] = core.BoolAttrValue
			}
			if props.Locked {
				inAttrs["disabled"] = core.BoolAttrValue
			}
			accent := act.Color
			if accent == "" {
				accent = "var(--ui-primary)"
			}
			toggles = append(toggles, core.H("label", core.Attrs{
				"class": "ui-rbac-sw-wrap",
				"style": "--ui-rbac-sw-color:" + accent + ";",
				"title": mod.Label + " — " + act.Label,
			},
				core.H("span", core.Attrs{"class": "ui-rbac-sw-lbl"}, core.Text(act.Label)),
				core.H("input", inAttrs),
				core.H("span", core.Attrs{"class": "ui-rbac-sw-track"}),
			))
		}

		masterAttrs := core.Attrs{
			"type":  "checkbox",
			"class": "ui-rbac-master",
			"title": "Toggle all actions for " + mod.Label,
		}
		if anyChecked {
			masterAttrs["checked"] = core.BoolAttrValue
		}
		if props.Locked {
			masterAttrs["disabled"] = core.BoolAttrValue
		}

		var subNode core.Node
		if len(mod.SubMenus) > 0 {
			subItems := make([]core.Node, 0, len(mod.SubMenus))
			for _, sm := range mod.SubMenus {
				subItems = append(subItems, core.H("span", core.Attrs{"class": "ui-rbac-sub-chip"}, core.Text(sm)))
			}
			subNode = core.H("details", core.Attrs{"class": "ui-rbac-sub-details"},
				core.H("summary", core.Attrs{"class": "ui-rbac-sub-sum"}, core.Text(fmt.Sprintf("Show %d sub-categories ▾", len(mod.SubMenus)))),
				core.H("div", core.Attrs{"class": "ui-rbac-sub-list"}, subItems...),
			)
		}

		moduleRows = append(moduleRows, core.H("div", core.Attrs{"class": "ui-rbac-row", "data-ui-rbac-row": mod.Code},
			core.H("div", core.Attrs{"class": "ui-rbac-left"},
				core.H("input", masterAttrs),
				core.H("div", core.Attrs{"style": "min-width:0;"},
					core.H("div", core.Attrs{"class": "ui-rbac-mod-name"}, core.Text(mod.Label)),
					subNode,
				),
			),
			core.H("div", core.Attrs{"class": "ui-rbac-toggles"}, toggles...),
		))
	}

	board := core.H("div", core.Attrs{"class": "ui-rbac-board"}, moduleRows...)

	var tabBar core.Node
	if len(chipNodes) > 0 {
		tabBar = core.H("div", core.Attrs{"class": "ui-rbac-tabs"}, chipNodes...)
	}

	var body core.Node
	if props.Locked {
		notice := props.LockedNotice
		if notice == "" {
			notice = "This system role always has full access and cannot be modified."
		}
		body = core.Fragment(
			typography.Muted(notice),
			core.H("div", core.Attrs{"style": "margin-top:0.75rem;"}, board),
		)
	} else {
		var hiddenNodes []core.Node
		if props.CSRFToken != "" {
			hiddenNodes = append(hiddenNodes, core.H("input", core.Attrs{"type": "hidden", "name": csrfName, "value": props.CSRFToken}))
		}
		if props.RoleID != "" {
			hiddenNodes = append(hiddenNodes, core.H("input", core.Attrs{"type": "hidden", "name": "role_id", "value": props.RoleID}))
		}
		roleInputID := "ui-rbac-rname"
		if props.ID != "" {
			roleInputID = props.ID + "-rname"
		}
		nameVal := props.RoleName
		if props.IsNew {
			nameVal = ""
		}
		var footerBtns []core.Node
		footerBtns = append(footerBtns, buttons.Primary(saveLabel, buttons.WithType("submit"), buttons.WithSize(core.SizeMD)))
		if !props.IsNew && props.CancelHref != "" {
			footerBtns = append(footerBtns, buttons.Outline("Cancel", buttons.WithHref(props.CancelHref), buttons.WithSize(core.SizeMD)))
		}

		formChildren := append(hiddenNodes,
			core.H("div", core.Attrs{"class": "ui-rbac-head"},
				core.H("div", core.Attrs{"class": "ui-rbac-name-field"},
					forms.FormField(forms.FieldProps{ID: roleInputID, Label: "Role Name", Required: true},
						forms.TextInput(forms.InputProps{ID: roleInputID, Name: "role_name", Value: nameVal, Required: true, Placeholder: placeholder})),
				),
				core.If(!props.IsNew && props.RoleCode != "",
					core.H("span", core.Attrs{"class": "ui-rbac-code-pill"}, core.Text("Code: "+props.RoleCode))),
				core.H("div", core.Attrs{"class": "ui-rbac-bulk-btns"},
					core.H("button", core.Attrs{"type": "button", "class": "ui-btn ui-btn-outline ui-btn-xs", "data-ui-rbac-all": "1"}, core.Text("Select All")),
					core.H("button", core.Attrs{"type": "button", "class": "ui-btn ui-btn-outline ui-btn-xs", "data-ui-rbac-all": "0"}, core.Text("Clear All")),
				),
			),
			board,
			core.H("div", core.Attrs{"class": "ui-rbac-actions"}, footerBtns...),
		)
		body = core.H("form", core.Attrs{"method": "post", "action": props.FormAction, "class": "ui-rbac-form"}, formChildren...)
	}

	rootAttrs := core.Attrs{"class": "ui-rbac-matrix"}
	if props.ID != "" {
		rootAttrs["id"] = props.ID
	}
	return core.H("div", rootAttrs, tabBar, body)
}
