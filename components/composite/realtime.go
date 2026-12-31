package composite

import (
	"fmt"

	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

func condStr(cond bool, s string) string {
	if cond {
		return s
	}
	return ""
}

// LiveBeacon renders an animated telemetry status pill (e.g. Connected, Live SSE, Webhook Healthy).
func LiveBeacon(label string, tone core.Tone, pulsing bool) core.Node {
	if tone == "" {
		tone = core.ToneSuccess
	}
	dotCls := core.Classes("ui-live-beacon-dot", condStr(pulsing, "is-pulsing"))
	return core.H("span", core.Attrs{
		"class": core.Classes("ui-live-beacon", "ui-tone-"+string(tone)),
		"role":  "status",
	},
		core.H("span", core.Attrs{"class": dotCls, "aria-hidden": "true"}),
		core.Text(label),
	)
}

// GlassCardProps configures a futuristic glassmorphic surface with optional ambient glow.
type GlassCardProps struct {
	Title    string
	Subtitle string
	Icon     icons.Name
	Tone     core.Tone
	Glow     bool
	Badge    core.Node
	Actions  core.Node
	Class    string
}

// GlassCard renders a translucent frosted card with hairline border and optional ambient edge glow.
func GlassCard(p GlassCardProps, children ...core.Node) core.Node {
	cls := core.Classes(
		"ui-glass-card",
		condStr(p.Glow, "ui-glow-card"),
		condStr(p.Tone != "", "ui-tone-"+string(p.Tone)),
		p.Class,
	)
	var head core.Node
	if p.Title != "" || p.Actions != nil || p.Badge != nil {
		head = core.H("div", core.Attrs{"class": "ui-glass-head"},
			core.H("div", core.Attrs{"class": "ui-glass-title-wrap"},
				core.If(p.Icon != "", core.H("span", core.Attrs{"class": "ui-glass-icon", "aria-hidden": "true"},
					icons.Render(p.Icon, icons.Options{Size: core.SizeMD}),
				)),
				core.H("div", core.Attrs{"class": "ui-imenu-text"},
					core.If(p.Title != "", core.H("h3", core.Attrs{"class": "ui-glass-title"}, core.Text(p.Title))),
					core.If(p.Subtitle != "", core.H("p", core.Attrs{"class": "ui-caption"}, core.Text(p.Subtitle))),
				),
				p.Badge,
			),
			core.If(p.Actions != nil, core.H("div", core.Attrs{"class": "ui-glass-actions"}, p.Actions)),
		)
	}
	return core.H("section", core.Attrs{"class": cls},
		head,
		core.H("div", core.Attrs{"class": "ui-glass-body"}, children...),
	)
}

// AuroraHeroProps configures a futuristic ambient gradient header strip for command centers.
type AuroraHeroProps struct {
	Title    string
	Subtitle string
	Icon     icons.Name
	Beacon   core.Node
	Actions  []core.Node
}

// AuroraHero renders an ambient oklch() gradient banner with live telemetry beacon and quick actions.
func AuroraHero(p AuroraHeroProps) core.Node {
	return core.H("header", core.Attrs{"class": "ui-aurora-banner"},
		core.H("div", core.Attrs{"class": "ui-aurora-left"},
			core.If(p.Icon != "", core.H("span", core.Attrs{"class": "ui-aurora-icon", "aria-hidden": "true"},
				icons.Render(p.Icon, icons.Options{Size: core.SizeLG}),
			)),
			core.H("div", core.Attrs{"class": "ui-imenu-text"},
				core.H("div", core.Attrs{"class": "ui-aurora-title-row"},
					core.H("h1", core.Attrs{"class": "ui-aurora-title"}, core.Text(p.Title)),
					p.Beacon,
				),
				core.If(p.Subtitle != "", core.H("p", core.Attrs{"class": "ui-aurora-sub"}, core.Text(p.Subtitle))),
			),
		),
		core.If(len(p.Actions) > 0, core.H("div", core.Attrs{"class": "ui-aurora-actions"}, p.Actions...)),
	)
}

// PermissionRow represents one module's capability toggles inside PermissionMatrix.
type PermissionRow struct {
	Module      string
	Label       string
	Description string
	Icon        icons.Name
	View        bool
	Create      bool
	Edit        bool
	Delete      bool
	Override    string // optional: "allow", "deny", or ""
}

// PermissionMatrixProps configures a visual RBAC module-by-action matrix form.
type PermissionMatrixProps struct {
	ID         string
	ActionURL  string
	SwapTarget string
	RoleName   string
	Scope      string // "all", "team", "own"
	ReadOnly   bool
	Rows       []PermissionRow
	Footer     core.Node
}

// PermissionMatrix renders an accessible, visual RBAC grid (Modules × View/Create/Edit/Delete).
func PermissionMatrix(p PermissionMatrixProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		id := p.ID
		if id == "" {
			id = "ui-perm-matrix"
		}
		trNodes := make([]core.Node, 0, len(p.Rows))
		for _, r := range p.Rows {
			mkCheck := func(act string, checked bool) core.Node {
				attrs := core.Attrs{
					"type":       "checkbox",
					"name":       fmt.Sprintf("perm_%s_%s", r.Module, act),
					"value":      "1",
					"class":      "ui-perm-cb",
					"aria-label": fmt.Sprintf("%s %s", r.Label, act),
				}
				if checked {
					attrs["checked"] = "checked"
				}
				if p.ReadOnly {
					attrs["disabled"] = "disabled"
				}
				return core.H("td", core.Attrs{"class": "ui-perm-cell"},
					core.H("input", attrs),
				)
			}

			var ovBadge core.Node
			if r.Override != "" {
				tone := core.ToneInfo
				if r.Override == "deny" {
					tone = core.ToneDanger
				}
				ovBadge = core.H("span", core.Attrs{
					"class": core.Classes("ui-badge ui-badge-soft ui-badge-sm ui-perm-override", "ui-tone-"+string(tone)),
				}, core.Text(r.Override))
			}

			trNodes = append(trNodes, core.H("tr", nil,
				core.H("td", core.Attrs{"class": "ui-perm-mod"},
					core.H("div", core.Attrs{"class": "ui-perm-mod-head"},
						core.If(r.Icon != "", icons.Render(r.Icon, icons.Options{Size: core.SizeSM})),
						core.H("strong", nil, core.Text(r.Label)),
						ovBadge,
					),
					core.If(r.Description != "", core.H("div", core.Attrs{"class": "ui-caption"}, core.Text(r.Description))),
				),
				mkCheck("view", r.View),
				mkCheck("create", r.Create),
				mkCheck("edit", r.Edit),
				mkCheck("delete", r.Delete),
			))
		}

		table := core.H("div", core.Attrs{"class": "ui-table-wrap"},
			core.H("table", core.Attrs{"class": "ui-table ui-perm-matrix"},
				core.H("thead", nil, core.H("tr", nil,
					core.H("th", core.Attrs{"scope": "col"}, core.Text("Module")),
					core.H("th", core.Attrs{"scope": "col", "class": "ui-perm-cell"}, core.Text("View")),
					core.H("th", core.Attrs{"scope": "col", "class": "ui-perm-cell"}, core.Text("Create")),
					core.H("th", core.Attrs{"scope": "col", "class": "ui-perm-cell"}, core.Text("Edit")),
					core.H("th", core.Attrs{"scope": "col", "class": "ui-perm-cell"}, core.Text("Delete")),
				)),
				core.H("tbody", nil, trNodes...),
			),
		)

		header := core.H("div", core.Attrs{"class": "ui-perm-header"},
			core.H("div", core.Attrs{"class": "ui-perm-mod-head"},
				icons.Render(icons.RoleShield, icons.Options{Size: core.SizeMD}),
				core.H("strong", nil, core.Text(p.RoleName)),
				core.If(p.Scope != "", core.H("span", core.Attrs{"class": "ui-badge ui-badge-soft ui-badge-sm ui-tone-primary"}, core.Text("Scope: "+p.Scope))),
			),
		)

		if p.ActionURL == "" {
			return core.H("div", core.Attrs{"id": id, "class": "ui-perm-wrap"}, header, table, p.Footer).Render(ctx)
		}
		formAttrs := core.Attrs{
			"id":     id,
			"class":  "ui-perm-wrap",
			"method": "post",
			"action": core.SafeURL(p.ActionURL),
		}
		if p.SwapTarget != "" {
			formAttrs["data-ui-form-swap"] = p.SwapTarget
		}
		return core.H("form", formAttrs, header, table, p.Footer).Render(ctx)
	})
}

// FlowTarget represents a downstream external domain endpoint in FlowPipeline.
type FlowTarget struct {
	Name      string
	URL       string
	Status    string // "healthy", "degraded", "paused"
	LatencyMs int
	Events    []string
	Actions   core.Node
}

// FlowPipelineProps configures a visual real-time multi-domain webhook topology.
type FlowPipelineProps struct {
	SourceTitle    string
	SourceSubtitle string
	SourceOnline   bool
	Targets        []FlowTarget
}

// FlowPipeline renders an animated data-stream topology from a WhatsApp device to external domains.
func FlowPipeline(p FlowPipelineProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		srcTone := core.ToneDanger
		srcLabel := "Offline"
		if p.SourceOnline {
			srcTone = core.ToneSuccess
			srcLabel = "Live"
		}
		sourceNode := core.H("div", core.Attrs{"class": "ui-flow-node is-source"},
			core.H("div", core.Attrs{"class": "ui-flow-node-head"},
				icons.Render(icons.WhatsApp, icons.Options{Size: core.SizeMD}),
				core.H("strong", nil, core.Text(p.SourceTitle)),
				LiveBeacon(srcLabel, srcTone, p.SourceOnline),
			),
			core.If(p.SourceSubtitle != "", core.H("div", core.Attrs{"class": "ui-caption"}, core.Text(p.SourceSubtitle))),
		)

		targetCards := make([]core.Node, 0, len(p.Targets))
		for _, t := range p.Targets {
			tone := core.ToneSuccess
			pulsing := true
			if t.Status == "degraded" {
				tone = core.ToneWarning
			} else if t.Status == "paused" {
				tone = core.ToneNeutral
				pulsing = false
			}
			evPills := make([]core.Node, 0, len(t.Events))
			for _, ev := range t.Events {
				evPills = append(evPills, core.H("span", core.Attrs{"class": "ui-badge ui-badge-soft ui-badge-sm"}, core.Text(ev)))
			}
			latText := ""
			if t.LatencyMs > 0 {
				latText = fmt.Sprintf("%d ms", t.LatencyMs)
			}
			targetCards = append(targetCards, core.H("div", core.Attrs{"class": "ui-flow-branch"},
				core.H("span", core.Attrs{"class": "ui-flow-connector", "aria-hidden": "true"}),
				core.H("div", core.Attrs{"class": "ui-flow-node"},
					core.H("div", core.Attrs{"class": "ui-flow-node-head"},
						icons.Render(icons.DomainGlobe, icons.Options{Size: core.SizeSM}),
						core.H("strong", nil, core.Text(t.Name)),
						LiveBeacon(t.Status, tone, pulsing),
						core.If(latText != "", core.H("span", core.Attrs{"class": "ui-caption ui-flow-lat"}, core.Text(latText))),
					),
					core.H("code", core.Attrs{"class": "ui-code ui-flow-url"}, core.Text(t.URL)),
					core.If(len(evPills) > 0, core.H("div", core.Attrs{"class": "ui-flow-events"}, evPills...)),
					core.If(t.Actions != nil, core.H("div", core.Attrs{"class": "ui-flow-actions"}, t.Actions)),
				),
			))
		}

		if len(targetCards) == 0 {
			targetCards = append(targetCards, core.H("div", core.Attrs{"class": "ui-flow-empty ui-caption"},
				core.Text("No external domain webhooks connected yet."),
			))
		}

		return core.H("div", core.Attrs{"class": "ui-flow-pipeline"},
			sourceNode,
			core.H("div", core.Attrs{"class": "ui-flow-targets"}, targetCards...),
		).Render(ctx)
	})
}

// EventLogEntry represents a single real-time event in EventStreamLog.
type EventLogEntry struct {
	ID         string
	Event      string
	Target     string
	StatusCode int
	LatencyMs  int
	Timestamp  string
	Tone       core.Tone
	Payload    string
	ReplayURL  string
}

// EventStreamLogProps configures a live SSE-capable event firehose log.
type EventStreamLogProps struct {
	ID      string
	Title   string
	SSEURL  string
	Entries []EventLogEntry
}

// EventStreamLog renders a compact real-time telemetry log for webhook deliveries & SSE events.
func EventStreamLog(p EventStreamLogProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		id := p.ID
		if id == "" {
			id = "ui-event-log"
		}
		rows := make([]core.Node, 0, len(p.Entries))
		for _, e := range p.Entries {
			tone := e.Tone
			if tone == "" {
				if e.StatusCode >= 200 && e.StatusCode < 300 {
					tone = core.ToneSuccess
				} else if e.StatusCode >= 400 {
					tone = core.ToneDanger
				} else {
					tone = core.ToneInfo
				}
			}
			var replayBtn core.Node
			if e.ReplayURL != "" {
				replayBtn = core.H("button", core.Attrs{
					"type":         "button",
					"class":        "ui-btn ui-btn-ghost ui-btn-xs",
					"data-ui-swap": "#" + id,
					"data-ui-url":  core.SafeURL(e.ReplayURL),
					"aria-label":   "Replay event " + e.ID,
				}, icons.Render(icons.ReplayClock, icons.Options{Size: core.SizeXS}), core.Text("Replay"))
			}
			statusTxt := ""
			if e.StatusCode > 0 {
				statusTxt = fmt.Sprintf("HTTP %d", e.StatusCode)
			}
			rows = append(rows, core.H("details", core.Attrs{"class": "ui-event-row"},
				core.H("summary", core.Attrs{"class": "ui-event-summary"},
					core.H("span", core.Attrs{"class": core.Classes("ui-badge ui-badge-soft ui-badge-sm", "ui-tone-"+string(tone))}, core.Text(e.Event)),
					core.If(e.Target != "", core.H("span", core.Attrs{"class": "ui-event-target"}, core.Text(e.Target))),
					core.If(statusTxt != "", core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(statusTxt))),
					core.If(e.LatencyMs > 0, core.H("span", core.Attrs{"class": "ui-caption"}, core.Text(fmt.Sprintf("%dms", e.LatencyMs)))),
					core.If(e.Timestamp != "", core.H("span", core.Attrs{"class": "ui-caption ui-event-ts"}, core.Text(e.Timestamp))),
					replayBtn,
				),
				core.If(e.Payload != "", core.H("pre", core.Attrs{"class": "ui-code-block ui-event-payload"}, core.Text(e.Payload))),
			))
		}
		if len(rows) == 0 {
			rows = append(rows, core.H("div", core.Attrs{"class": "ui-caption ui-event-empty"}, core.Text("Listening for real-time events...")))
		}
		listAttrs := core.Attrs{"class": "ui-event-list", "role": "log", "aria-live": "polite"}
		if p.SSEURL != "" {
			listAttrs["data-ui-sse-url"] = p.SSEURL
		}
		return core.H("section", core.Attrs{"id": id, "class": "ui-event-log"},
			core.If(p.Title != "", core.H("div", core.Attrs{"class": "ui-event-log-head"},
				core.H("div", core.Attrs{"class": "ui-perm-mod-head"},
					icons.Render(icons.LivePulse, icons.Options{Size: core.SizeSM}),
					core.H("strong", nil, core.Text(p.Title)),
				),
				LiveBeacon("Stream Active", core.ToneSuccess, p.SSEURL != ""),
			)),
			core.H("div", listAttrs, rows...),
		).Render(ctx)
	})
}
