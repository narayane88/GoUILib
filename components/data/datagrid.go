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
	PageSize       int    // initial rows per page (e.g. 10); 0 disables pagination unless PageSizes is set
	PageSizes      []int  // selectable page sizes (e.g. []int{10, 20, 50}); defaults to [10, 20, 50] when PageSize > 0
	AllowShowAll    bool   // adds an "All" option to the rows-per-page dropdown
	AllowFullScreen bool   // adds a Fullscreen toggle button expanding the DataGrid cleanly across any device screen
	MaxHeight       string // optional scrollable table container max-height (e.g. "380px")
	RemoteURL       string // optional server-side endpoint for remote search/sort/filter/pagination via data-ui-swap
}

// buildPageItems returns page numbers with 0 representing an ellipsis gap ("...").
func buildPageItems(current, total int) []int {
	if total <= 7 {
		out := make([]int, total)
		for i := range out {
			out[i] = i + 1
		}
		return out
	}
	var out []int
	out = append(out, 1)
	start := current - 2
	end := current + 2
	if current <= 4 {
		start = 2
		end = 5
	} else if current >= total-3 {
		start = total - 4
		end = total - 1
	}
	if start > 2 {
		out = append(out, 0)
	}
	for p := start; p <= end; p++ {
		if p > 1 && p < total {
			out = append(out, p)
		}
	}
	if end < total-1 {
		out = append(out, 0)
	}
	out = append(out, total)
	return out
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
		showLbl := ctx.T("grid.show", "Show")
		entriesLbl := ctx.T("grid.entries", "entries")
		allEntriesLbl := ctx.T("grid.allEntries", "All")
		prevLbl := ctx.T("action.previous", "Previous")
		nextLbl := ctx.T("action.next", "Next")
		rangeTpl := ctx.T("grid.showingRange", "Showing {{from}} to {{to}} of {{total}} entries")

		// Determine pagination state
		paginated := p.PageSize > 0 || len(p.PageSizes) > 0
		pageSizes := p.PageSizes
		if paginated && len(pageSizes) == 0 {
			pageSizes = []int{10, 20, 50}
		}
		pageSize := p.PageSize
		if paginated && pageSize <= 0 {
			pageSize = pageSizes[0]
		}
		if paginated {
			found := false
			for _, ps := range pageSizes {
				if ps == pageSize {
					found = true
					break
				}
			}
			if !found {
				pageSizes = append([]int{pageSize}, pageSizes...)
			}
		}

		// Toolbar
		var toolbarKids []core.Node
		if p.Title != "" {
			toolbarKids = append(toolbarKids, core.H("span", core.Attrs{"class": "ui-dg-title"}, core.Text(p.Title)))
		}
		if paginated {
			opts := make([]core.Node, 0, len(pageSizes)+1)
			for _, ps := range pageSizes {
				oa := core.Attrs{"value": fmt.Sprintf("%d", ps)}
				oa.SetBool("selected", ps == pageSize)
				opts = append(opts, core.H("option", oa, core.Text(ctx.Digits(fmt.Sprintf("%d", ps)))))
			}
			if p.AllowShowAll {
				opts = append(opts, core.H("option", core.Attrs{"value": "0"}, core.Text(allEntriesLbl)))
			}
			selID := id + "-pagesize"
			toolbarKids = append(toolbarKids, core.H("label", core.Attrs{"class": "ui-dg-length", "for": selID},
				core.H("span", nil, core.Text(showLbl)),
				core.H("select", core.Attrs{
					"id":                  selID,
					"class":               "ui-select ui-dg-pagesize-select",
					"aria-label":          showLbl + " " + entriesLbl,
					"data-ui-dg-pagesize": id,
				}, opts...),
				core.H("span", nil, core.Text(entriesLbl)),
			))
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
		if p.AllowFullScreen {
			toolbarKids = append(toolbarKids, core.H("button", core.Attrs{
				"type":                  "button",
				"class":                 "ui-btn ui-btn-outline ui-tone-secondary ui-btn-sm ui-btn-icon ui-dg-fs-btn ui-no-print",
				"data-ui-dg-fullscreen": id,
				"aria-label":            "Toggle full screen table",
				"aria-pressed":          "false",
				"title":                 "Full Screen / Exit (Esc)",
			},
				core.H("span", core.Attrs{"class": "ui-dg-fs-open", "aria-hidden": "true"}, icons.Render(icons.Maximize, icons.Options{Size: core.SizeXS})),
				core.H("span", core.Attrs{"class": "ui-dg-fs-close", "aria-hidden": "true", "hidden": core.BoolAttrValue}, icons.Render(icons.Minimize, icons.Options{Size: core.SizeXS})),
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
			if paginated && pageSize > 0 && ri >= pageSize {
				trAttrs["hidden"] = core.BoolAttrValue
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

		totalRows := len(p.Rows)
		summaryText := fmt.Sprintf("%s / %s", ctx.Digits(fmt.Sprintf("%d", totalRows)), ctx.Digits(fmt.Sprintf("%d", totalRows)))
		var pagerNode core.Node
		if paginated {
			fromIdx := 0
			toIdx := 0
			if totalRows > 0 {
				fromIdx = 1
				toIdx = totalRows
				if pageSize > 0 && pageSize < totalRows {
					toIdx = pageSize
				}
			}
			s := strings.ReplaceAll(rangeTpl, "{{from}}", ctx.Digits(fmt.Sprintf("%d", fromIdx)))
			s = strings.ReplaceAll(s, "{{to}}", ctx.Digits(fmt.Sprintf("%d", toIdx)))
			s = strings.ReplaceAll(s, "{{total}}", ctx.Digits(fmt.Sprintf("%d", totalRows)))
			summaryText = s

			totalPages := 1
			if pageSize > 0 && totalRows > 0 {
				totalPages = (totalRows + pageSize - 1) / pageSize
			}
			pKids := make([]core.Node, 0, totalPages+4)
			prevAttrs := core.Attrs{
				"type":            "button",
				"class":           "ui-dg-page-btn ui-dg-page-nav",
				"data-ui-dg-page": "prev",
				"data-dg-id":      id,
				"aria-label":      prevLbl,
			}
			prevAttrs.SetBool("disabled", true)
			pKids = append(pKids, core.H("button", prevAttrs, core.Text(prevLbl)))
			for _, num := range buildPageItems(1, totalPages) {
				if num == 0 {
					pKids = append(pKids, core.H("span", core.Attrs{"class": "ui-dg-ellipsis", "aria-hidden": "true"}, core.Text("…")))
					continue
				}
				cls := "ui-dg-page-btn"
				pa := core.Attrs{
					"type":            "button",
					"class":           cls,
					"data-ui-dg-page": fmt.Sprintf("%d", num),
					"data-dg-id":      id,
				}
				if num == 1 {
					pa["class"] = core.Classes(cls, "is-active")
					pa["aria-current"] = "page"
				}
				pKids = append(pKids, core.H("button", pa, core.Text(ctx.Digits(fmt.Sprintf("%d", num)))))
			}
			nextAttrs := core.Attrs{
				"type":            "button",
				"class":           "ui-dg-page-btn ui-dg-page-nav",
				"data-ui-dg-page": "next",
				"data-dg-id":      id,
				"aria-label":      nextLbl,
			}
			nextAttrs.SetBool("disabled", totalPages <= 1)
			pKids = append(pKids, core.H("button", nextAttrs, core.Text(nextLbl)))

			pagerNode = core.H("nav", core.Attrs{
				"class":               "ui-dg-pager ui-no-print",
				"aria-label":          ctx.T("nav.pagination", "Pagination"),
				"data-ui-dg-pager":    id,
				"data-lbl-prev":       prevLbl,
				"data-lbl-next":       nextLbl,
			}, pKids...)
		}

		summaryAttrs := core.Attrs{
			"class":              "ui-dg-summary ui-caption",
			"data-ui-dg-summary": id,
			"data-dg-total":      fmt.Sprintf("%d", totalRows),
		}
		if paginated {
			summaryAttrs["data-dg-range-tpl"] = rangeTpl
		}
		footerCls := "ui-dg-footer"
		if paginated {
			footerCls = core.Classes(footerCls, "is-paginated")
		}
		summary := core.H("div", core.Attrs{"class": footerCls},
			core.H("span", summaryAttrs, core.Text(summaryText)),
			pagerNode,
		)

		wrapAttrs := core.Attrs{"class": "ui-table-wrap ui-dg-wrap"}
		if p.MaxHeight != "" {
			wrapAttrs["style"] = core.Style("max-height", p.MaxHeight)
			wrapAttrs["data-dg-fixed-maxh"] = "1"
		}
		rootAttrs := core.Attrs{"id": id, "class": "ui-datagrid", "data-ui-datagrid": id}
		if paginated {
			rootAttrs["data-dg-pagesize"] = fmt.Sprintf("%d", pageSize)
			rootAttrs["data-dg-page"] = "1"
		}
		if p.RemoteURL != "" {
			rootAttrs["data-ui-dg-remote"] = core.SafeURL(p.RemoteURL)
		}
		return core.H("div", rootAttrs,
			core.If(len(toolbarKids) > 0, core.H("div", core.Attrs{"class": "ui-dg-toolbar"}, toolbarKids...)),
			filterBar,
			bulkBar,
			core.H("div", wrapAttrs,
				core.H("table", core.Attrs{"class": tblCls},
					core.H("thead", nil, core.H("tr", nil, ths...)),
					core.H("tbody", nil, trs...),
				),
			),
			summary,
		).Render(ctx)
	})
}
