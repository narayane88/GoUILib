package tests

import (
	"strings"
	"testing"

	"github.com/narayane88/GoUILib/v4/components/overlays"
	"github.com/narayane88/GoUILib/v4/components/rbac"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/printkit"
	"github.com/narayane88/GoUILib/v4/render/web"
)

func TestRBACMatrixAndExpand(t *testing.T) {
	mods := []rbac.Module{
		{
			Code:      "orders",
			Label:     "ORDERS",
			SubMenus:  []string{"List", "Create"},
			LegacyMap: map[string][]string{"read": {"orders.view"}, "write": {"orders.manage"}},
		},
	}
	actions := rbac.DefaultActions()
	if len(actions) != 7 {
		t.Fatalf("expected 7 default RBAC actions, got %d", len(actions))
	}
	expanded := rbac.ExpandPermissions(mods, actions, map[string]bool{"orders.read": true, "orders.export": true})
	if !expanded["orders.read"] || !expanded["orders.view"] || !expanded["orders.export"] {
		t.Fatalf("unexpected expanded permissions: %#v", expanded)
	}
	if expanded["orders.write"] || expanded["orders.manage"] {
		t.Fatalf("did not expect write/manage in expanded permissions: %#v", expanded)
	}

	node := rbac.Matrix(rbac.MatrixProps{
		ID:         "test-rbac",
		FormAction: "/roles/save",
		CSRFToken:  "tok123",
		RoleID:     "2",
		RoleCode:   "manager",
		RoleName:   "Manager",
		RoleTabs:   []rbac.RoleTab{{Label: "Manager", Href: "/roles?id=2", Active: true}},
		Modules:    mods,
		Granted:    map[string]bool{"orders.read": true, "orders.print": true},
	})
	htmlStr, err := web.New().RenderPage(core.NewRenderContext(), "RBAC Test", node)
	if err != nil {
		t.Fatalf("RenderPage failed: %v", err)
	}
	for _, want := range []string{"ui-rbac-matrix", "ui-rbac-board", "ORDERS", "Show 2 sub-categories", "ui-rbac-sw-track", "Export", "Share"} {
		if !strings.Contains(htmlStr, want) {
			t.Fatalf("expected %q in rendered RBAC matrix HTML", want)
		}
	}
}

func TestPrintKitAndPickerModal(t *testing.T) {
	org := printkit.OrgHeader{
		NameEN:    "Test Org",
		NameMR:    "चाचणी संस्था",
		Tagline:   "Community Services",
		Phone:     "9999999999",
		PrintedBy: "admin",
		Lang:      "en",
	}
	lh := printkit.Letterhead(org)
	if !strings.Contains(lh, "Test Org") {
		t.Fatalf("letterhead missing org name: %s", lh)
	}
	doc := printkit.RenderHTML(printkit.DocumentOptions{
		Title:          "Sample Report",
		PageSize:       "A4",
		Orientation:    "landscape",
		BodyHTML:       lh + "<p>Report Body</p>",
		Org:            org,
		ShowPreviewBar: true,
		RawQuery:       "type=sample&format=preview",
	})
	for _, want := range []string{"@page { size: A4 landscape;", "Export PDF", "Report Body", "closePrintTab()"} {
		if !strings.Contains(doc, want) {
			t.Fatalf("expected %q in RenderHTML output", want)
		}
	}
	if got := printkit.ReplaceQueryParam("a=1&format=preview", "format", "pdf"); got != "a=1&format=pdf" {
		t.Fatalf("unexpected ReplaceQueryParam result: %s", got)
	}

	r := web.New()
	ctx := core.NewRenderContext()
	btnHTML, err := r.RenderPage(ctx, "Btn", overlays.PrintPickerButton("pm-test", "Print Menu"))
	if err != nil || !strings.Contains(btnHTML, `data-ui-print-open="pm-test"`) {
		t.Fatalf("PrintPickerButton unexpected output: err=%v html=%s", err, btnHTML)
	}
	modalHTML, err := r.RenderPage(ctx, "Modal", overlays.PrintPickerModal(overlays.PrintPickerProps{
		ID:    "pm-test",
		Items: []overlays.PrintItem{{Title: "Ledger", Subtitle: "Statement", Href: "/print?type=ledger"}},
	}))
	if err != nil || !strings.Contains(modalHTML, "ui-print-backdrop") || !strings.Contains(modalHTML, "Ledger") {
		t.Fatalf("PrintPickerModal unexpected output: err=%v html=%s", err, modalHTML)
	}
}
