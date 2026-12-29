package tests

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/assets"
	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/charts"
	"github.com/narayane88/GoUILib/v4/components/data"
	"github.com/narayane88/GoUILib/v4/components/forms"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func TestV24ChartsDataGridAndPowerForms(t *testing.T) {
	ctx := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctx, "mr", true)

	body := core.Fragment(
		charts.BarChart(charts.BarChartProps{
			Title:      "Rev <script>xss</script>",
			ShowValues: true,
			Data:       []charts.BarDatum{{Label: "Q1", Value: 42, Tone: core.TonePrimary}, {Label: "Q2", Value: 88, Tone: core.ToneSuccess}},
		}),
		charts.BarChart(charts.BarChartProps{
			Title:      "Horizontal Bars",
			Horizontal: true,
			ShowValues: true,
			Data:       []charts.BarDatum{{Label: "A", Value: 10}, {Label: "B", Value: 25}},
		}),
		charts.LineChart(charts.LineChartProps{
			Title:      "Trend",
			Labels:     []string{"J", "F", "M"},
			Area:       true,
			ShowDots:   true,
			ShowLegend: true,
			Series:     []charts.Series{{Name: "Users", Values: []float64{10, 20, 35}}},
		}),
		charts.DonutChart(charts.DonutChartProps{
			Title:       "Mix",
			CenterValue: "100%",
			ShowLegend:  true,
			Slices:      []charts.Slice{{Label: "UPI", Value: 60}, {Label: "Card", Value: 40}},
		}),
		charts.RadialGauge("SLA", 94, core.ToneSuccess, 100),
		charts.Heatmap("Activity", []int{0, 1, 2, 3, 4, 2}, 3, core.ToneSuccess),
		charts.MeterBar("Quota", []charts.MeterSegment{{Label: "Docs", Value: 40}, {Label: "Media", Value: 30}}, 100),
		data.DataGrid(data.DataGridProps{
			ID:            "dg-test",
			Title:         "Invoices",
			Searchable:    true,
			Selectable:    true,
			ExportCSV:     true,
			StackOnMobile: true,
			StatusFilters: []string{"Paid", "Pending"},
			Columns: []data.GridColumn{
				{Key: "id", Header: "ID", Sortable: true},
				{Key: "amt", Header: "Amount", Sortable: true, Numeric: true},
			},
			Rows: []data.GridRow{
				{ID: "1", Status: "Paid", PlainCells: []string{"INV-1", "500"}, Cells: []core.Node{core.Text("INV-1"), core.Text("₹500")}},
			},
		}),
		forms.Combobox(forms.ComboboxProps{
			ID: "cb-test", Name: "city", Multi: true,
			Options: []forms.ComboboxOption{{Value: "pune", Label: "Pune", Selected: true}},
		}),
		forms.TagInput("tag-test", "skills", "", []string{"Go"}),
		forms.DateRangePicker("dr-test", "from", "to", "2026-12-01", "2026-12-28"),
		forms.PasswordStrengthMeter(forms.InputProps{ID: "pw-test"}),
		forms.FormWizard("wiz-test", []forms.WizardStep{
			{Title: "One", Content: core.Text("A")},
			{Title: "Two", Content: core.Text("B")},
		}, "Finish"),
		forms.SignaturePad("sig-test", "sig", 300, 100),
		forms.DualRangeSlider("drg-test", "lo", "hi", 0, 100, 20, 80, "Budget"),
	)

	r := web.New()
	doc, err := r.RenderPage(ctx, "v2.4 Test", body)
	if err != nil {
		t.Fatalf("RenderPage error: %v", err)
	}

	// Ensure XSS in chart title is escaped
	if strings.Contains(doc, "<script>xss</script>") {
		t.Fatalf("XSS payload was not escaped inside chart SVG title")
	}

	wants := []string{
		"ui-bar-chart",
		"is-horizontal",
		"ui-line-chart",
		"ui-donut-chart",
		"ui-gauge",
		"ui-heatmap",
		"ui-meter-track",
		"४२", // Devanagari digits rendered inside BarChart
		`data-ui-dg-search="dg-test"`,
		`data-ui-dg-export="dg-test"`,
		`data-ui-dg-sort="dg-test"`,
		`data-ui-dg-select-all="dg-test"`,
		`data-ui-combobox="cb-test"`,
		`data-ui-tag-input="tag-test"`,
		`data-ui-dr-preset="dr-test"`,
		`data-ui-pw-strength="pw-test-meter"`,
		`data-ui-wizard="wiz-test"`,
		`data-ui-sig="sig-test"`,
		`data-ui-dual-range="drg-test"`,
		"/* GoUILib · v",
	}
	for _, w := range wants {
		if !strings.Contains(doc, w) {
			t.Errorf("rendered HTML missing %q", w)
		}
	}

	for _, tok := range []string{".ui-chart-bar", ".ui-donut-chart", ".ui-datagrid", ".ui-combobox", ".ui-tag-chip", ".ui-pw-meter", ".ui-wizard", ".ui-sig-canvas", ".ui-dual-range"} {
		if !strings.Contains(assets.BaseCSS, tok) {
			t.Errorf("BaseCSS missing %q", tok)
		}
	}
	for _, tok := range []string{"function dgSync(", "function dgExportCSV(", "function dgSort(", "function updatePwStrength(", "function updateDualRange(", "data-sig-id", "data-wiz-next"} {
		if !strings.Contains(assets.BaseJS, tok) {
			t.Errorf("BaseJS missing %q", tok)
		}
	}

	rep := audit.FullAudit("v2.4 test", doc, theme.DefaultManager, i18n.DefaultCatalog)
	if !rep.Pass() {
		t.Errorf("FullAudit failed:\n%s", rep.FormatText())
	}
}
