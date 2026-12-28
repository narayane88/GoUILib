package theme

import (
	"encoding/json"
	"fmt"
	"strings"
)

// ExportJSON serializes all registered themes as formatted JSON suitable for design tools,
// mobile clients, or cross-language frontends.
func (m *Manager) ExportJSON() ([]byte, error) {
	return json.MarshalIndent(m.List(), "", "  ")
}

// ExportCSSFile emits a standalone CSS file containing CSS custom property blocks
// for every registered theme in this manager.
func (m *Manager) ExportCSSFile() string {
	var b strings.Builder
	b.WriteString("/* GoUILib v3.0.0 — Generated Theme Tokens (58 WCAG-verified themes) */\n\n")
	b.WriteString(m.EmitAllCSS())
	b.WriteByte('\n')
	return b.String()
}

// ExportTailwindV4 emits a Tailwind CSS v4 @theme block mapping GoUILib's semantic tokens
// for seamless sharing inside mixed Tailwind + GoUILib workspaces.
func (m *Manager) ExportTailwindV4() string {
	def := m.Default()
	var b strings.Builder
	b.WriteString("/* GoUILib v3.0.0 — Tailwind CSS v4 @theme bridge */\n")
	b.WriteString("@theme {\n")
	fmt.Fprintf(&b, "  --color-ui-canvas: var(--ui-bg-canvas, %s);\n", def.Colors.BgCanvas)
	fmt.Fprintf(&b, "  --color-ui-surface: var(--ui-bg-surface, %s);\n", def.Colors.BgSurface)
	fmt.Fprintf(&b, "  --color-ui-subtle: var(--ui-bg-subtle, %s);\n", def.Colors.BgSubtle)
	fmt.Fprintf(&b, "  --color-ui-ink: var(--ui-fg-primary, %s);\n", def.Colors.FgPrimary)
	fmt.Fprintf(&b, "  --color-ui-muted: var(--ui-fg-muted, %s);\n", def.Colors.FgMuted)
	fmt.Fprintf(&b, "  --color-ui-border: var(--ui-border-default, %s);\n", def.Colors.BorderDefault)
	fmt.Fprintf(&b, "  --color-ui-primary: var(--ui-primary, %s);\n", def.Colors.Primary.Base)
	fmt.Fprintf(&b, "  --color-ui-accent: var(--ui-accent, %s);\n", def.Colors.Accent.Base)
	fmt.Fprintf(&b, "  --color-ui-success: var(--ui-success, %s);\n", def.Colors.Success.Base)
	fmt.Fprintf(&b, "  --color-ui-warning: var(--ui-warning, %s);\n", def.Colors.Warning.Base)
	fmt.Fprintf(&b, "  --color-ui-danger: var(--ui-danger, %s);\n", def.Colors.Danger.Base)
	fmt.Fprintf(&b, "  --color-ui-info: var(--ui-info, %s);\n", def.Colors.Info.Base)
	b.WriteString("}\n")
	return b.String()
}
