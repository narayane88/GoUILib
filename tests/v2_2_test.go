package tests

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/assets"
)

func TestV22InteractionPrinciples(t *testing.T) {
	cssChecks := []struct {
		principle string
		token     string
	}{
		{"Pulse to confirm", ".ui-confirm-pulse"},
		{"Grow same element", ".ui-search-expand"},
		{"Grow panel", ".ui-grow-panel"},
		{"Blur icon swaps", "ui-icon-blur-in"},
		{"Rubber-band edges", "ui-edge-bounce-start"},
		{"Reveal with masks", "mask-image:"},
		{"Reveal clip-path", "ui-mask-curtain"},
		{"Stage the focus (backdrop blur)", "backdrop-filter: blur(6px)"},
		{"Stage the focus (form dim)", ".ui-form-staged:focus-within"},
		{"Fitts expanded hit target", ".ui-btn-icon.ui-btn-sm::before"},
		{"Hick progressive disclosure", ".ui-disclosure-more"},
		{"Doherty confirmed state", ".ui-btn.is-confirmed"},
	}
	for _, c := range cssChecks {
		if !strings.Contains(assets.BaseCSS, c.token) {
			t.Errorf("CSS missing %s token %q", c.principle, c.token)
		}
	}

	jsChecks := []struct {
		principle string
		token     string
	}{
		{"pulseConfirm helper", "function pulseConfirm("},
		{"blurSwap helper", "function blurSwap("},
		{"bounceEdge helper", "function bounceEdge("},
		{"stageFocusInside helper", "function stageFocusInside("},
		{"data-ui-confirm handler", "data-ui-confirm"},
		{"data-ui-expand-target handler", "data-ui-expand-target"},
		{"IntersectionObserver mask reveal", "IntersectionObserver"},
		{"window.goui.confirm API", "confirm: function"},
	}
	for _, c := range jsChecks {
		if !strings.Contains(assets.BaseJS, c.token) {
			t.Errorf("JS missing %s token %q", c.principle, c.token)
		}
	}
}
