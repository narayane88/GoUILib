package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"time"

	"github.com/narayane88/GoUILib/v4/audit"
	"github.com/narayane88/GoUILib/v4/components/buttons"
	"github.com/narayane88/GoUILib/v4/components/charts"
	"github.com/narayane88/GoUILib/v4/components/composite"
	"github.com/narayane88/GoUILib/v4/components/data"
	"github.com/narayane88/GoUILib/v4/components/forms"
	"github.com/narayane88/GoUILib/v4/components/layout"
	"github.com/narayane88/GoUILib/v4/components/navigation"
	"github.com/narayane88/GoUILib/v4/components/overlays"
	"github.com/narayane88/GoUILib/v4/components/typography"
	"github.com/narayane88/GoUILib/v4/core"
	"github.com/narayane88/GoUILib/v4/i18n"
	"github.com/narayane88/GoUILib/v4/icons"
	"github.com/narayane88/GoUILib/v4/render/desktop"
	"github.com/narayane88/GoUILib/v4/render/web"
	"github.com/narayane88/GoUILib/v4/theme"
)

func main() {
	mode := flag.String("mode", "web", "run mode: web or desktop")
	addr := flag.String("addr", ":8080", "HTTP listen address for web mode")
	googleFonts := flag.Bool("google-fonts", false, "load Noto Sans Devanagari from Google Fonts")
	flag.Parse()

	webOpts := web.Options{
		Themes:      theme.DefaultManager,
		Catalog:     i18n.DefaultCatalog,
		GoogleFonts: *googleFonts,
	}

	if *mode == "desktop" {
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
		defer stop()
		app := desktop.New(desktop.Config{
			Title:   "GoUILib Showcase — Desktop",
			Width:   1320,
			Height:  860,
			WebOpts: webOpts,
			OnAction: func(action, payload string) (map[string]any, error) {
				log.Printf("[IPC] action=%s payload=%s", action, payload)
				return map[string]any{
					"toast": fmt.Sprintf("Go Desktop IPC handled: %s", action),
					"tone":  "success",
				}, nil
			},
		})
		fmt.Println("Launching GoUILib Desktop window... Press Ctrl+C to exit.")
		if err := app.Run(ctx, buildShowcase); err != nil {
			log.Fatal(err)
		}
		return
	}

	renderer := web.New(webOpts)
	http.HandleFunc("/partial/ping", renderer.PartialHandler(func(ctx *core.RenderContext, _ *http.Request) core.Node {
		return typography.DotBadge(
			t3(ctx, "Swapped at ", "अपडेट समय ", "अद्ययावत वेळ ")+ctx.Digits(time.Now().Format("15:04:05")),
			core.ToneSuccess,
		)
	}))
	http.HandleFunc("/", renderer.Handler(func(ctx *core.RenderContext) string {
		switch ctx.Lang() {
		case "mr":
			return "GoUILib — मराठी UI लायब्ररी शोकेस"
		case "hi":
			return "GoUILib — हिन्दी UI लाइब्रेरी शोकेस"
		default:
			return "GoUILib — Rich Go UI Library Showcase"
		}
	}, buildShowcase))

	fmt.Printf("GoUILib Showcase running at http://localhost%s\n", *addr)
	log.Fatal(http.ListenAndServe(*addr, nil))
}

func t3(ctx *core.RenderContext, en, hi, mr string) string {
	switch ctx.Lang() {
	case "hi":
		return hi
	case "mr":
		return mr
	default:
		return en
	}
}

func buildShowcase(ctx *core.RenderContext) core.Node {
	brand := core.Fragment(
		core.H("span", core.Attrs{"style": "color: var(--ui-primary); display: inline-flex;"}, icons.Render(icons.Layers, icons.Options{Size: core.SizeLG})),
		core.Text("GoUILib"),
		typography.Badge("v4.0", core.TonePrimary, typography.BadgeSoft),
	)

	navLinks := []navigation.NavLink{
		{Label: t3(ctx, "Themes", "थीम", "थीम"), Href: "#themes", Icon: icons.Palette},
		{Label: t3(ctx, "Buttons", "बटन", "बटणे"), Href: "#buttons", Icon: icons.Zap},
		{Label: t3(ctx, "Icons", "आयकन", "आयकॉन"), Href: "#icons", Icon: icons.Sparkles},
		{Label: t3(ctx, "Forms", "फ़ॉर्म", "फॉर्म"), Href: "#forms", Icon: icons.Sliders},
		{Label: t3(ctx, "Components", "कंपोनेंट", "घटक"), Href: "#data", Icon: icons.Grid},
	}

	// Recommended default for new projects: compact icon-based Language & Theme list menus
	// Keeps desktop AND mobile headers crisp, single-row, and uncluttered.
	navActions := core.Fragment(
		composite.LanguageIconMenu(i18n.DefaultCatalog, composite.IconMenuOptions{IncludeDigits: true}),
		composite.ThemeIconMenu(theme.DefaultManager, ctx.Theme()),
		buttons.ThemeToggleButton(core.SizeSM),
	)

	hero := core.H("section", core.Attrs{"class": "ui-hero"},
		typography.Badge(
			t3(ctx, "Web + Desktop • EN / हिन्दी / मराठी", "वेब + डेस्कटॉप • EN / हिन्दी / मराठी", "वेब + डेस्कटॉप • EN / हिन्दी / मराठी"),
			core.ToneAccent, typography.BadgeSoft, icons.Globe,
		),
		core.H("h1", core.Attrs{"class": "ui-hero-title"}, core.Text(t3(ctx,
			"Rich Go UI Library with Selection-Based Themes",
			"चयन-आधारित थीम के साथ समृद्ध Go UI लाइब्रेरी",
			"निवड-आधारित थीमसह समृद्ध Go UI लायब्ररी",
		))),
		core.H("p", core.Attrs{"class": "ui-hero-sub"}, core.Text(t3(ctx,
			fmt.Sprintf("%d material themes (50 crafted materials + 8 classic presets), %d SVG icons including WhatsApp/Facebook/Instagram & everyday life, quality audit gates, and native Marathi/Hindi Devanagari support.", len(theme.DefaultManager.List()), icons.Count()),
			fmt.Sprintf("%d मटीरियल थीम (50 मटीरियल थीम + 8 क्लासिक प्रीसेट), WhatsApp/Facebook/Instagram और रोज़मर्रा के %d SVG आइकन, ऑडिट गेट्स और हिन्दी/मराठी समर्थन।", len(theme.DefaultManager.List()), icons.Count()),
			fmt.Sprintf("%d मटेरियल थीम (50 मटेरियल थीम + 8 क्लासिक प्रीसेट), WhatsApp/Facebook/Instagram व दैनंदिन जीवनातील %d SVG आयकॉन, ऑडिट गेट्स आणि मराठी/हिन्दी समर्थन.", len(theme.DefaultManager.List()), icons.Count()),
		))),
		layout.HStack(layout.StackProps{Wrap: true, Gap: "0.65rem"},
			buttons.Gradient(t3(ctx, "Explore Buttons", "बटन देखें", "बटणे पहा"), buttons.WithIcon(icons.Rocket), buttons.WithHref("#buttons")),
			buttons.Outline(t3(ctx, "Open Modal", "मॉडल खोलें", "मॉडल उघडा"), buttons.WithIcon(icons.Layers), func(p *buttons.Props) {
				p.Attrs = core.Attrs{"data-ui-modal-open": "demo-modal"}
			}),
			buttons.Secondary(t3(ctx, "Open Drawer", "ड्रॉअर खोलें", "ड्रॉअर उघडा"), buttons.WithIcon(icons.PanelLeft), func(p *buttons.Props) {
				p.Attrs = core.Attrs{"data-ui-modal-open": "demo-drawer"}
			}),
			navigation.CommandPaletteTrigger("demo-cmd"),
		),
	)

	// Section 1: Theme Selector (50 Material Themes + 8 Classic = 58 Themes)
	themesSec := layout.Section("themes",
		t3(ctx, fmt.Sprintf("Material Themes (%d Presets — Full Material Catalog)", len(theme.DefaultManager.List())),
			fmt.Sprintf("मटीरियल थीम (%d प्रीसेट — पूर्ण मटीरियल कैटलॉग)", len(theme.DefaultManager.List())),
			fmt.Sprintf("मटेरियल थीम (%d प्रीसेट — संपूर्ण मटेरियल संग्रह)", len(theme.DefaultManager.List()))),
		t3(ctx, "Search or filter by genre and click any material card to switch paper, ink, typography pairing, surface texture, and button physics instantaneously.",
			"खोजें या श्रेणी से फ़िल्टर करें और किसी भी कार्ड पर क्लिक करके पूरी थीम तुरंत बदलें।",
			"शोधा किंवा प्रकारानुसार फिल्टर करा आणि कोणत्याही कार्डवर क्लिक करून संपूर्ण थीम त्वरित बदला."),
		composite.ThemeSwatchGrid(theme.DefaultManager, ctx.Theme()),
	)

	// Section 2: Hairline Metric Strip (zero boxed clutter)
	kpiSec := layout.MetricStrip([]layout.StripMetric{
		{Value: fmt.Sprintf("%d", len(theme.DefaultManager.List())), Label: t3(ctx, "Material Themes", "मटीरियल थीम", "मटेरियल थीम"), Note: t3(ctx, "50 Material + 8 Classic", "50 मटीरियल + 8 क्लासिक", "50 मटेरियल + 8 क्लासिक")},
		{Value: fmt.Sprintf("%d", icons.Count()), Label: t3(ctx, "Vector Icons", "वेक्टर आइकन", "वेक्टर आयकॉन"), Note: t3(ctx, "15 categories incl. Social & India", "15 श्रेणियाँ (सोशल व इंडिया सहित)", "15 प्रकार (सोशल व इंडियासह)")},
		{Value: i18n.FormatINR(1245680, ctx.DevanagariDigits), Label: t3(ctx, "Revenue (INR)", "राजस्व (रुपये)", "महसूल (रुपये)"), Note: t3(ctx, "Indian grouping", "भारतीय संख्या प्रणाली", "भारतीय संख्या प्रणाली")},
		{Value: "3", Label: t3(ctx, "Languages", "भाषाएँ", "भाषा"), Note: "EN · हिन्दी · मराठी"},
	})

	// Section 2b: Editorial Layouts & Live Quality Audit
	rep := &audit.Report{Target: "GoUILib v2.0.0"}
	audit.CheckThemeContrast(theme.DefaultManager, rep)
	audit.CheckI18nParity(i18n.DefaultCatalog, rep)
	auditTone := core.ToneSuccess
	auditLabel := t3(ctx, "All Quality Gates Passed", "सभी गुणवत्ता गेट उत्तीर्ण", "सर्व गुणवत्ता गेट्स उत्तीर्ण")
	if !rep.Pass() {
		auditTone = core.ToneDanger
		auditLabel = fmt.Sprintf("%d FAIL", rep.FailCount)
	}
	deals := theme.DefaultManager.Deal("fintech ledger developer studio", 3)
	dealNodes := make([]core.Node, 0, len(deals))
	for _, d := range deals {
		dealNodes = append(dealNodes, layout.HStack(layout.StackProps{Justify: "between", Gap: "0.75rem"},
			core.H("div", nil,
				core.H("strong", nil, core.Text(d.Theme.Name+" ")),
				typography.Caption("("+string(d.Theme.Genre)+")"),
			),
			buttons.Outline(t3(ctx, "Try", "लागू करें", "वापरा"), buttons.WithSize(core.SizeXS), func(p *buttons.Props) {
				p.Attrs = core.Attrs{"data-ui-set-theme": d.Theme.ID}
			}),
		))
	}
	editorialSec := layout.Section("craft",
		t3(ctx, "v2.0 Craft — Editorial Layouts, Dealer & Quality Audit", "v2.0 क्राफ्ट — संपादकीय लेआउट, डीलर और ऑडिट", "v2.0 क्राफ्ट — संपादकीय लेआउट, डीलर आणि ऑडिट"),
		t3(ctx, "Hairline feature ledgers, asymmetric bento grids, prompt-based theme dealing, and automated Floor/Reflex quality checks.",
			"हेयरलाइन लेजर, असिमेट्रिक बेंटो ग्रिड, प्रॉम्प्ट थीम डीलर और स्वचालित गुणवत्ता ऑडिट।",
			"हेअरलाइन लेजर, असिमेट्रिक बेंटो ग्रिड, प्रॉम्प्ट थीम डीलर आणि स्वयंचलित गुणवत्ता ऑडिट."),
		layout.BentoGrid(3, []layout.BentoItem{
			{
				Span:  2,
				Title: t3(ctx, "Feature Ledger", "फ़ीचर लेजर", "वैशिष्ट्य लेजर"),
				Meta:  "layout.FeatureLedger",
				Content: layout.FeatureLedger([]layout.LedgerRow{
					{Title: t3(ctx, "Material Themes (No Generic Slop)", "मटीरियल थीम", "मटेरियल थीम"), Detail: t3(ctx, "Cobalt keycaps, Studio dot-grid proof paper, Atelier linen, Dusk smoked glass, Kiln clay, and Terminal phosphor grid.", "कोबाल्ट कीकैप्स, स्टूडियो डॉट-ग्रिड, अटेलियर लिनन, डस्क स्मोक ग्लास, किल्न क्ले और टर्मिनल ग्रिड।", "कोबाल्ट कीकॅप्स, स्टुडिओ डॉट-ग्रिड, अटेलियर लिनन, डस्क स्मोक ग्लास, किल्न क्ले आणि टर्मिनल ग्रिड."), Meta: "6 new"},
					{Title: t3(ctx, "Automated Quality Linter", "स्वचालित गुणवत्ता लिंटर", "स्वयंचलित गुणवत्ता लिंटर"), Detail: t3(ctx, "audit.CheckHTML + cmd/gouilint verify XSS safety, ARIA labels, Devanagari lang tags, WCAG contrast, and EN/HI/MR key parity.", "XSS सुरक्षा, ARIA लेबल, देवनागरी lang टैग, WCAG कंट्रास्ट और EN/HI/MR की जाँच।", "XSS सुरक्षा, ARIA लेबल, देवनागरी lang टॅग, WCAG कॉन्ट्रास्ट आणि EN/HI/MR ची तपासणी."), Meta: "audit/"},
					{Title: t3(ctx, "Zero-Dependency Go 1.26", "जीरो-डिपेंडेंसी Go 1.26", "झिरो-डिपेंडन्सी Go 1.26"), Detail: t3(ctx, "Install directly via go get github.com/narayane88/GoUILib/v4@v4.0.0 — works identically on Web and Desktop.", "go get github.com/narayane88/GoUILib/v4@v4.0.0 से सीधे इंस्टॉल करें।", "go get github.com/narayane88/GoUILib/v4@v4.0.0 ने थेट इन्स्टॉल करा."), Meta: "pure Go"},
				}),
			},
			{
				Span:   1,
				Accent: true,
				Title:  t3(ctx, "Theme Dealer & Audit", "थीम डीलर और ऑडिट", "थीम डीलर आणि ऑडिट"),
				Meta:   "theme.Deal()",
				Content: layout.VStack(layout.StackProps{Gap: "0.75rem"},
					typography.DotBadge(auditLabel, auditTone),
					typography.Caption(fmt.Sprintf("%d/%d WCAG + i18n checks • %d FAIL • %d REFLEX",
						len(theme.DefaultManager.AuditContrast())+len(i18n.DefaultCatalog.RawKeys("en")),
						len(theme.DefaultManager.AuditContrast())+len(i18n.DefaultCatalog.RawKeys("en")),
						rep.FailCount, rep.ReflexCount)),
					layout.Divider(""),
					typography.Caption(t3(ctx, "Suggested for “fintech ledger developer studio”:", "“fintech ledger developer studio” के लिए सुझाव:", "“fintech ledger developer studio” साठी शिफारस:")),
					layout.VStack(layout.StackProps{Gap: "0.45rem"}, dealNodes...),
				),
			},
		}),
	)

	// Section 3: Complete Button Catalog
	buttonsSec := layout.Section("buttons",
		t3(ctx, "All Button Types", "सभी प्रकार के बटन", "सर्व प्रकारची बटणे"),
		t3(ctx, "Solid, soft, outline, ghost, link, gradient, semantic tones, sizes, shapes, icon-only, loading, toggle, copy, split, group, segmented & FAB.",
			"सॉलिड, सॉफ्ट, आउटलाइन, घोस्ट, लिंक, ग्रेडिएंट, सभी आकार, शेप, आइकन, लोडिंग, टॉगल, कॉपी, स्प्लिट और ग्रुप बटन।",
			"सॉलिड, सॉफ्ट, आउटलाइन, घोस्ट, लिंक, ग्रेडिएंट, आकार, गोलाकार, आयकॉन, लोडिंग, टॉगल, कॉपी, स्प्लिट, ग्रुप आणि FAB बटणे."),
		layout.Grid(2, "1rem",
			layout.Card(layout.CardProps{Title: t3(ctx, "Variants & Semantic Tones", "वेरिएंट और सिमैंटिक टोन", "वेरिएंट आणि रंग टोन")},
				layout.VStack(layout.StackProps{Gap: "0.85rem"},
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.5rem"},
						buttons.Primary(ctx.T("action.save", "Save"), buttons.WithIcon(icons.Save)),
						buttons.Secondary(ctx.T("action.edit", "Edit"), buttons.WithIcon(icons.Edit)),
						buttons.Outline(ctx.T("action.filter", "Filter"), buttons.WithIcon(icons.Filter)),
						buttons.Ghost(ctx.T("action.refresh", "Refresh"), buttons.WithIcon(icons.Refresh)),
						buttons.LinkButton(ctx.T("action.viewAll", "View All"), buttons.WithIconRight(icons.ArrowRight)),
						buttons.Gradient(t3(ctx, "Upgrade", "अपग्रेड", "अपग्रेड"), buttons.WithIcon(icons.Sparkles)),
					),
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.5rem"},
						buttons.Success(t3(ctx, "Approve", "स्वीकृत", "मंजूर"), buttons.WithIcon(icons.CheckCircle)),
						buttons.Warning(t3(ctx, "Caution", "चेतावनी", "सूचना"), buttons.WithIcon(icons.AlertTriangle)),
						buttons.Danger(ctx.T("action.delete", "Delete"), buttons.WithIcon(icons.Trash)),
						buttons.Info(t3(ctx, "Details", "विवरण", "तपशील"), buttons.WithIcon(icons.Info)),
					),
				),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Sizes, Shapes & States", "आकार, शेप और स्टेट", "आकार, रूप आणि स्थिती")},
				layout.VStack(layout.StackProps{Gap: "0.85rem"},
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.5rem", Align: "center"},
						buttons.Primary("XS", buttons.WithSize(core.SizeXS)),
						buttons.Primary("SM", buttons.WithSize(core.SizeSM)),
						buttons.Primary("MD", buttons.WithSize(core.SizeMD)),
						buttons.Primary("LG", buttons.WithSize(core.SizeLG)),
						buttons.Primary("XL", buttons.WithSize(core.SizeXL)),
					),
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.5rem", Align: "center"},
						buttons.Outline(t3(ctx, "Square", "चौकोर", "चौकोनी"), buttons.WithShape(buttons.ShapeSquare)),
						buttons.Outline(t3(ctx, "Pill", "पिल", "पिल"), buttons.WithShape(buttons.ShapePill)),
						buttons.Primary(ctx.T("action.loading", "Loading..."), buttons.WithLoading(ctx.T("action.loading", "Loading..."))),
						buttons.Primary(t3(ctx, "Disabled", "अक्षम", "बंद"), buttons.WithDisabled(true)),
						buttons.Primary(t3(ctx, "Inbox", "इनबॉक्स", "इनबॉक्स"), buttons.WithIcon(icons.Inbox), buttons.WithBadge("12")),
					),
				),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Icon, Copy, Toggle & Upload", "आइकन, कॉपी, टॉगल और अपलोड", "आयकॉन, कॉपी, टॉगल आणि अपलोड")},
				layout.HStack(layout.StackProps{Wrap: true, Gap: "0.6rem"},
					buttons.Icon(icons.SearchIcon, ctx.T("action.search", "Search"), buttons.WithVariant(buttons.VariantOutline)),
					buttons.Icon(icons.Heart, "Like", buttons.WithTone(core.ToneDanger), buttons.WithVariant(buttons.VariantSoft), buttons.WithShape(buttons.ShapeCircle)),
					buttons.Icon(icons.Bell, "Notifications", buttons.WithTone(core.ToneWarning), buttons.WithVariant(buttons.VariantSolid), buttons.WithShape(buttons.ShapeCircle)),
					buttons.Icon(icons.Settings, ctx.T("nav.settings", "Settings"), buttons.WithVariant(buttons.VariantGhost)),
					buttons.Copy("", "go get github.com/narayane88/GoUILib/v4@v4.0.0"),
					buttons.ToggleButton(t3(ctx, "Bookmark", "बुकमार्क", "बुकमार्क"), icons.Bookmark, false),
					buttons.UploadButton("demo-upload", "files", "", "image/*,.pdf", true),
				),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Groups, Split, Segmented, Chips & FAB", "ग्रुप, स्प्लिट, सेगमेंटेड, चिप्स और FAB", "ग्रुप, स्प्लिट, सेगमेंटेड, चिप्स आणि FAB")},
				layout.VStack(layout.StackProps{Gap: "0.85rem"},
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.75rem", Align: "center"},
						buttons.Group(false,
							buttons.Outline(ctx.T("action.previous", "Prev"), buttons.WithIcon(icons.ChevronLeft)),
							buttons.Outline(ctx.T("action.today", "Today")),
							buttons.Outline(ctx.T("action.next", "Next"), buttons.WithIconRight(icons.ChevronRight)),
						),
						buttons.SplitButton("demo-split", ctx.T("action.download", "Download"), core.TonePrimary, buttons.VariantSolid, icons.Download, []buttons.SplitItem{
							{Label: "PDF Document", Icon: icons.FileText},
							{Label: "Spreadsheet (CSV)", Icon: icons.FileSpreadsheet},
							{Divider: true},
							{Label: ctx.T("action.delete", "Delete"), Icon: icons.Trash, Danger: true},
						}),
					),
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.75rem", Align: "center"},
						buttons.SegmentedControl("view", []buttons.SegmentOption{
							{Value: "grid", Label: t3(ctx, "Grid", "ग्रिड", "ग्रिड"), Icon: icons.Grid},
							{Value: "list", Label: t3(ctx, "List", "सूची", "यादी"), Icon: icons.LayoutList},
							{Value: "table", Label: t3(ctx, "Table", "तालिका", "तक्ता"), Icon: icons.TableIcon},
						}, "grid"),
						buttons.ChipButton("Go 1.26", icons.Code, true, false),
						buttons.ChipButton("मराठी", icons.Languages, false, true),
						buttons.FAB(buttons.FABProps{Icon: icons.Plus, Label: ctx.T("action.create", "Create"), Position: "inline"}),
					),
				),
			),
		),
	)

	// Section 4: Forms & Controls
	formsSec := layout.Section("forms",
		t3(ctx, "Forms & Input Controls", "फ़ॉर्म और इनपुट कंट्रोल", "फॉर्म आणि इनपुट घटक"),
		t3(ctx, "Complete inputs with icons, addons, password visibility toggle, stepper, slider, OTP, rating, switches & dropzone.",
			"आइकन, पासवर्ड टॉगल, स्टेपर, स्लाइडर, OTP, रेटिंग, स्विच और ड्रॉपज़ोन सहित सभी इनपुट।",
			"आयकॉन, पासवर्ड टॉगल, स्टेपर, स्लाइडर, OTP, रेटिंग, स्विच आणि फाइल ड्रॉपझोन."),
		layout.Grid(2, "1rem",
			layout.Card(layout.CardProps{Title: t3(ctx, "Text, Search, Password & Addons", "टेक्स्ट, खोज और पासवर्ड", "मजकूर, शोध आणि पासवर्ड")},
				layout.VStack(layout.StackProps{Gap: "0.85rem", Class: "ui-form-staged"},
					forms.FormField(forms.FieldProps{ID: "name", Label: t3(ctx, "Full Name", "पूरा नाम", "पूर्ण नाव"), Required: true},
						forms.TextInput(forms.InputProps{ID: "name", Placeholder: t3(ctx, "e.g. Rajesh Kulkarni", "उदा. राजेश कुलकर्णी", "उदा. राजेश कुलकर्णी"), IconLeft: icons.User, EnterKeyHint: "next", AutoComplete: "name"}),
					),
					forms.FormField(forms.FieldProps{ID: "amt", Label: t3(ctx, "Budget Amount", "बजट राशि", "अंदाजपत्रक रक्कम")},
						forms.TextInput(forms.InputProps{ID: "amt", Type: "number", Prefix: "₹", Suffix: "INR", Placeholder: "50000", InputMode: "decimal", EnterKeyHint: "next"}),
					),
					forms.FormField(forms.FieldProps{ID: "pw", Label: t3(ctx, "Password", "पासवर्ड", "पासवर्ड")},
						forms.PasswordInput(forms.InputProps{ID: "pw", Value: "Secret@123", EnterKeyHint: "done", AutoComplete: "current-password"}),
					),
					forms.SearchInput("demo-search", "q", "", ""),
				),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Select, Toggles, Slider, OTP & Rating", "चयन, टॉगल, स्लाइडर, OTP और रेटिंग", "निवड, टॉगल, स्लाइडर, OTP आणि रेटिंग")},
				layout.VStack(layout.StackProps{Gap: "0.9rem"},
					forms.FormField(forms.FieldProps{ID: "role", Label: t3(ctx, "Role", "भूमिका", "भूमिका")},
						forms.Select("role", "role", []forms.SelectOption{
							{Value: "admin", Label: t3(ctx, "Administrator", "प्रशासक", "प्रशासक")},
							{Value: "dev", Label: t3(ctx, "Developer", "डेवलपर", "डेव्हलपर"), Selected: true},
							{Value: "design", Label: t3(ctx, "Designer", "डिज़ाइनर", "डिझायनर")},
						}, ""),
					),
					layout.HStack(layout.StackProps{Wrap: true, Gap: "1.25rem"},
						forms.Checkbox("chk1", "chk", "1", t3(ctx, "Email updates", "ईमेल सूचना", "ईमेल अद्यतने"), "", true, false),
						forms.Switch("sw1", "sw", t3(ctx, "Auto-save", "ऑटो-सेव", "ऑटो-सेव्ह"), true, false),
						forms.NumberInput("qty", "qty", "4", "0", "99", "1"),
					),
					forms.Slider("vol", "vol", 0, 100, 68, 1, t3(ctx, "Font Comfort", "फ़ॉन्ट आराम", "फॉन्ट आराम")),
					layout.HStack(layout.StackProps{Wrap: true, Gap: "1.25rem", Align: "center"},
						forms.OTPInput("otp-demo", "otp", 4),
						forms.Rating("stars", 4, 5),
						forms.ColorPicker("accent-pick", "accent", "#7c3aed", t3(ctx, "Accent", "एक्सेंट", "रंग")),
					),
				),
			),
		),
	)

	// Section 5: Navigation, Feedback & Overlays
	navFeedbackSec := layout.Section("feedback",
		t3(ctx, "Navigation, Alerts & Overlays", "नेविगेशन, अलर्ट और ओवरले", "नेव्हिगेशन, सूचना आणि ओव्हरले"),
		"",
		layout.Grid(2, "1rem",
			layout.Card(layout.CardProps{Title: t3(ctx, "Breadcrumbs, Tabs, Stepper & Pagination", "ब्रेडक्रंब, टैब, स्टेपर और पेजिनेशन", "ब्रेडक्रंब, टॅब, स्टेपर आणि पृष्ठ क्रमांक")},
				layout.VStack(layout.StackProps{Gap: "1rem"},
					navigation.Breadcrumbs([]navigation.NavLink{
						{Label: ctx.T("nav.home", "Home"), Href: "#"},
						{Label: "GoUILib", Href: "#"},
						{Label: t3(ctx, "Showcase", "शोकेस", "शोकेस")},
					}),
					navigation.Tabs("demo-tabs", navigation.TabsPill, []navigation.TabItem{
						{ID: "overview", Label: t3(ctx, "Overview", "सारांश", "सारांश"), Icon: icons.Home, Content: typography.Text(t3(ctx, "Unified Go components rendered cleanly on Web and Desktop.", "वेब और डेस्कटॉप पर समान रूप से चलने वाले Go कंपोनेंट।", "वेब आणि डेस्कटॉप दोन्हीवर अचूक दिसणारे Go घटक."))},
						{ID: "i18n", Label: "मराठी / हिन्दी", Icon: icons.Languages, Content: typography.Text("देवनागरी चाचणी: महाराष्ट्र, शिक्षण, ज्ञान, क्षमस्व, ळ आणि ऱ अक्षरे स्पष्ट दिसतात.")},
						{ID: "code", Label: "Go API", Icon: icons.Code, Content: typography.CodeBlock("go", `buttons.Primary("Save", buttons.WithIcon(icons.Save))`)},
					}),
					navigation.Stepper([]navigation.Step{
						{Title: t3(ctx, "Theme", "थीम", "थीम"), Done: true},
						{Title: t3(ctx, "Icons", "आइकन", "आयकॉन"), Done: true},
						{Title: t3(ctx, "Ship", "लॉन्च", "प्रकाशित"), Active: true},
					}),
					navigation.Pagination(2, 5, ""),
				),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Alerts, Progress, Toasts & Avatars", "अलर्ट, प्रोग्रेस, टोस्ट और अवतार", "सूचना, प्रगती, टोस्ट आणि अवतार")},
				layout.VStack(layout.StackProps{Gap: "0.75rem"},
					overlays.Alert(ctx.T("status.success", "Success"), t3(ctx, fmt.Sprintf("All %d themes passed WCAG contrast verification.", len(theme.DefaultManager.List())), fmt.Sprintf("सभी %d थीम कंट्रास्ट जाँच में उत्तीर्ण।", len(theme.DefaultManager.List())), fmt.Sprintf("सर्व %d थीम कॉन्ट्रास्ट तपासणीत उत्तीर्ण झाल्या.", len(theme.DefaultManager.List()))), core.ToneSuccess, true),
					overlays.Alert(ctx.T("status.warning", "Warning"), t3(ctx, "Devanagari line-height is automatically boosted for matras.", "मात्राओं के लिए देवनागरी लाइन-हाइट स्वतः बढ़ाई जाती है।", "काना-मात्रा स्पष्ट दिसण्यासाठी देवनागरी ओळ-अंतर वाढवले आहे."), core.ToneWarning, true),
					overlays.ProgressBar(t3(ctx, "Build Progress", "बिल्ड प्रगति", "बिल्ड प्रगती"), 78, core.TonePrimary, false, true),
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.6rem", Align: "center"},
						overlays.ToastTrigger(t3(ctx, "Success Toast", "सफल टोस्ट", "यशस्वी टोस्ट"), t3(ctx, "Saved successfully!", "सफलतापूर्वक सहेजा गया!", "यशस्वीरित्या जतन केले!"), core.ToneSuccess),
						overlays.ToastTrigger(t3(ctx, "Info Toast", "सूचना टोस्ट", "माहिती टोस्ट"), t3(ctx, "Theme synced across tabs.", "थीम सिंक हो गई।", "थीम अद्ययावत झाली."), core.ToneInfo),
						overlays.Spinner(core.SizeSM, core.TonePrimary, ctx.T("action.loading", "Loading...")),
						typography.AvatarGroup(
							typography.Avatar(typography.AvatarProps{Name: "Amit Deshmukh", Status: "online", Tone: core.TonePrimary}),
							typography.Avatar(typography.AvatarProps{Name: "प्रिया जोशी", Status: "away", Tone: core.ToneAccent}),
							typography.Avatar(typography.AvatarProps{Name: "राजेश कुलकर्णी", Tone: core.ToneSuccess}),
						),
					),
				),
			),
		),
	)

	// Section 6: Data Display & Calendar
	dataSec := layout.Section("data",
		t3(ctx, "Data Table, Calendar, Accordion & Timeline", "तालिका, कैलेंडर, अकॉर्डियन और टाइमलाइन", "तक्ता, दिनदर्शिका, अकॉर्डियन आणि टाइमलाइन"),
		"",
		layout.Grid(2, "1rem",
			layout.Card(layout.CardProps{Title: t3(ctx, "Sample Invoices", "नमूना चालान", "नमुना पावत्या"), Flush: true},
				data.Table(data.TableProps{
					Striped:       true,
					StackOnMobile: true,
					Columns: []data.Column{
						{Header: t3(ctx, "ID", "क्र.", "क्र.")},
						{Header: t3(ctx, "Project", "प्रोजेक्ट", "प्रकल्प")},
						{Header: t3(ctx, "Amount", "राशि", "रक्कम"), Align: "right"},
						{Header: t3(ctx, "Status", "स्थिति", "स्थिती")},
					},
					Rows: [][]core.Node{
						{core.Text(ctx.Digits("#101")), core.Text(t3(ctx, "Pune Portal", "पुणे पोर्टल", "पुणे पोर्टल")), core.Text(i18n.FormatINR(84500, ctx.DevanagariDigits)), typography.DotBadge(ctx.T("status.success", "Paid"), core.ToneSuccess)},
						{core.Text(ctx.Digits("#102")), core.Text(t3(ctx, "Mumbai App", "मुंबई ऐप", "मुंबई अ‍ॅप")), core.Text(i18n.FormatINR(142000, ctx.DevanagariDigits)), typography.DotBadge(t3(ctx, "Review", "समीक्षा", "तपासणी"), core.ToneWarning)},
						{core.Text(ctx.Digits("#103")), core.Text(t3(ctx, "Nagpur ERP", "नागपुर ERP", "नागपूर ERP")), core.Text(i18n.FormatINR(315000, ctx.DevanagariDigits)), typography.DotBadge(ctx.T("status.info", "Active"), core.ToneInfo)},
					},
				}),
			),
			layout.Grid(2, "1rem",
				data.CalendarMonth(2026, 12, 2, 31, 22),
				layout.VStack(layout.StackProps{Gap: "0.75rem"},
					data.Sparkline([]float64{12, 19, 15, 28, 24, 38, 34, 49}, 180, 48, core.TonePrimary),
					data.Accordion([]data.AccordionItem{
						{Title: t3(ctx, "Marathi & Hindi?", "मराठी व हिन्दी?", "मराठी आणि हिन्दी?"), Open: true, Content: typography.Muted(t3(ctx, "Built-in with Devanagari digit toggle and Marathi glyph shaping.", "देवनागरी अंक और सही मात्राओं के साथ अंतर्निर्मित समर्थन।", "देवनागरी अंक आणि मराठी जोडाक्षरांसह पूर्ण समर्थन."))},
						{Title: t3(ctx, "Desktop mode?", "डेस्कटॉप मोड?", "डेस्कटॉप मोड?"), Content: typography.Muted(t3(ctx, "Run with --mode=desktop to launch a standalone app window.", "अलग विंडो खोलने के लिए --mode=desktop के साथ चलाएं।", "स्वतंत्र विंडोसाठी --mode=desktop वापरून चालवा."))},
					}),
				),
			),
		),
	)

	// Section 2c: 9-Principle UX & Motion Craft Playground (v2.2.0)
	uxSec := layout.Section("craft-ux",
		t3(ctx, "UX & Motion Craft (v2.2 — 9 Principles)", "UX और मोशन क्राफ्ट (v2.2 — 9 सिद्धांत)", "UX आणि मोशन क्राफ्ट (v2.2 — 9 तत्त्वे)"),
		t3(ctx, "Pulse to confirm, grow the same element, blur icon swaps, rubber-band edges, reveal with masks, stage the focus, Fitts, Hick & Doherty.",
			"पल्स कन्फ़र्म, ग्रो एलिमेंट, ब्लर आइकन स्वैप, रबर-बैंड एज, मास्क रिवील, स्टेज्ड फ़ोकस, फिट्स, हिक और डोहर्टी।",
			"पल्स कन्फर्म, ग्रो एलिमेंट, ब्लर आयकॉन स्वॅप, रबर-बँड एज, मास्क रिव्हील, स्टेज्ड फोकस, फिट्स, हिक आणि डोहर्टी."),
		layout.BentoGrid(3, []layout.BentoItem{
			{
				Span:  2,
				Title: t3(ctx, "Interactive Motion Demo", "इंटरैक्टिव मोशन डेमो", "इंटरअ‍ॅक्टिव्ह मोशन डेमो"),
				Meta:  "Pulse · Grow · Blur · Reveal · Doherty",
				Content: layout.VStack(layout.StackProps{Gap: "0.9rem"},
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.6rem", Align: "center"},
						buttons.Primary(t3(ctx, "Save & Pulse", "सहेजें व पल्स", "जतन करा व पल्स"), buttons.WithIcon(icons.Check), func(p *buttons.Props) {
							p.Attrs = core.Attrs{
								"data-ui-confirm":       t3(ctx, "Saved instantaneously!", "तुरंत सहेजा गया!", "तात्काळ जतन झाले!"),
								"data-ui-confirm-label": t3(ctx, "Saved!", "सहेजा गया!", "जतन झाले!"),
							}
						}),
						buttons.Outline(t3(ctx, "Show options", "विकल्प दिखाएं", "पर्याय दाखवा"), buttons.WithIcon(icons.ChevronDown), func(p *buttons.Props) {
							p.Attrs = core.Attrs{
								"data-ui-expand-target": "hick-more-panel",
								"aria-expanded":         "false",
								"aria-controls":         "hick-more-panel",
								"data-label-more":       t3(ctx, "Show options", "विकल्प दिखाएं", "पर्याय दाखवा"),
								"data-label-less":       t3(ctx, "Hide options", "विकल्प छिपाएं", "पर्याय लपवा"),
							}
						}),
						core.H("div", core.Attrs{"class": "ui-input-wrap ui-input-sm ui-search-expand"},
							core.H("span", core.Attrs{"class": "ui-input-icon-left", "aria-hidden": "true"}, icons.Render(icons.SearchIcon, icons.Options{Size: core.SizeXS})),
							core.H("input", core.Attrs{"type": "search", "class": "ui-input", "placeholder": t3(ctx, "Focus to grow...", "बढ़ने के लिए फ़ोकस करें...", "मोठे होण्यासाठी फोकस करा..."), "aria-label": "Expandable search"}),
						),
					),
					core.H("div", core.Attrs{"id": "hick-more-panel", "class": "ui-panel ui-grow-panel", "hidden": core.BoolAttrValue},
						typography.Muted(t3(ctx,
							"Hick's Law: progressive disclosure keeps primary actions calm while secondary settings grow cleanly inside the same container.",
							"हिक का नियम: मुख्य विकल्प स्पष्ट रहते हैं और अतिरिक्त सेटिंग्स ज़रूरत पर सहजता से खुलती हैं।",
							"हिकचा नियम: मुख्य पर्याय स्पष्ट राहतात आणि अतिरिक्त सेटिंग्ज गरजेनुसार सहजपणे उघडतात.")),
					),
					core.H("div", core.Attrs{"data-ui-reveal": "true", "class": "ui-panel"},
						typography.Caption("Fitts · Hick · Doherty"),
						typography.Text(t3(ctx,
							"Expanded hit targets around compact icons, single-primary action hierarchy, blurred optical icon swaps (try Password eye or Theme Moon/Sun), rubber-band scroll edges, and <160ms instant response.",
							"बड़े क्लिक क्षेत्र, स्पष्ट मुख्य बटन, ब्लर आइकन स्वैप, रबर-बैंड स्क्रॉल और त्वरित <160ms प्रतिक्रिया।",
							"मोठे क्लिक क्षेत्र, स्पष्ट मुख्य बटण, ब्लर आयकॉन स्वॅप, रबर-बँड स्क्रोल आणि तात्काळ <160ms प्रतिसाद.")),
					),
				),
			},
			{
				Span:  1,
				Title: t3(ctx, "9 Principles Built-In", "9 सिद्धांत अंतर्निर्मित", "9 तत्त्वे अंगभूत"),
				Meta:  "v2.2.0",
				Content: layout.FeatureLedger([]layout.LedgerRow{
					{Index: "01", Title: "Pulse to confirm", Meta: "ring"},
					{Index: "02", Title: "Grow same element", Meta: "morph"},
					{Index: "03", Title: "Blur icon swaps", Meta: "4px"},
					{Index: "04", Title: "Rubber-band edges", Meta: "spring"},
					{Index: "05", Title: "Reveal with masks", Meta: "clip"},
					{Index: "06", Title: "Stage the focus", Meta: "blur+dim"},
					{Index: "07", Title: "Fitts's Law", Meta: ">=44px"},
					{Index: "08", Title: "Hick's Law", Meta: "calm"},
					{Index: "09", Title: "Doherty Threshold", Meta: "<160ms"},
				}),
			},
		}),
	)

	// Section 7: Searchable Vector Icon Gallery
	iconSec := layout.Section("icons",
		fmt.Sprintf("%s (%s)", t3(ctx, "Scalable Vector Icon Library", "स्केलेबल वेक्टर आइकन लाइब्रेरी", "स्केलेबल वेक्टर आयकॉन लायब्ररी"), ctx.Digits(fmt.Sprintf("%d", icons.Count()))),
		t3(ctx, "Click any symbol to copy its Go constant name. Every icon inherits theme color automatically.",
			"किसी भी आइकन का Go नाम कॉपी करने के लिए क्लिक करें।",
			"कोणत्याही आयकॉनचे Go नाव कॉपी करण्यासाठी क्लिक करा."),
		composite.IconGallery(""),
	)

	// Overlays (Modal & Drawer)
	modal := overlays.Modal(overlays.ModalProps{
		ID:       "demo-modal",
		Title:    t3(ctx, "Quick Dialog", "त्वरित संवाद", "झटपट संवाद"),
		Subtitle: t3(ctx, "Press Escape or click outside to close.", "बंद करने के लिए Escape दबाएं।", "बंद करण्यासाठी Escape दाबा."),
		Body:     typography.Text(t3(ctx, fmt.Sprintf("GoUILib modals blur & stage focus seamlessly across all %d themes and languages.", len(theme.DefaultManager.List())), fmt.Sprintf("GoUILib मॉडल सभी %d थीम और भाषाओं के साथ सहज रूप से बदलते हैं।", len(theme.DefaultManager.List())), fmt.Sprintf("GoUILib मॉडल्स सर्व %d थीम आणि भाषांनुसार आपोआप बदलतात.", len(theme.DefaultManager.List())))),
		Footer: core.Fragment(
			buttons.Ghost(ctx.T("action.cancel", "Cancel"), func(p *buttons.Props) { p.Attrs = core.Attrs{"data-ui-modal-close": "demo-modal"} }),
			buttons.Primary(ctx.T("action.confirm", "Confirm"), buttons.WithIcon(icons.Check), func(p *buttons.Props) {
				p.Attrs = core.Attrs{"data-ui-modal-close": "demo-modal", "data-ui-toast": ctx.T("status.success", "Success"), "data-toast-tone": "success"}
			}),
		),
	})

	drawer := overlays.Drawer("demo-drawer", t3(ctx, "Settings Drawer", "सेटिंग्स ड्रॉअर", "सेटिंग्ज ड्रॉअर"), "right",
		layout.VStack(layout.StackProps{Gap: "1rem"},
			typography.Label("", ctx.T("theme.choose", "Choose Theme"), false),
			composite.ThemeSelectDropdown(theme.DefaultManager, ctx.Theme()),
			layout.Divider(""),
			typography.Label("", ctx.T("lang.choose", "Choose Language"), false),
			composite.LanguageSelector(i18n.DefaultCatalog, "dropdown"),
			layout.Divider(""),
			forms.Switch("d-sw1", "dsw", t3(ctx, "Reduced motion", "कम एनीमेशन", "कमी अ‍ॅनिमेशन"), false, false),
			forms.FileDropzone("d-drop", "files", "", true),
		),
		buttons.Primary(ctx.T("action.done", "Done"), buttons.WithBlock(), func(p *buttons.Props) {
			p.Attrs = core.Attrs{"data-ui-modal-close": "demo-drawer"}
		}),
	)

	footer := core.H("footer", core.Attrs{"style": "padding: 2rem 0 3rem; text-align: center; color: var(--ui-fg-muted); font-size: 0.85rem;"},
		core.Text("GoUILib • Built with pure Go 1.26 • Web + Desktop • English, हिन्दी, मराठी"),
	)

	bottomNav := navigation.BottomNav([]navigation.NavLink{
		{Label: t3(ctx, "Themes", "थीम", "थीम"), Href: "#themes", Icon: icons.Palette, Active: true},
		{Label: t3(ctx, "Buttons", "बटन", "बटणे"), Href: "#buttons", Icon: icons.Zap},
		{Label: t3(ctx, "Forms", "फ़ॉर्म", "फॉर्म"), Href: "#forms", Icon: icons.Sliders},
		{Label: t3(ctx, "Icons", "आयकन", "आयकॉन"), Href: "#icons", Icon: icons.Sparkles},
	})

	// Section 2d: Enterprise Shell, Accessibility & Density Controls (v2.3.0)
	enterpriseSec := layout.Section("enterprise",
		t3(ctx, "Enterprise Shell, A11y & Density (v2.3)", "एंटरप्राइज़ शेल, सुलभता व डेंसिटी (v2.3)", "एंटरप्राइझ शेल, सुलभता व डेंसिटी (v2.3)"),
		t3(ctx, "AppShell, SkipLink, Ctrl+K CommandPalette, UserMenu, NotificationCenter, global density modes, focus traps, CSP nonces, System (Auto) theme & print stylesheet.",
			"AppShell, SkipLink, Ctrl+K कमांड पैलेट, UserMenu, NotificationCenter, डेंसिटी मोड, फ़ोकस ट्रैप, CSP नॉन्स और प्रिंट स्टाइलशीट।",
			"AppShell, SkipLink, Ctrl+K कमांड पॅलेट, UserMenu, NotificationCenter, डेंसिटी मोड, फोकस ट्रॅप, CSP नॉन्स आणि प्रिंट स्टाइलशीट."),
		layout.BentoGrid(3, []layout.BentoItem{
			{
				Span:  2,
				Title: t3(ctx, "Live Controls — Density, Notifications & User Menu", "लाइव कंट्रोल — डेंसिटी, सूचनाएँ व यूज़र मेनू", "लाइव्ह कंट्रोल्स — डेंसिटी, सूचना व युझर मेनू"),
				Meta:  "v2.3.0",
				Content: layout.VStack(layout.StackProps{Gap: "0.95rem"},
					layout.HStack(layout.StackProps{Wrap: true, Gap: "0.85rem", Align: "center"},
						composite.DensitySwitcher(),
						buttons.Outline(t3(ctx, "Command Palette", "कमांड पैलेट", "कमांड पॅलेट"), buttons.WithIcon(icons.SearchIcon), func(p *buttons.Props) {
							p.Attrs = core.Attrs{"data-ui-modal-open": "demo-cmd"}
						}),
					),
					layout.HStack(layout.StackProps{Wrap: true, Gap: "1rem", Align: "center"},
						composite.NotificationCenter(composite.NotificationCenterProps{
							ID:    "demo-notif",
							Align: "left",
							Items: []composite.NotificationItem{
								{Title: t3(ctx, "GST Invoice #1048 paid", "GST चालान #1048 भुगतान", "GST पावती #1048 भरणा"), Message: i18n.FormatINR(84500, ctx.DevanagariDigits), Time: "2m ago", Tone: core.ToneSuccess, Icon: icons.ReceiptRupee, Unread: true},
								{Title: t3(ctx, "AI Audit completed", "AI ऑडिट पूर्ण", "AI ऑडिट पूर्ण"), Message: t3(ctx, "0 FAIL · 0 REFLEX · 58 themes verified", "0 त्रुटियाँ · 58 थीम सत्यापित", "0 त्रुटी · 58 थीम सत्यापित"), Time: "18m ago", Tone: core.ToneInfo, Icon: icons.ShieldKey, Unread: true},
								{Title: t3(ctx, "New release ready", "नया रिलीज़ तैयार", "नवीन आवृत्ती तयार"), Message: "v2.3.0 · 383 SVG icons", Time: "1h ago", Tone: core.TonePrimary, Icon: icons.SparklesWand, Unread: false},
							},
						}),
						composite.UserMenu(composite.UserMenuProps{
							ID:     "demo-user-menu",
							Name:   t3(ctx, "Priya Joshi", "प्रिया जोशी", "प्रिया जोशी"),
							Role:   "priya@gouilib.dev",
							Status: "online",
							Align:  "left",
							Items: []composite.UserMenuItem{
								{Label: ctx.T("nav.profile", "Profile"), Href: "#enterprise", Icon: icons.User},
								{Label: ctx.T("nav.settings", "Settings"), Href: "#forms", Icon: icons.Settings},
								{Divider: true},
								{Label: ctx.T("nav.logout", "Sign Out"), Icon: icons.LogOut, Danger: true},
							},
						}),
						typography.Caption(t3(ctx, "Try Tab from the top for SkipLink, or press Ctrl+K anywhere.", "SkipLink के लिए ऊपर से Tab दबाएं, या कहीं भी Ctrl+K दबाएं।", "SkipLink साठी वरून Tab दाबा, किंवा कुठेही Ctrl+K दाबा.")),
					),
				),
			},
			{
				Span:  1,
				Title: t3(ctx, "WCAG 2.2 AA & Security", "WCAG 2.2 AA और सुरक्षा", "WCAG 2.2 AA आणि सुरक्षा"),
				Meta:  "Built-in",
				Content: layout.FeatureLedger([]layout.LedgerRow{
					{Index: "01", Title: "SkipLink + Main landmark", Meta: "Tab"},
					{Index: "02", Title: "Modal focus trap & restore", Meta: "ARIA"},
					{Index: "03", Title: "Roving arrow-key nav", Meta: "a11y"},
					{Index: "04", Title: "SR live announcer", Meta: "polite"},
					{Index: "05", Title: "Forced-colors & @media print", Meta: "CSS"},
					{Index: "06", Title: "CSP Nonce + theme-color", Meta: "web"},
					{Index: "07", Title: "System (Auto) theme mode", Meta: "OS"},
				}),
			},
		}),
	)

	cmdPalette := overlays.CommandPalette(overlays.CommandPaletteProps{
		ID:    "demo-cmd",
		Title: t3(ctx, "Command Palette", "कमांड पैलेट", "कमांड पॅलेट"),
		Groups: []overlays.CommandGroup{
			{
				Heading: t3(ctx, "Jump to section", "अनुभाग पर जाएं", "विभागावर जा"),
				Items: []overlays.CommandItem{
					{Label: t3(ctx, "Material Themes (58)", "मटीरियल थीम (58)", "मटेरियल थीम (58)"), Description: t3(ctx, "Browse swatches & genre filters", "स्वॉच और श्रेणी देखें", "स्वॉच आणि प्रकार पहा"), Icon: icons.Palette, Href: "#themes", Shortcut: []string{"G", "T"}},
					{Label: t3(ctx, "Vector Icons (383)", "वेक्टर आइकन (383)", "वेक्टर आयकॉन (383)"), Description: t3(ctx, "Search 15 icon categories", "15 आइकन श्रेणियाँ खोजें", "15 आयकॉन प्रकार शोधा"), Icon: icons.Sparkles, Href: "#icons", Shortcut: []string{"G", "I"}},
					{Label: t3(ctx, "Enterprise & A11y (v2.3)", "एंटरप्राइज़ व सुलभता (v2.3)", "एंटरप्राइझ व सुलभता (v2.3)"), Description: t3(ctx, "Density, notifications & user menu", "डेंसिटी, सूचनाएँ व यूज़र मेनू", "डेंसिटी, सूचना व युझर मेनू"), Icon: icons.ShieldKey, Href: "#enterprise"},
					{Label: t3(ctx, "Forms & Controls", "फ़ॉर्म और कंट्रोल", "फॉर्म आणि घटक"), Icon: icons.Sliders, Href: "#forms"},
				},
			},
			{
				Heading: t3(ctx, "Quick actions", "त्वरित क्रियाएँ", "झटपट कृती"),
				Items: []overlays.CommandItem{
					{Label: t3(ctx, "Switch theme: System (Auto)", "थीम: सिस्टम (ऑटो)", "थीम: सिस्टम (ऑटो)"), Icon: icons.SunMoon, SetTheme: "auto", Keywords: "auto system dark light"},
					{Label: t3(ctx, "Switch theme: Dracula", "थीम: Dracula", "थीम: Dracula"), Icon: icons.Moon, SetTheme: "dracula", Keywords: "dark purple"},
					{Label: t3(ctx, "Switch theme: Studio", "थीम: Studio", "थीम: Studio"), Icon: icons.Sun, SetTheme: "studio", Keywords: "light minimal dot"},
					{Label: t3(ctx, "Open Settings Drawer", "सेटिंग्स ड्रॉअर खोलें", "सेटिंग्ज ड्रॉअर उघडा"), Icon: icons.Settings, OpenModal: "demo-drawer", Shortcut: []string{"S"}},
					{Label: t3(ctx, "Show Success Toast", "सफल टोस्ट दिखाएं", "यशस्वी टोस्ट दाखवा"), Icon: icons.CheckCircle, Toast: ctx.T("status.success", "Success"), ToastTone: core.ToneSuccess},
				},
			},
		},
	})

	// Section 2e: Pure-SVG Charts, Smart DataGrid & Power Forms (v2.4.0)
	chartsSec := layout.Section("charts",
		t3(ctx, "Pure-SVG Charts & Visualizations (v2.4)", "प्योर-SVG चार्ट और विज़ुअलाइज़ेशन (v2.4)", "शुद्ध SVG चार्ट आणि व्हिज्युअलायझेशन (v2.4)"),
		t3(ctx, "Zero JavaScript chart libraries — responsive viewBox, semantic theme tokens, accessible titles & Devanagari numerals.",
			"बिना किसी बाहरी JS चार्ट लाइब्रेरी के थीम-आधारित SVG चार्ट और देवनागरी अंक।",
			"कोणत्याही बाह्य JS चार्ट लायब्ररीशिवाय थीमनुसार बदलणारे SVG चार्ट व देवनागरी अंक."),
		layout.Grid(2, "1rem",
			layout.Card(layout.CardProps{Title: t3(ctx, "Monthly Revenue (BarChart)", "मासिक राजस्व (बार चार्ट)", "मासिक महसूल (बार चार्ट)")},
				charts.BarChart(charts.BarChartProps{
					Title:      "Monthly Revenue",
					ShowValues: true,
					Unit:       "k",
					Data: []charts.BarDatum{
						{Label: "Jul", Value: 42, Tone: core.TonePrimary},
						{Label: "Aug", Value: 58, Tone: core.TonePrimary},
						{Label: "Sep", Value: 51, Tone: core.ToneInfo},
						{Label: "Oct", Value: 74, Tone: core.ToneAccent},
						{Label: "Nov", Value: 69, Tone: core.TonePrimary},
						{Label: "Dec", Value: 92, Tone: core.ToneSuccess},
					},
				}),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Growth Trend (Area LineChart)", "विकास प्रवृत्ति (एरिया चार्ट)", "वाढ प्रवृत्ती (एरिया चार्ट)")},
				charts.LineChart(charts.LineChartProps{
					Title:      "Users vs Active Orders",
					Labels:     []string{"Jul", "Aug", "Sep", "Oct", "Nov", "Dec"},
					Area:       true,
					ShowDots:   true,
					ShowLegend: true,
					Series: []charts.Series{
						{Name: t3(ctx, "Active Users", "सक्रिय यूज़र", "सक्रिय वापरकर्ते"), Values: []float64{120, 185, 210, 290, 340, 420}, Tone: core.TonePrimary},
						{Name: t3(ctx, "Orders", "ऑर्डर", "ऑर्डर"), Values: []float64{60, 95, 110, 165, 198, 255}, Tone: core.ToneSuccess},
					},
				}),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Channel Mix (DonutChart) & SLA Gauge", "चैनल वितरण (डोनट) व SLA गेज", "चॅनेल वितरण (डोनट) व SLA गेज")},
				layout.HStack(layout.StackProps{Wrap: true, Gap: "1.25rem", Align: "center", Justify: "around"},
					charts.DonutChart(charts.DonutChartProps{
						Title:       "Sales by Channel",
						CenterValue: "100%",
						CenterLabel: t3(ctx, "Split", "विभाजन", "विभागणी"),
						ShowLegend:  true,
						Size:        152,
						Slices: []charts.Slice{
							{Label: "UPI / QR", Value: 48, Tone: core.TonePrimary},
							{Label: "Cards", Value: 27, Tone: core.ToneAccent},
							{Label: "NetBank", Value: 15, Tone: core.ToneInfo},
							{Label: "Cash", Value: 10, Tone: core.ToneWarning},
						},
					}),
					charts.RadialGauge(t3(ctx, "SLA Uptime", "SLA अपटाइम", "SLA अपटाइम"), 94, core.ToneSuccess, 108),
				),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Activity Heatmap & Storage MeterBar", "गतिविधि हीटमैप व स्टोरेज मीटर", "उपक्रम हीटमॅप व स्टोरेज मीटर")},
				layout.VStack(layout.StackProps{Gap: "1rem"},
					charts.Heatmap("Contributions", []int{0, 1, 2, 3, 4, 2, 1, 0, 3, 4, 4, 2, 1, 0, 1, 2, 4, 3, 2, 1, 3, 4, 2, 0, 1, 3, 4, 3, 2, 1, 2, 4, 3, 2, 1, 0, 2, 3, 4, 4, 3, 2}, 14, core.ToneSuccess),
					charts.MeterBar(t3(ctx, "Workspace Quota", "वर्कस्पेस कोटा", "वर्कस्पेस कोटा"), []charts.MeterSegment{
						{Label: "Docs", Value: 38, Tone: core.TonePrimary},
						{Label: "Media", Value: 24, Tone: core.ToneAccent},
						{Label: "Backups", Value: 16, Tone: core.ToneWarning},
					}, 100),
				),
			),
		),
	)

	datagridSec := layout.Section("datagrid",
		t3(ctx, "Smart Enterprise DataGrid (v2.4)", "स्मार्ट एंटरप्राइज़ DataGrid (v2.4)", "स्मार्ट एंटरप्राइझ DataGrid (v2.4)"),
		t3(ctx, "Instant search, sortable columns (aria-sort), status filter pills, bulk row selection, one-click CSV export & mobile card stacking.",
			"तुरंत खोज, सॉर्टेबल कॉलम, स्टेटस फ़िल्टर, बल्क चयन, एक-क्लिक CSV निर्यात और मोबाइल कार्ड व्यू।",
			"तात्काळ शोध, सॉर्ट होणारे कॉलम, स्टेटस फिल्टर, बल्क निवड, एक-क्लिक CSV निर्यात आणि मोबाइल कार्ड व्ह्यू."),
		layout.Card(layout.CardProps{},
			data.DataGrid(data.DataGridProps{
				ID:            "demo-dg",
				Title:         t3(ctx, "Customer Invoices", "ग्राहक चालान", "ग्राहक पावत्या"),
				Searchable:    true,
				Selectable:    true,
				ExportCSV:     true,
				CSVFilename:   "gouilib-invoices.csv",
				Striped:       true,
				StickyHeader:  true,
				StackOnMobile: true,
				StatusFilters: []string{"Paid", "Review", "Active"},
				Columns: []data.GridColumn{
					{Key: "id", Header: t3(ctx, "Invoice", "क्र.", "क्र."), Sortable: true},
					{Key: "client", Header: t3(ctx, "Client", "ग्राहक", "ग्राहक"), Sortable: true},
					{Key: "amount", Header: t3(ctx, "Amount", "राशि", "रक्कम"), Align: "right", Sortable: true, Numeric: true},
					{Key: "status", Header: t3(ctx, "Status", "स्थिति", "स्थिती"), Sortable: true},
				},
				Rows: []data.GridRow{
					{ID: "inv-1", Status: "Paid", PlainCells: []string{"INV-1041", "Pune FinTech", "84500", "Paid"}, Cells: []core.Node{core.Text("INV-1041"), core.Text("Pune FinTech"), core.Text(i18n.FormatINR(84500, ctx.DevanagariDigits)), typography.DotBadge("Paid", core.ToneSuccess)}},
					{ID: "inv-2", Status: "Review", PlainCells: []string{"INV-1042", "Mumbai Logistics", "142000", "Review"}, Cells: []core.Node{core.Text("INV-1042"), core.Text("Mumbai Logistics"), core.Text(i18n.FormatINR(142000, ctx.DevanagariDigits)), typography.DotBadge("Review", core.ToneWarning)}},
					{ID: "inv-3", Status: "Active", PlainCells: []string{"INV-1043", "Nagpur ERP Labs", "315000", "Active"}, Cells: []core.Node{core.Text("INV-1043"), core.Text("Nagpur ERP Labs"), core.Text(i18n.FormatINR(315000, ctx.DevanagariDigits)), typography.DotBadge("Active", core.ToneInfo)}},
					{ID: "inv-4", Status: "Paid", PlainCells: []string{"INV-1044", "Nashik AgriTech", "58900", "Paid"}, Cells: []core.Node{core.Text("INV-1044"), core.Text("Nashik AgriTech"), core.Text(i18n.FormatINR(58900, ctx.DevanagariDigits)), typography.DotBadge("Paid", core.ToneSuccess)}},
				},
			}),
		),
	)

	powerFormsSec := layout.Section("power-forms",
		t3(ctx, "Power Forms & Guided Wizard (v2.4)", "पावर फ़ॉर्म और गाइडेड विज़ार्ड (v2.4)", "पॉवर फॉर्म आणि मार्गदर्शित विझार्ड (v2.4)"),
		t3(ctx, "Combobox multi-select, TagInput chips, DateRangePicker presets, PasswordStrengthMeter, DualRangeSlider, SignaturePad & FormWizard.",
			"कॉम्बोबॉक्स मल्टी-सिलेक्ट, टैग चिप्स, डेट रेंज प्रीसेट, पासवर्ड स्ट्रेंथ, डुअल स्लाइडर, हस्ताक्षर पैड और विज़ार्ड।",
			"कॉम्बोबॉक्स मल्टी-सिलेक्ट, टॅग चिप्स, तारीख रेंज प्रीसेट, पासवर्ड मजबुती, डुअल स्लायडर, स्वाक्षरी पॅड आणि विझार्ड."),
		layout.Grid(2, "1rem",
			layout.Card(layout.CardProps{Title: t3(ctx, "Combobox, Tags, Date Range & Dual Slider", "कॉम्बोबॉक्स, टैग, तारीख व स्लाइडर", "कॉम्बोबॉक्स, टॅग, तारीख व स्लायडर")},
				layout.VStack(layout.StackProps{Gap: "0.95rem"},
					forms.FormField(forms.FieldProps{ID: "demo-cb", Label: t3(ctx, "Cities (Multi-Select Combobox)", "शहर (मल्टी-सिलेक्ट कॉम्बोबॉक्स)", "शहरे (मल्टी-सिलेक्ट कॉम्बोबॉक्स)")},
						forms.Combobox(forms.ComboboxProps{
							ID:    "demo-cb",
							Name:  "cities",
							Multi: true,
							Options: []forms.ComboboxOption{
								{Value: "pune", Label: "Pune", Selected: true},
								{Value: "mumbai", Label: "Mumbai"},
								{Value: "nagpur", Label: "Nagpur"},
								{Value: "nashik", Label: "Nashik"},
								{Value: "delhi", Label: "New Delhi"},
							},
						}),
					),
					forms.FormField(forms.FieldProps{ID: "demo-tags", Label: t3(ctx, "Skills (Press Enter to add)", "कौशल (Enter दबाकर जोड़ें)", "कौशल्ये (Enter दाबून जोडा)")},
						forms.TagInput("demo-tags", "skills", "", []string{"Go", "SVG", "A11y"}),
					),
					forms.FormField(forms.FieldProps{ID: "demo-dr", Label: t3(ctx, "Date Range Presets", "तिथि सीमा प्रीसेट", "तारीख श्रेणी प्रीसेट")},
						forms.DateRangePicker("demo-dr", "from", "to", "2026-12-01", "2026-12-28"),
					),
					forms.DualRangeSlider("demo-budget", "min_b", "max_b", 10, 500, 80, 320, t3(ctx, "Budget Range (₹k)", "बजट सीमा (₹k)", "अंदाजपत्रक श्रेणी (₹k)")),
				),
			),
			layout.Card(layout.CardProps{Title: t3(ctx, "Password Strength, Signature & Wizard", "पासवर्ड स्ट्रेंथ, हस्ताक्षर व विज़ार्ड", "पासवर्ड मजबुती, स्वाक्षरी व विझार्ड")},
				layout.VStack(layout.StackProps{Gap: "1rem"},
					forms.FormField(forms.FieldProps{ID: "pw-meter", Label: t3(ctx, "New Password", "नया पासवर्ड", "नवीन पासवर्ड")},
						forms.PasswordStrengthMeter(forms.InputProps{ID: "pw-meter", Placeholder: t3(ctx, "Try Abcd@1234!", "Abcd@1234! आज़माएं", "Abcd@1234! वापरून पहा")}),
					),
					forms.FormField(forms.FieldProps{ID: "sig-demo", Label: t3(ctx, "KYC Signature Pad", "KYC हस्ताक्षर पैड", "KYC स्वाक्षरी पॅड")},
						forms.SignaturePad("sig-demo", "signature", 360, 110),
					),
					forms.FormWizard("demo-wiz", []forms.WizardStep{
						{Title: t3(ctx, "Details", "विवरण", "तपशील"), Content: typography.Muted(t3(ctx, "Step 1: Enter customer info and GSTIN.", "चरण 1: ग्राहक विवरण और GSTIN दर्ज करें।", "टप्पा 1: ग्राहक माहिती व GSTIN नोंदवा."))},
						{Title: t3(ctx, "Verify", "सत्यापन", "पडताळणी"), Content: typography.Muted(t3(ctx, "Step 2: Confirm OTP or signature.", "चरण 2: OTP या हस्ताक्षर सत्यापित करें।", "टप्पा 2: OTP किंवा स्वाक्षरी तपासा."))},
						{Title: t3(ctx, "Finish", "पूर्ण", "पूर्ण"), Content: typography.Muted(t3(ctx, "Step 3: Review and submit your form.", "चरण 3: समीक्षा करें और सबमिट करें।", "टप्पा 3: तपासणी करा आणि सबमिट करा."))},
					}, ctx.T("action.submit", "Submit")),
				),
			),
		),
	)

	// Section 2f: v3.0.0 Platform — Partial Swap, GST Invoice, Chat, Kanban & Guided Tour
	v3Sec := layout.Section("v3-platform",
		t3(ctx, "v3.0 Platform — GST Invoice, Chat, Kanban & Partial Swap", "v3.0 प्लेटफ़ॉर्म — GST चालान, चैट, कानबान व पार्शियल स्वैप", "v3.0 प्लॅटफॉर्म — GST पावती, चॅट, कानबान व पार्शियल स्वॅप"),
		t3(ctx, "Zero-dependency HTMX-style partial swaps, SSE streams, Indian GST invoice, WhatsApp-style chat, Kanban board, countdown timers, RTL logical CSS & theme exporters.",
			"जीरो-डिपेंडेंसी पार्शियल स्वैप, SSE स्ट्रीम, भारतीय GST चालान, चैट बबल, कानबान बोर्ड, काउंटडाउन व थीम एक्सपोर्टर।",
			"झिरो-डिपेंडन्सी पार्शियल स्वॅप, SSE स्ट्रीम, भारतीय GST पावती, चॅट बबल, कानबान बोर्ड, काउंटडाउन व थीम एक्सपोर्टर."),
		layout.VStack(layout.StackProps{Gap: "1.1rem"},
			layout.HStack(layout.StackProps{Wrap: true, Gap: "0.75rem", Align: "center"},
				buttons.Outline(t3(ctx, "Live Partial Swap", "लाइव पार्शियल स्वैप", "लाइव्ह पार्शियल स्वॅप"), buttons.WithIcon(icons.Refresh), func(p *buttons.Props) {
					p.Attrs = core.Attrs{"data-ui-swap": "/partial/ping", "data-ui-target": "#swap-slot"}
				}),
				core.H("span", core.Attrs{"id": "swap-slot"}, typography.DotBadge(t3(ctx, "Ready to swap", "स्वैप के लिए तैयार", "स्वॅपसाठी सज्ज"), core.ToneInfo)),
				composite.CountdownTimer("demo-timer", 185, t3(ctx, "SLA", "SLA", "SLA")),
				composite.RelativeTime(time.Now().Add(-7*time.Minute)),
				buttons.Ghost(t3(ctx, "Start Guided Tour", "गाइडेड टूर शुरू करें", "मार्गदर्शित टूर सुरू करा"), buttons.WithIcon(icons.Compass), func(p *buttons.Props) {
					p.Attrs = core.Attrs{"data-ui-tour-open": "demo-tour"}
				}),
			),
			layout.Grid(2, "1rem",
				composite.InvoiceCard(composite.InvoiceProps{
					Number:      "INV-2026-1048",
					Date:        "28 Dec 2026",
					SellerName:  "GoUILib Systems Pvt. Ltd.",
					SellerGSTIN: "27AABCG1234F1Z5",
					SellerAddr:  "Baner, Pune, Maharashtra 411045",
					BuyerName:   t3(ctx, "Sahyadri Digital Works", "सह्याद्री डिजिटल वर्क्स", "सह्याद्री डिजिटल वर्क्स"),
					BuyerGSTIN:  "27AADCS5678G1Z9",
					GSTRate:     18,
					UPIID:       "gouilib@upi",
					Items: []composite.InvoiceItem{
						{Description: t3(ctx, "UI Platform License", "UI प्लेटफ़ॉर्म लाइसेंस", "UI प्लॅटफॉर्म परवाना"), HSN: "998314", Qty: 1, Rate: 45000},
						{Description: t3(ctx, "Marathi i18n Support", "मराठी i18n समर्थन", "मराठी i18n समर्थन"), HSN: "998313", Qty: 2, Rate: 12000},
					},
				}),
				composite.ChatThread(composite.ChatThreadProps{
					Title:    t3(ctx, "Support Channel", "सहायता चैनल", "मदत चॅनेल"),
					Subtitle: t3(ctx, "Online • Zero-JS bubbles", "ऑनलाइन • चैट बबल", "ऑनलाइन • चॅट बबल"),
					Typing:   true,
					Messages: []composite.ChatMessage{
						{Sender: "Priya", Text: t3(ctx, "Namaskar! GST invoice #1048 is ready for review.", "नमस्कार! GST चालान #1048 समीक्षा के लिए तैयार है।", "नमस्कार! GST पावती #1048 तपासणीसाठी तयार आहे."), Time: "10:14 AM"},
						{Text: t3(ctx, "Looks crisp on both mobile and print!", "मोबाइल और प्रिंट दोनों पर स्पष्ट दिख रहा है!", "मोबाइल आणि प्रिंट दोन्हीवर छान दिसतेय!"), Time: "10:15 AM", Outgoing: true, Delivered: true, Read: true},
						{Sender: "Priya", Text: t3(ctx, "All 58 themes & 383 icons synced automatically.", "सभी 58 थीम और 383 आइकन स्वचालित सिंक हो गए।", "सर्व 58 थीम आणि 383 आयकॉन आपोआप जुळले."), Time: "10:16 AM"},
					},
				}),
			),
			composite.KanbanBoard("demo-kanban", []composite.KanbanColumn{
				{
					Title: t3(ctx, "Backlog", "बैकलाग", "बाकी कामे"),
					Cards: []composite.KanbanCard{
						{Title: t3(ctx, "Gujarati & Bengali packs", "गुजराती व बंगाली पैक", "गुजराती व बंगाली पॅक"), Tag: "i18n", TagTone: core.ToneInfo, Assignee: "Amit", Meta: "gu/bn"},
					},
				},
				{
					Title: t3(ctx, "In Progress", "प्रगति पर", "सुरू आहे"),
					Cards: []composite.KanbanCard{
						{Title: t3(ctx, "RTL logical CSS polish", "RTL लॉजिकल CSS", "RTL लॉजिकल CSS"), Tag: "a11y", TagTone: core.ToneWarning, Assignee: "Priya", Meta: "v3.0"},
						{Title: t3(ctx, "Theme Tailwind v4 export", "Tailwind v4 एक्सपोर्ट", "Tailwind v4 एक्सपोर्ट"), Tag: "theme", TagTone: core.ToneAccent, Assignee: "Rohan", Meta: "CSS"},
					},
				},
				{
					Title: t3(ctx, "Shipped", "पूर्ण", "पूर्ण झाले"),
					Cards: []composite.KanbanCard{
						{Title: t3(ctx, "Pure-SVG Charts & DataGrid", "SVG चार्ट व DataGrid", "SVG चार्ट व DataGrid"), Tag: "v2.4", TagTone: core.ToneSuccess, Assignee: "Team", Meta: "100%"},
					},
				},
			}),
		),
	)

	tour := composite.SpotlightTour("demo-tour", []composite.TourStep{
		{TargetSelector: "#themes", Title: t3(ctx, "58 Material Themes", "58 मटीरियल थीम", "58 मटेरियल थीम"), Body: t3(ctx, "Switch paper, ink, typography & texture live.", "तुरंत थीम और सतह बदलें।", "थीम आणि रंग त्वरित बदला.")},
		{TargetSelector: "#charts", Title: t3(ctx, "Pure-SVG Charts", "प्योर-SVG चार्ट", "शुद्ध SVG चार्ट"), Body: t3(ctx, "Zero external JS libraries, 100% theme-aware.", "शून्य बाहरी JS लाइब्रेरी।", "कोणत्याही बाह्य JS लायब्ररीशिवाय.")},
		{TargetSelector: "#v3-platform", Title: t3(ctx, "v3.0 Platform Ready", "v3.0 प्लेटफ़ॉर्म तैयार", "v3.0 प्लॅटफॉर्म सज्ज"), Body: t3(ctx, "GST Invoice, Chat, Kanban, SSE & Partial Swaps.", "GST चालान, चैट, कानबान और SSE।", "GST पावती, चॅट, कानबान आणि SSE.")},
	})

	return core.Fragment(
		navigation.SkipLink("main-content"),
		navigation.Navbar(brand, navLinks, navActions),
		core.H("main", core.Attrs{"id": "main-content", "tabindex": "-1"},
			layout.Container("xl", hero, themesSec, kpiSec, editorialSec, enterpriseSec, chartsSec, datagridSec, powerFormsSec, v3Sec, uxSec, buttonsSec, formsSec, navFeedbackSec, dataSec, iconSec, footer),
		),
		bottomNav,
		tour,
		cmdPalette,
		modal,
		drawer,
		overlays.ToastContainer(),
	)
}
