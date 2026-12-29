package tests

import (
	"fmt"

	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/charts"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/theme"
)

func ExampleBarChart() {
	ctx := core.NewRenderContext()
	i18n.DefaultCatalog.ConfigureContext(ctx, "en", false)
	out := charts.BarChart(charts.BarChartProps{
		Title: "Quarterly",
		Data:  []charts.BarDatum{{Label: "Q1", Value: 40}, {Label: "Q2", Value: 65}},
	}).Render(ctx)
	fmt.Println(len(out) > 100)
	// Output: true
}

func Example_themeDealer() {
	res := theme.DefaultManager.Deal("fintech ledger", 1)
	fmt.Println(len(res) == 1 && res[0].Theme.ID != "")
	// Output: true
}

func Example_fullAudit() {
	rep := audit.FullAudit("ok", `<html lang="en"><head><meta name="viewport" content="width=device-width, initial-scale=1"></head><body><h1>Hello</h1></body></html>`, theme.DefaultManager, i18n.DefaultCatalog)
	fmt.Println(rep.Pass())
	// Output: true
}
