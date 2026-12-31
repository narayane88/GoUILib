package tests

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/composite"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

func TestV43MessagingIconsAndFuturisticComponents(t *testing.T) {
	// Verify all 16 v4.3.0 WhatsApp / Realtime / RBAC icons are registered and render valid SVGs.
	newIcons := []icons.Name{
		icons.ReadReceipt, icons.UnreadDot, icons.BroadcastChannel, icons.CommunityGroup,
		icons.QRScan, icons.PhonePair, icons.InteractiveButtons, icons.CatalogBag,
		icons.DisappearingTimer, icons.StickerSmile, icons.LivePulse, icons.WebhookRouter,
		icons.DomainGlobe, icons.ReplayClock, icons.RoleShield, icons.PermissionMatrix,
	}
	ctx := core.NewRenderContext()
	for _, name := range newIcons {
		if !icons.Exists(name) {
			t.Fatalf("expected v4.3.0 icon %q to be registered", name)
		}
		svg := icons.Render(name, icons.Options{Size: core.SizeMD, Label: string(name)}).Render(ctx)
		if !strings.Contains(svg, "<svg") || !strings.Contains(svg, "viewBox=") {
			t.Errorf("icon %q rendered invalid SVG: %s", name, svg)
		}
	}

	// Render all new v4.3.0 futuristic components and audit with gouilint.
	doc := core.Fragment(
		composite.AuroraHero(composite.AuroraHeroProps{
			Title:    "BizFlash HyperOS",
			Subtitle: "Real-Time Multi-Domain WhatsApp Engine",
			Icon:     icons.WhatsApp,
			Beacon:   composite.LiveBeacon("Live SSE", core.ToneSuccess, true),
		}),
		composite.GlassCard(composite.GlassCardProps{
			Title:    "Domain Webhooks",
			Subtitle: "Multi-domain signed fan-out",
			Icon:     icons.WebhookRouter,
			Glow:     true,
			Badge:    composite.LiveBeacon("2 Active", core.TonePrimary, true),
		},
			composite.FlowPipeline(composite.FlowPipelineProps{
				SourceTitle:    "sales-device-01",
				SourceSubtitle: "+91 99605 89622",
				SourceOnline:   true,
				Targets: []composite.FlowTarget{
					{Name: "CRM", URL: "https://crm.example.com/wa", Status: "healthy", LatencyMs: 42, Events: []string{"message.received", "message.status"}},
				},
			}),
		),
		composite.PermissionMatrix(composite.PermissionMatrixProps{
			ID:        "rbac-test",
			ActionURL: "/admin/rbac/save",
			RoleName:  "STAFF",
			Scope:     "team",
			Rows: []composite.PermissionRow{
				{Module: "devices", Label: "Devices", Icon: icons.QRScan, View: true, Create: true, Edit: true, Override: "allow"},
				{Module: "billing", Label: "Billing", Icon: icons.CatalogBag, View: true},
			},
		}),
		composite.EventStreamLog(composite.EventStreamLogProps{
			ID:     "stream-test",
			Title:  "Webhook Firehose",
			SSEURL: "/api/v1/devices/d1/events",
			Entries: []composite.EventLogEntry{
				{ID: "ev1", Event: "message.received", Target: "CRM", StatusCode: 200, LatencyMs: 38, Timestamp: "12:01:04", Payload: `{"from":"+919960589622"}`, ReplayURL: "/replay/ev1"},
			},
		}),
		composite.ChatThread(composite.ChatThreadProps{
			Title:  "Customer Support",
			SSEURL: "/api/inbox/stream",
			Messages: []composite.ChatMessage{
				{Sender: "Alice", Text: "Order #1042 invoice?", Time: "12:00", MediaTag: "invoice.pdf", MediaURL: "https://example.com/inv.pdf", Buttons: []string{"Track", "Pay"}},
				{Text: "Sent!", Time: "12:01", Outgoing: true, Delivered: true, Read: true},
			},
		}),
	)

	html := `<!DOCTYPE html><html lang="en"><head><meta name="viewport" content="width=device-width,initial-scale=1"></head><body><main>` + doc.Render(ctx) + `</main></body></html>`
	for _, tok := range []string{"ui-aurora-banner", "ui-glass-card", "ui-glow-card", "ui-live-beacon", "ui-flow-pipeline", "ui-perm-matrix", "ui-event-log", "ui-chat-media", "ui-chat-btn-pill"} {
		if !strings.Contains(html, tok) {
			t.Errorf("expected rendered HTML to contain %q", tok)
		}
	}

	rep := audit.CheckHTML("v4_3_test", html)
	if rep.FailCount > 0 {
		t.Fatalf("v4.3.0 components failed audit:\n%s", rep.FormatText())
	}
}
