package data

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/core"
)

func TestEncodeCode128B(t *testing.T) {
	codes := EncodeCode128B("AB260001")
	if len(codes) != len("AB260001")+3 {
		t.Fatalf("expected %d symbols, got %d", len("AB260001")+3, len(codes))
	}
	if codes[0] != 104 {
		t.Fatalf("expected Start B (104), got %d", codes[0])
	}
	if codes[len(codes)-1] != 106 {
		t.Fatalf("expected Stop (106), got %d", codes[len(codes)-1])
	}
	if got := EncodeCode128B(""); len(got) != 0 {
		t.Fatalf("expected empty codes for empty input, got %v", got)
	}
}

func TestBarcodeAndLabelRender(t *testing.T) {
	ctx := core.NewRenderContext()
	svg := BarcodeSVG("AB-1001", 40, 1.5, true)
	if !strings.Contains(svg, "<svg") || !strings.Contains(svg, "<rect") || !strings.Contains(svg, "AB-1001") {
		t.Fatalf("invalid barcode SVG output: %s", svg)
	}

	node := Barcode(BarcodeProps{Value: "AB-1001", ShowText: true, Label: "SKU Tag"})
	out := node.Render(ctx)
	if !strings.Contains(out, "ui-barcode") || !strings.Contains(out, "SKU Tag") {
		t.Fatalf("unexpected Barcode HTML: %s", out)
	}

	lbl := BarcodeLabel(BarcodeLabelProps{
		Company:  "Bharat Traders",
		ItemName: "Cotton Formal Shirt",
		Meta:     "Size: L · Blue · D-204",
		Code:     "CL260009",
		MRP:      "MRP ₹1499.00",
		Price:    "₹1199.00",
	}).Render(ctx)
	for _, want := range []string{"ui-barcode-label", "Bharat Traders", "Cotton Formal Shirt", "Size: L", "CL260009", "₹1199.00"} {
		if !strings.Contains(lbl, want) {
			t.Fatalf("BarcodeLabel missing %q", want)
		}
	}
}
