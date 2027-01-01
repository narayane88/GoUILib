package tests

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/assets"
	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/data"
	"github.com/narayane88/GoUILib/v4/components/overlays"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func TestV48PrintPreviewPDFAndDataGridFullscreen(t *testing.T) {
	ctx := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctx, "en", false)

	body := core.Fragment(
		overlays.PrintPickerButton("pp-1", "Print Preview (PDF)"),
		overlays.PrintPickerModal(overlays.PrintPickerProps{
			ID:         "pp-1",
			Title:      "Print Preview (PDF)",
			PreviewURL: "/print/preview",
			PDFURL:     "/print/preview?format=pdf",
		}),
		data.DataGrid(data.DataGridProps{
			ID:              "dg-fs",
			Title:           "Invoices",
			AllowFullScreen: true,
			PageSize:        10,
			PageSizes:       []int{10, 20, 50},
			Columns:         []data.GridColumn{{Key: "a", Header: "A"}},
			Rows:            []data.GridRow{{ID: "1", PlainCells: []string{"1"}, Cells: []core.Node{core.Text("1")}}},
		}),
	)

	doc, err := web.New().RenderPage(ctx, "Print & Fullscreen Test", body)
	if err != nil {
		t.Fatalf("RenderPage error: %v", err)
	}
	for _, want := range []string{
		`ui-print-preview-modal`,
		`data-print-src="/print/preview"`,
		`data-print-size="pp-1"`,
		`data-print-orient="pp-1"`,
		`href="/print/preview?format=pdf"`,
		`Print / Save as PDF`,
		`data-ui-dg-fullscreen="dg-fs"`,
	} {
		if !strings.Contains(doc, want) {
			t.Errorf("rendered HTML missing %q", want)
		}
	}
	for _, tok := range []string{
		".ui-print-preview-modal",
		".ui-print-paper.is-landscape",
		".ui-datagrid.is-fullscreen",
		".ui-datagrid.is-fullscreen .ui-dg-filters",
		".ui-input-wrap .ui-input:focus-visible",
		"box-sizing: border-box; padding-top: 0.35rem; padding-inline: 0.5rem;",
	} {
		if !strings.Contains(assets.BaseCSS, tok) {
			t.Errorf("BaseCSS missing %q", tok)
		}
	}
	if strings.Contains(assets.BaseCSS, "input.ui-input:not(.ui-input-wrap > .ui-input)") {
		t.Errorf("BaseCSS should not use fragile :not(.ui-input-wrap > .ui-input) selector")
	}
	for _, tok := range []string{"syncPrintPreview", "setDataGridFullscreen", "data-ui-dg-fullscreen"} {
		if !strings.Contains(assets.BaseJS, tok) {
			t.Errorf("BaseJS missing %q", tok)
		}
	}
	if rep := audit.FullAudit("v4.8 test", doc, theme.DefaultManager, i18n.DefaultCatalog); !rep.Pass() {
		t.Errorf("FullAudit failed:\n%s", rep.FormatText())
	}
}
