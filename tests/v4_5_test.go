package tests

import (
	"fmt"
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/assets"
	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/data"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func TestV45DataGridPaginationAndScroll(t *testing.T) {
	rows := make([]data.GridRow, 0, 216)
	for i := 1; i <= 216; i++ {
		no := fmt.Sprintf("ROW-%03d", i)
		rows = append(rows, data.GridRow{
			ID:         no,
			PlainCells: []string{no},
			Cells:      []core.Node{core.Text(no)},
		})
	}

	grid := data.DataGrid(data.DataGridProps{
		ID:           "pg-dg",
		Title:        "Records",
		PageSize:     10,
		PageSizes:    []int{10, 20, 50},
		AllowShowAll: true,
		MaxHeight:    "360px",
		StickyHeader: true,
		Columns:      []data.GridColumn{{Key: "no", Header: "Code", Sortable: true}},
		Rows:         rows,
	})

	// English SSR check
	ctxEN := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctxEN, "en", false)
	docEN, err := web.New().RenderPage(ctxEN, "Pagination EN", grid)
	if err != nil {
		t.Fatalf("RenderPage EN error: %v", err)
	}
	for _, want := range []string{
		`data-ui-dg-pagesize="pg-dg"`,
		`selected value="10"`,
		`value="20"`,
		`value="50"`,
		`value="0"`,
		`max-height: 360px`,
		`Showing 1 to 10 of 216 entries`,
		`data-ui-dg-page="prev"`,
		`data-ui-dg-page="1"`,
		`data-ui-dg-page="5"`,
		`ui-dg-ellipsis`,
		`data-ui-dg-page="22"`,
		`data-ui-dg-page="next"`,
	} {
		if !strings.Contains(docEN, want) {
			t.Errorf("EN DataGrid missing %q", want)
		}
	}
	// Rows beyond pageSize (10) must be hidden on initial SSR render
	tbStart := strings.Index(docEN, "<tbody>")
	tbEnd := strings.Index(docEN, "</tbody>")
	if tbStart < 0 || tbEnd < tbStart {
		t.Fatal("missing <tbody> in rendered DataGrid")
	}
	tbody := docEN[tbStart:tbEnd]
	if got := strings.Count(tbody, ` hidden`); got != 206 {
		t.Errorf("expected 206 hidden rows on initial page 1 (216 - 10), got %d", got)
	}
	if rep := audit.FullAudit("pg-en", docEN, theme.DefaultManager, i18n.DefaultCatalog); !rep.Pass() {
		t.Errorf("FullAudit failed:\n%s", rep.FormatText())
	}

	// Marathi Devanagari digits SSR check
	ctxMR := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctxMR, "mr", true)
	outMR := grid.Render(ctxMR)
	if !strings.Contains(outMR, "एकूण २१६ पैकी १ ते १० नोंदी") {
		t.Errorf("expected Marathi Devanagari range summary, got snippet around footer: %q", outMR[maxInt(0, len(outMR)-450):])
	}

	// JS & CSS tokens
	for _, tok := range []string{"dgBuildPages", "dgRenderPager", "data-ui-dg-pagesize", "data-ui-dg-page", "data-dg-range-tpl"} {
		if !strings.Contains(assets.BaseJS, tok) {
			t.Errorf("BaseJS missing %q", tok)
		}
	}
	for _, tok := range []string{".ui-dg-length", ".ui-dg-pager", ".ui-dg-page-btn", ".ui-dg-ellipsis", "scrollbar-gutter: stable"} {
		if !strings.Contains(assets.BaseCSS, tok) {
			t.Errorf("BaseCSS missing %q", tok)
		}
	}
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}
