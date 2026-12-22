package core

import "fmt"

// Size represents a standardized component scale across GoUILib.
type Size string

const (
	SizeXS  Size = "xs"
	SizeSM  Size = "sm"
	SizeMD  Size = "md"
	SizeLG  Size = "lg"
	SizeXL  Size = "xl"
	Size2XL Size = "2xl"
)

// Tone represents a semantic color intent tied directly to theme tokens.
type Tone string

const (
	TonePrimary   Tone = "primary"
	ToneSecondary Tone = "secondary"
	ToneSuccess   Tone = "success"
	ToneWarning   Tone = "warning"
	ToneDanger    Tone = "danger"
	ToneInfo      Tone = "info"
	ToneNeutral   Tone = "neutral"
	ToneAccent    Tone = "accent"
)

// Renderer defines the pluggable backend contract for GoUILib.
// Web (HTTP/SSR) and Desktop (WebView/App Window) implement or wrap this contract.
type Renderer interface {
	Name() string
	RenderPage(ctx *RenderContext, title string, body Node) (string, error)
}

// EventBinding describes a declarative interactive event binding rendered as data attributes
// for progressive-enhancement JS or the Desktop IPC bridge.
type EventBinding struct {
	Event   string // e.g. "click", "change", "submit", "input"
	Action  string // e.g. "theme:set", "lang:set", "modal:open", or custom handler name
	Payload string // optional JSON or scalar payload
}

// Apply adds the event binding to attrs as data-ui-on-<event> attributes.
func (eb EventBinding) Apply(attrs Attrs) {
	if attrs == nil || eb.Event == "" || eb.Action == "" {
		return
	}
	key := fmt.Sprintf("data-ui-on-%s", eb.Event)
	attrs[key] = eb.Action
	if eb.Payload != "" {
		attrs[fmt.Sprintf("data-ui-%s-payload", eb.Event)] = eb.Payload
	}
}

// On creates a click/change/etc. EventBinding helper.
func On(event, action, payload string) EventBinding {
	return EventBinding{Event: event, Action: action, Payload: payload}
}

// IDGen provides deterministic or scoped element IDs for label/aria associations.
type IDGen struct {
	prefix string
	count  int
}

// NewIDGen returns an ID generator with the given prefix.
func NewIDGen(prefix string) *IDGen {
	if prefix == "" {
		prefix = "ui"
	}
	return &IDGen{prefix: prefix}
}

// Next returns the next unique ID.
func (g *IDGen) Next() string {
	g.count++
	return fmt.Sprintf("%s-%d", g.prefix, g.count)
}
