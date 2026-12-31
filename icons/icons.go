package icons

import (
	"fmt"
	"html"
	"sort"
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
)

// Name is a type-safe identifier for a registered vector icon.
type Name string

// Category groups icons logically for pickers and documentation.
type Category string

const (
	CatNavigation    Category = "Navigation"
	CatActions       Category = "Actions"
	CatStatus        Category = "Status"
	CatFiles         Category = "Files"
	CatCommunication Category = "Communication"
	CatControls      Category = "Controls"
	CatMedia         Category = "Media"
	CatEditor        Category = "Editor"
	CatFinance       Category = "Finance"
	CatSocial        Category = "Social & Brands"
	CatEveryday      Category = "Everyday Life"
	CatBusiness      Category = "Business & India"
	CatTechAI        Category = "AI, Cloud & Dev"
	CatAccessibility Category = "Accessibility"
	CatMisc          Category = "System & Misc"
)

// Meta stores metadata and trusted 24x24 SVG inner markup for an icon.
type Meta struct {
	Name     Name
	Category Category
	Tags     string
	Body     string // inner SVG shapes (path, circle, line, rect, polyline, polygon)
	Filled   bool   // if true, defaults to fill="currentColor" stroke="none"
}

// Options configures rendered SVG output.
type Options struct {
	Size        core.Size
	PixelSize   int    // overrides Size when > 0
	StrokeWidth string // defaults to "1.75"
	Class       string
	Label       string // when non-empty, sets role="img" and aria-label
	Title       string
	Spin        bool
	Pulse       bool
}

var (
	registry = make(map[Name]Meta, 220)
	order    []Name
)

func init() {
	registerCatalogA()
	registerCatalogB()
	registerCatalogC()
	registerCatalogD()
	registerCatalogAccounting()
	registerCatalogMessaging()
}

// Register adds or replaces an icon definition in the global registry.
// Custom app icons can be registered safely at startup.
func Register(m Meta) {
	if m.Name == "" || m.Body == "" {
		return
	}
	if _, exists := registry[m.Name]; !exists {
		order = append(order, m.Name)
	}
	if m.Category == "" {
		m.Category = CatMisc
	}
	registry[m.Name] = m
}

// Get retrieves icon metadata by name.
func Get(name Name) (Meta, bool) {
	m, ok := registry[name]
	return m, ok
}

// Exists reports whether name is registered.
func Exists(name Name) bool {
	_, ok := registry[name]
	return ok
}

// Count returns the total number of registered icons.
func Count() int {
	return len(registry)
}

// List returns all registered icons in order.
func List() []Meta {
	out := make([]Meta, 0, len(order))
	for _, name := range order {
		out = append(out, registry[name])
	}
	return out
}

// ByCategory returns icons matching category.
func ByCategory(cat Category) []Meta {
	var out []Meta
	for _, name := range order {
		m := registry[name]
		if m.Category == cat {
			out = append(out, m)
		}
	}
	return out
}

// Categories returns distinct categories in display order.
func Categories() []Category {
	return []Category{
		CatSocial, CatEveryday, CatBusiness, CatTechAI, CatAccessibility,
		CatNavigation, CatActions, CatStatus, CatFiles, CatCommunication,
		CatControls, CatMedia, CatEditor, CatFinance, CatMisc,
	}
}

// Search matches query against icon name, category, and tags (case-insensitive).
func Search(query string) []Meta {
	q := strings.ToLower(strings.TrimSpace(query))
	if q == "" {
		return List()
	}
	var out []Meta
	for _, name := range order {
		m := registry[name]
		if strings.Contains(string(m.Name), q) ||
			strings.Contains(strings.ToLower(string(m.Category)), q) ||
			strings.Contains(strings.ToLower(m.Tags), q) {
			out = append(out, m)
		}
	}
	return out
}

// SortedNames returns all icon names sorted alphabetically.
func SortedNames() []Name {
	out := make([]Name, len(order))
	copy(out, order)
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out
}

// SizeToPixels converts core.Size into pixel dimensions for icons.
func SizeToPixels(sz core.Size) int {
	switch sz {
	case core.SizeXS:
		return 14
	case core.SizeSM:
		return 16
	case core.SizeMD, "":
		return 20
	case core.SizeLG:
		return 24
	case core.SizeXL:
		return 32
	case core.Size2XL:
		return 48
	default:
		return 20
	}
}

// SVG renders an icon as an inline scalable SVG string.
func SVG(name Name, opts ...Options) string {
	meta, ok := registry[name]
	if !ok {
		return ""
	}
	var o Options
	if len(opts) > 0 {
		o = opts[0]
	}
	px := o.PixelSize
	if px <= 0 {
		px = SizeToPixels(o.Size)
	}
	sw := o.StrokeWidth
	if sw == "" {
		sw = "1.75"
	}
	cls := core.Classes("ui-icon", o.Class)
	if o.Spin {
		cls = core.Classes(cls, "ui-icon-spin")
	}
	if o.Pulse {
		cls = core.Classes(cls, "ui-icon-pulse")
	}
	var b strings.Builder
	b.Grow(len(meta.Body) + 180)
	fmt.Fprintf(&b, `<svg xmlns="http://www.w3.org/2000/svg" width="%d" height="%d" viewBox="0 0 24 24" class="%s"`,
		px, px, html.EscapeString(cls))
	if meta.Filled {
		b.WriteString(` fill="currentColor" stroke="none"`)
	} else {
		fmt.Fprintf(&b, ` fill="none" stroke="currentColor" stroke-width="%s" stroke-linecap="round" stroke-linejoin="round"`,
			html.EscapeString(sw))
	}
	if o.Label != "" {
		fmt.Fprintf(&b, ` role="img" aria-label="%s"`, html.EscapeString(o.Label))
	} else {
		b.WriteString(` aria-hidden="true"`)
	}
	b.WriteByte('>')
	if o.Title != "" {
		fmt.Fprintf(&b, `<title>%s</title>`, html.EscapeString(o.Title))
	}
	b.WriteString(meta.Body)
	b.WriteString(`</svg>`)
	return b.String()
}

// Render returns a core.Node wrapping the icon SVG.
func Render(name Name, opts ...Options) core.Node {
	return core.Raw(SVG(name, opts...))
}
