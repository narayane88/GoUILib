package data

import (
	"fmt"
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/icons"
)

// GridColumn describes a DataGrid column.
type GridColumn struct {
	Key      string
	Header   string
	Align    string // left, center, right
	Sortable bool
	Numeric  bool
}

// GridRow represents one row inside DataGrid.
type GridRow struct {
	ID         string
	Status     string      // optional filter pill value (e.g. "paid", "pending")
	Cells      []core.Node // rendered cell nodes (matching Columns length)
	PlainCells []string    // plain text values used for search, sort & CSV export
}

// DataGridProps configures a smart enterprise DataGrid with zero external dependencies.
type DataGridProps struct {
	ID             string
	Title          string
	Columns        []GridColumn
	Rows           []GridRow
	StatusFilters  []string // optional quick-filter pill values (e.g. []string{"Paid", "Review", "Active"})
	Selectable     bool     // enables row checkboxes + select-all + bulk count bar
	Searchable     bool     // enables instant client-side search input
	ExportCSV      bool     // enables one-click pure-JS CSV export button
	CSVFilename    string   // defaults to "export.csv"
	StackOnMobile  bool     // converts rows into labeled cards on < 640px
	Striped        bool
	StickyHeader   bool
	RemoteURL      string // optional server-side endpoint for remote search/sort/filter/pagination via data-ui-swap
}

// DataGrid renders an interactive, accessible enterprise table with instant search,
// column sorting (aria-sort), status filter pills, row selection, bulk action bar,
// one-click CSV export, live count summary, and mobile stacked card support.
func DataGrid(p DataGridProps) core.Node {
	return core.NodeFunc(func(ctx *core.RenderContext) string {
		id := p.ID
		if id == "" {
			id = "ui-datagrid"
		}
		csvName := p.CSVFilename
		if csvName == "" {
			csvName = "export.csv"
		}
		searchPH := ctx.T("grid.search", "Search rows...")
		exportLbl := ctx.T("grid.exportCSV", "Export CSV")
		allLbl := ctx.T("grid.all", "All")
		selectedLbl := ctx.T("grid.selected", "selected")
		clearLbl := ctx.T("grid.clearSelection", "Clear")

		// Toolbar
		var toolbarKids []core.Node
		if p.Title != "" {
			toolbarKids = append(toolbarKids, core.H("span", core.Attrs{"class": "ui-dg-title"}, core.Text(p.Title)))
		}
		if p.Searchable {
			sAttrs := core.Attrs{
				"type":              "search",
				"class":             "ui-input",
				"placeholder":       searchPH,
				"aria-label":        searchPH,
				"data-ui-dg-search": id,
				"inputmode":         "search",
				"enterkeyhint":      "search",
			}
			if p.RemoteURL != "" {
				sAttrs["data-ui-swap"] = core.SafeURL(p.RemoteURL)
				sAttrs["data-ui-target"] = "#" + id
				sAttrs["data-ui-debounce"] = "300"
			}
			toolbarKids = append(toolbarKids, core.H("div", core.Attrs{"class": "ui-input-wrap ui-input-sm ui-dg-search"},
				core.H("span", core.Attrs{"class": "ui-input-icon-left", "aria-hidden": "true"}, icons.Render(icons.SearchIcon, icons.Options{Size: core.SizeXS})),
				core.H("input", sAttrs),
			))
		}
		if p.ExportCSV {
			toolbarKids = append(toolbarKids, core.H("button", core.Attrs{
				"type":                 "button",
				"class":                "ui-btn ui-btn-outline ui-tone-secondary ui-btn-sm ui-dg-export ui-no-print",
				"data-ui-dg-export":    id,
				"data-dg-filename":     csvName,
			},
				icons.Render(icons.Download, icons.Options{Size: core.SizeXS}),
				core.H("span", core.Attrs{"class": "ui-btn-label"}, core.Text(exportLbl)),
			))
		}

		// Filter pills
		var filterBar core.Node
		if len(p.StatusFilters) > 0 {
			pills := []core.Node{
				core.H("button", core.Attrs{
					"type":              "button",
					"class":             "ui-genre-pill is-active",
					"aria-pressed":      "true",
					"data-ui-dg-filter": id,
					"data-dg-status":    "all",
				}, core.Text(allLbl)),
			}
			for _, st := range p.StatusFilters {
				pills = append(pills, core.H("button", core.Attrs{
					"type":              "button",
					"class":             "ui-genre-pill",
					"aria-pressed":      "false",
					"data-ui-dg-filter": id,
					"data-dg-status":    strings.ToLower(st),
				}, core.Text(st)))
			}
			filterBar = core.H("div", core.Attrs{"class": "ui-dg-filters ui-no-print", "role": "group", "aria-label": ctx.T("grid.filter", "Filter by status")}, pills...)
		}

		// Bulk bar (hidden until >= 1 row checked)
		bulkBar := core.If(p.Selectable, core.H("div", core.Attrs{
			"class":             "ui-dg-bulk ui-no-print",
			"data-ui-dg-bulk":   id,
			"hidden":            core.BoolAttrValue,
			"role":              "region",
			"aria-live":         "polite",
		},
			core.H("span", core.Attrs{"class": "ui-dg-bulk-count"},
				core.H("strong", core.Attrs{"data-ui-dg-bulk-num": id}, core.Text("0")),
				core.Text(" "+selectedLbl),
			),
			core.H("button", core.Attrs{
				"type":                  "button",
				"class":                 "ui-btn ui-btn-ghost ui-tone-secondary ui-btn-xs",
				"data-ui-dg-clear-sel":  id,
			}, core.Text(clearLbl)),
		))

		// Headers
		ths := make([]core.Node, 0, len(p.Columns)+1)
		if p.Selectable {
			ths = append(ths, core.H("th", core.Attrs{"scope": "col", "class": "ui-dg-chk-col", "data-dg-skip-export": "true"},
				core.H("input", core.Attrs{
					"type":                  "checkbox",
					"class":                 "ui-dg-check",
					"aria-label":            ctx.T("table.selectAll", "Select all rows"),
					"data-ui-dg-select-all": id,
				}),
			))
		}
		for ci, col := range p.Columns {
			thAttrs := core.Attrs{"scope": "col", "style": core.Style("text-align", col.Align)}
			if col.Sortable {
				thAttrs["aria-sort"] = "none"
				btn := core.H("button", core.Attrs{
					"type":            "button",
					"class":           "ui-dg-sort-btn",
					"data-ui-dg-sort": id,
					"data-dg-col":     fmt.Sprintf("%d", ci),
					"data-dg-numeric": fmt.Sprintf("%v", col.Numeric),
				},
					core.H("span", nil, core.Text(col.Header)),
					core.H("span", core.Attrs{"class": "ui-dg-sort-icon", "aria-hidden": "true"}, icons.Render(icons.ArrowUpDown, icons.Options{Size: core.SizeXS})),
				)
				ths = append(ths, core.H("th", thAttrs, btn))
			} else {
				ths = append(ths, core.H("th", thAttrs, core.Text(col.Header)))
			}
		}

		// Rows
		trs := make([]core.Node, 0, len(p.Rows))
		for ri, row := range p.Rows {
			rowID := row.ID
			if rowID == "" {
				rowID = fmt.Sprintf("%s-row-%d", id, ri)
			}
			var searchParts []string
			if len(row.PlainCells) > 0 {
				searchParts = append(searchParts, row.PlainCells...)
			}
			searchHay := strings.ToLower(strings.Join(searchParts, " "))
			tds := make([]core.Node, 0, len(p.Columns)+1)
			if p.Selectable {
				tds = append(tds, core.H("td", core.Attrs{"class": "ui-dg-chk-col", "data-label": "", "data-dg-skip-export": "true"},
					core.H("input", core.Attrs{
						"type":               "checkbox",
						"class":              "ui-dg-check",
						"aria-label":         ctx.T("table.selectRow", "Select row"),
						"data-ui-dg-row-chk": id,
						"value":              rowID,
					}),
				))
			}
			for ci, cell := range row.Cells {
				align, hdr := "", ""
				if ci < len(p.Columns) {
					align = p.Columns[ci].Align
					hdr = p.Columns[ci].Header
				}
				plain := ""
				if ci < len(row.PlainCells) {
					plain = row.PlainCells[ci]
				}
				tdAttrs := core.Attrs{
					"style":        core.Style("text-align", align),
					"data-dg-val":  plain,
				}
				if p.StackOnMobile && hdr != "" {
					tdAttrs["data-label"] = hdr
				}
				tds = append(tds, core.H("td", tdAttrs, cell))
			}
			trAttrs := core.Attrs{
				"data-ui-dg-row": "true",
				"data-dg-search": searchHay,
				"data-dg-status": strings.ToLower(row.Status),
			}
			trs = append(trs, core.H("tr", trAttrs, tds...))
		}

		tblCls := "ui-table ui-datagrid-table"
		if p.Striped {
			tblCls = core.Classes(tblCls, "is-striped")
		}
		if p.StackOnMobile {
			tblCls = core.Classes(tblCls, "is-stack-mobile")
		}
		if p.StickyHeader {
			tblCls = core.Classes(tblCls, "is-sticky-head")
		}

		summary := core.H("div", core.Attrs{"class": "ui-dg-footer"},
			core.H("span", core.Attrs{"class": "ui-caption", "data-ui-dg-summary": id, "data-dg-total": fmt.Sprintf("%d", len(p.Rows))},
				core.Text(fmt.Sprintf("%s / %s", ctx.Digits(fmt.Sprintf("%d", len(p.Rows))), ctx.Digits(fmt.Sprintf("%d", len(p.Rows))))),
			),
		)

		rootAttrs := core.Attrs{"id": id, "class": "ui-datagrid", "data-ui-datagrid": id}
		if p.RemoteURL != "" {
			rootAttrs["data-ui-dg-remote"] = core.SafeURL(p.RemoteURL)
		}
		return core.H("div", rootAttrs,
			core.If(len(toolbarKids) > 0, core.H("div", core.Attrs{"class": "ui-dg-toolbar"}, toolbarKids...)),
			filterBar,
			bulkBar,
			core.H("div", core.Attrs{"class": "ui-table-wrap ui-dg-wrap"},
				core.H("table", core.Attrs{"class": tblCls},
					core.H("thead", nil, core.H("tr", nil, ths...)),
					core.H("tbody", nil, trs...),
				),
			),
			summary,
		).Render(ctx)
	})
}
