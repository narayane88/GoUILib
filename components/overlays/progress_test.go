package overlays

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/core"
)

func TestRichSpinnerVariants(t *testing.T) {
	ctx := core.NewRenderContext()
	for _, v := range []SpinnerVariant{SpinnerRing, SpinnerDualRing, SpinnerDots, SpinnerPulse, SpinnerBars} {
		out := RichSpinner(core.SizeMD, core.TonePrimary, v, "Saving...").Render(ctx)
		if !strings.Contains(out, `role="status"`) {
			t.Fatalf("variant %s missing role=status: %s", v, out)
		}
		if !strings.Contains(out, "Saving...") {
			t.Fatalf("variant %s missing label: %s", v, out)
		}
	}
}

func TestProgressRingAndMilestones(t *testing.T) {
	ctx := core.NewRenderContext()
	ring := ProgressRing(ProgressRingProps{
		Percent:   75,
		WordLabel: "Almost Complete",
		SubLabel:  "Add Bank details",
		Tone:      core.ToneSuccess,
	}).Render(ctx)
	if !strings.Contains(ring, `aria-valuenow="75"`) || !strings.Contains(ring, "Almost Complete") || !strings.Contains(ring, "75%") {
		t.Fatalf("unexpected ring output: %s", ring)
	}

	ms := ProgressMilestones([]MilestoneStep{
		{Label: "Personal", Done: true},
		{Label: "KYC", Active: true},
		{Label: "Bank"},
	}).Render(ctx)
	if !strings.Contains(ms, "is-done") || !strings.Contains(ms, "is-active") {
		t.Fatalf("unexpected milestones output: %s", ms)
	}
}
