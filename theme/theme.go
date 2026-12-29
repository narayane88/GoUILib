package theme

import (
	"encoding/json"
	"fmt"
	"math"
	"sort"
	"strconv"
	"strings"
)

// Polarity indicates whether a theme is light or dark.
type Polarity string

const (
	PolarityLight Polarity = "light"
	PolarityDark  Polarity = "dark"
)

// SemanticColor defines surface, foreground, hover, soft background, and border tokens
// for a semantic intent (primary, secondary, success, warning, danger, info, accent).
type SemanticColor struct {
	Base   string `json:"base"`
	Hover  string `json:"hover"`
	Active string `json:"active"`
	Fg     string `json:"fg"`
	SoftBg string `json:"softBg"`
	SoftFg string `json:"softFg"`
	Border string `json:"border"`
}

// ColorTokens captures the full semantic color palette for a theme.
type ColorTokens struct {
	BgCanvas   string `json:"bgCanvas"`
	BgSurface  string `json:"bgSurface"`
	BgElevated string `json:"bgElevated"`
	BgSubtle   string `json:"bgSubtle"`
	BgMuted    string `json:"bgMuted"`
	BgOverlay  string `json:"bgOverlay"`
	BgInverse  string `json:"bgInverse"`

	FgPrimary   string `json:"fgPrimary"`
	FgSecondary string `json:"fgSecondary"`
	FgMuted     string `json:"fgMuted"`
	FgInverse   string `json:"fgInverse"`
	FgDisabled  string `json:"fgDisabled"`

	BorderSubtle  string `json:"borderSubtle"`
	BorderDefault string `json:"borderDefault"`
	BorderStrong  string `json:"borderStrong"`
	FocusRing     string `json:"focusRing"`

	Primary   SemanticColor `json:"primary"`
	Secondary SemanticColor `json:"secondary"`
	Accent    SemanticColor `json:"accent"`
	Success   SemanticColor `json:"success"`
	Warning   SemanticColor `json:"warning"`
	Danger    SemanticColor `json:"danger"`
	Info      SemanticColor `json:"info"`
}

// Genre classifies a theme's broad typographic and material family.
type Genre string

const (
	GenreModernMinimal Genre = "modern-minimal"
	GenreEditorial     Genre = "editorial"
	GenreAtmospheric   Genre = "atmospheric"
	GenrePlayful       Genre = "playful"
	GenreClassic       Genre = "classic"
)

// Posture expresses how strongly a theme commits its accent color.
type Posture string

const (
	PostureRestrained  Posture = "restrained"
	PostureCommitted   Posture = "committed"
	PostureFullPalette Posture = "full-palette"
	PostureDrenched    Posture = "drenched"
)

// SurfacePattern selects subtle CSS material texture emitted for a theme.
type SurfacePattern string

const (
	SurfaceNone   SurfacePattern = "none"
	SurfaceDots   SurfacePattern = "dots"
	SurfaceGrid   SurfacePattern = "grid"
	SurfaceGlass  SurfacePattern = "glass"
	SurfaceKeycap SurfacePattern = "keycap"
)

// TypographyTokens defines font families and line-height defaults tuned for Latin + Devanagari.
type TypographyTokens struct {
	FontSans        string `json:"fontSans"`
	FontDisplay     string `json:"fontDisplay,omitempty"`
	FontMono        string `json:"fontMono"`
	LineHeightBase  string `json:"lineHeightBase"`
	LineHeightHead  string `json:"lineHeightHead"`
	TrackingDisplay string `json:"trackingDisplay,omitempty"`
	DisplayWeight   string `json:"displayWeight,omitempty"`
}

// RadiusTokens controls corner rounding across components.
type RadiusTokens struct {
	SM   string `json:"sm"`
	MD   string `json:"md"`
	LG   string `json:"lg"`
	XL   string `json:"xl"`
	Full string `json:"full"`
}

// ShadowTokens defines elevation levels.
type ShadowTokens struct {
	SM string `json:"sm"`
	MD string `json:"md"`
	LG string `json:"lg"`
	XL string `json:"xl"`
}

// Theme represents a complete selectable visual theme / material contract.
type Theme struct {
	ID          string           `json:"id"`
	Name        string           `json:"name"`
	NameKey     string           `json:"nameKey,omitempty"`
	Description string           `json:"description,omitempty"`
	Genre       Genre            `json:"genre,omitempty"`
	Posture     Posture          `json:"posture,omitempty"`
	Material    string           `json:"material,omitempty"`
	Surface     SurfacePattern   `json:"surface,omitempty"`
	Keywords    []string         `json:"keywords,omitempty"`
	Polarity    Polarity         `json:"polarity"`
	Preview     [3]string        `json:"preview"` // swatch preview colors [bg, primary, accent]
	Colors      ColorTokens      `json:"colors"`
	Typography  TypographyTokens `json:"typography"`
	Radius      RadiusTokens     `json:"radius"`
	Shadow      ShadowTokens     `json:"shadow"`
}

// DefaultTypography returns Devanagari-friendly font stacks with offline system fallbacks.
func DefaultTypography() TypographyTokens {
	return TypographyTokens{
		FontSans:        `"Noto Sans Devanagari", "Nirmala UI", "Kohinoor Devanagari", "Inter", "Segoe UI", system-ui, -apple-system, sans-serif`,
		FontDisplay:     `"Noto Sans Devanagari", "Nirmala UI", "Kohinoor Devanagari", "Inter", "Segoe UI", system-ui, -apple-system, sans-serif`,
		FontMono:        `"JetBrains Mono", "Cascadia Code", "Fira Code", ui-monospace, SFMono-Regular, Menlo, Consolas, monospace`,
		LineHeightBase:  "1.6",
		LineHeightHead:  "1.28",
		TrackingDisplay: "-0.022em",
		DisplayWeight:   "750",
	}
}

// DefaultRadii returns balanced modern corner radii.
func DefaultRadii() RadiusTokens {
	return RadiusTokens{
		SM:   "0.375rem",
		MD:   "0.5rem",
		LG:   "0.75rem",
		XL:   "1rem",
		Full: "9999px",
	}
}

// DefaultShadows returns shadows suitable for light themes.
func DefaultLightShadows() ShadowTokens {
	return ShadowTokens{
		SM: "0 1px 2px rgba(15, 23, 42, 0.06)",
		MD: "0 4px 12px rgba(15, 23, 42, 0.08), 0 1px 3px rgba(15, 23, 42, 0.05)",
		LG: "0 10px 28px rgba(15, 23, 42, 0.12), 0 2px 6px rgba(15, 23, 42, 0.06)",
		XL: "0 20px 44px rgba(15, 23, 42, 0.18), 0 4px 12px rgba(15, 23, 42, 0.08)",
	}
}

// DefaultDarkShadows returns shadows suitable for dark themes.
func DefaultDarkShadows() ShadowTokens {
	return ShadowTokens{
		SM: "0 1px 2px rgba(0, 0, 0, 0.35)",
		MD: "0 4px 14px rgba(0, 0, 0, 0.42), 0 1px 3px rgba(0, 0, 0, 0.3)",
		LG: "0 12px 30px rgba(0, 0, 0, 0.52), 0 2px 8px rgba(0, 0, 0, 0.36)",
		XL: "0 24px 48px rgba(0, 0, 0, 0.65), 0 4px 14px rgba(0, 0, 0, 0.4)",
	}
}

// Manager holds all registered themes and exposes selection and CSS generation APIs.
type Manager struct {
	themes    map[string]*Theme
	order     []string
	defaultID string
}

// NewManager creates a Manager preloaded with all 8 built-in preset themes.
func NewManager() *Manager {
	m := &Manager{
		themes:    make(map[string]*Theme, 8),
		defaultID: "light",
	}
	for _, t := range BuiltinThemes() {
		m.Register(t)
	}
	return m
}

// DefaultManager is the global preloaded theme manager.
var DefaultManager = NewManager()

// Register adds or replaces a theme in the manager.
func (m *Manager) Register(t *Theme) {
	if t == nil || t.ID == "" {
		return
	}
	if _, exists := m.themes[t.ID]; !exists {
		m.order = append(m.order, t.ID)
	}
	if t.Typography.FontSans == "" {
		t.Typography = DefaultTypography()
	}
	if t.Typography.FontDisplay == "" {
		t.Typography.FontDisplay = t.Typography.FontSans
	}
	if t.Typography.TrackingDisplay == "" {
		t.Typography.TrackingDisplay = "-0.02em"
	}
	if t.Typography.DisplayWeight == "" {
		t.Typography.DisplayWeight = "700"
	}
	if t.Genre == "" {
		t.Genre = GenreClassic
	}
	if t.Posture == "" {
		t.Posture = PostureRestrained
	}
	if t.Surface == "" {
		t.Surface = SurfaceNone
	}
	if t.Radius.MD == "" {
		t.Radius = DefaultRadii()
	}
	if t.Shadow.MD == "" {
		if t.Polarity == PolarityDark {
			t.Shadow = DefaultDarkShadows()
		} else {
			t.Shadow = DefaultLightShadows()
		}
	}
	m.themes[t.ID] = t
}

// SetDefault changes the default theme ID if registered.
func (m *Manager) SetDefault(id string) bool {
	if _, ok := m.themes[id]; !ok {
		return false
	}
	m.defaultID = id
	return true
}

// Default returns the default theme.
func (m *Manager) Default() *Theme {
	if t, ok := m.themes[m.defaultID]; ok {
		return t
	}
	if len(m.order) > 0 {
		return m.themes[m.order[0]]
	}
	return LightTheme()
}

// Get retrieves a theme by ID, returning the boolean found flag.
func (m *Manager) Get(id string) (*Theme, bool) {
	t, ok := m.themes[id]
	return t, ok
}

// Resolve retrieves a theme by ID or falls back to the manager default.
func (m *Manager) Resolve(id string) *Theme {
	if t, ok := m.themes[id]; ok {
		return t
	}
	return m.Default()
}

// List returns all registered themes in registration order.
func (m *Manager) List() []*Theme {
	out := make([]*Theme, 0, len(m.order))
	for _, id := range m.order {
		if t, ok := m.themes[id]; ok {
			out = append(out, t)
		}
	}
	return out
}

// IDs returns all registered theme IDs in registration order.
func (m *Manager) IDs() []string {
	out := make([]string, len(m.order))
	copy(out, m.order)
	return out
}

// Extend clones a registered base theme and applies a mutator function.
func (m *Manager) Extend(baseID, newID, newName string, mutate func(t *Theme)) (*Theme, error) {
	base, ok := m.Get(baseID)
	if !ok {
		return nil, fmt.Errorf("base theme %q not found", baseID)
	}
	cp := *base
	cp.ID = newID
	cp.Name = newName
	if mutate != nil {
		mutate(&cp)
	}
	m.Register(&cp)
	return &cp, nil
}

// LoadJSON parses a JSON theme definition and registers it.
func (m *Manager) LoadJSON(data []byte) (*Theme, error) {
	var t Theme
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, fmt.Errorf("parse theme json: %w", err)
	}
	if t.ID == "" {
		return nil, fmt.Errorf("theme json missing required id")
	}
	if t.Name == "" {
		t.Name = t.ID
	}
	m.Register(&t)
	return &t, nil
}

// EmitVars returns the CSS custom property declarations for a single theme.
func (t *Theme) EmitVars() string {
	var b strings.Builder
	write := func(k, v string) {
		if v == "" {
			return
		}
		b.WriteString("  --ui-")
		b.WriteString(k)
		b.WriteString(": ")
		b.WriteString(v)
		b.WriteString(";\n")
	}
	write("color-scheme", string(t.Polarity))
	write("bg-canvas", t.Colors.BgCanvas)
	write("bg-surface", t.Colors.BgSurface)
	write("bg-elevated", t.Colors.BgElevated)
	write("bg-subtle", t.Colors.BgSubtle)
	write("bg-muted", t.Colors.BgMuted)
	write("bg-overlay", t.Colors.BgOverlay)
	write("bg-inverse", t.Colors.BgInverse)

	write("fg-primary", t.Colors.FgPrimary)
	write("fg-secondary", t.Colors.FgSecondary)
	write("fg-muted", t.Colors.FgMuted)
	write("fg-inverse", t.Colors.FgInverse)
	write("fg-disabled", t.Colors.FgDisabled)

	write("border-subtle", t.Colors.BorderSubtle)
	write("border-default", t.Colors.BorderDefault)
	write("border-strong", t.Colors.BorderStrong)
	write("focus-ring", t.Colors.FocusRing)

	writeSemantic := func(name string, s SemanticColor) {
		write(name, s.Base)
		write(name+"-hover", s.Hover)
		write(name+"-active", s.Active)
		write(name+"-fg", s.Fg)
		write(name+"-soft-bg", s.SoftBg)
		write(name+"-soft-fg", s.SoftFg)
		write(name+"-border", s.Border)
	}
	writeSemantic("primary", t.Colors.Primary)
	writeSemantic("secondary", t.Colors.Secondary)
	writeSemantic("accent", t.Colors.Accent)
	writeSemantic("success", t.Colors.Success)
	writeSemantic("warning", t.Colors.Warning)
	writeSemantic("danger", t.Colors.Danger)
	writeSemantic("info", t.Colors.Info)

	write("font-sans", t.Typography.FontSans)
	write("font-display", t.Typography.FontDisplay)
	write("font-mono", t.Typography.FontMono)
	write("lh-base", t.Typography.LineHeightBase)
	write("lh-head", t.Typography.LineHeightHead)
	write("tracking-display", t.Typography.TrackingDisplay)
	write("display-weight", t.Typography.DisplayWeight)
	write("surface-pattern", string(t.Surface))
	write("genre", string(t.Genre))
	write("posture", string(t.Posture))

	write("radius-sm", t.Radius.SM)
	write("radius-md", t.Radius.MD)
	write("radius-lg", t.Radius.LG)
	write("radius-xl", t.Radius.XL)
	write("radius-full", t.Radius.Full)

	write("shadow-sm", t.Shadow.SM)
	write("shadow-md", t.Shadow.MD)
	write("shadow-lg", t.Shadow.LG)
	write("shadow-xl", t.Shadow.XL)
	b.WriteString("  color-scheme: ")
	b.WriteString(string(t.Polarity))
	b.WriteString(";\n")
	return b.String()
}

// EmitAllCSS outputs :root (default theme) plus [data-theme="<id>"] blocks for all themes.
func (m *Manager) EmitAllCSS() string {
	var b strings.Builder
	def := m.Default()
	b.WriteString(":root {\n")
	b.WriteString(def.EmitVars())
	b.WriteString("}\n\n")
	for _, t := range m.List() {
		b.WriteString(`[data-theme="`)
		b.WriteString(t.ID)
		b.WriteString("\"] {\n")
		b.WriteString(t.EmitVars())
		b.WriteString("}\n\n")
	}
	return b.String()
}

// EmitSubsetCSS outputs :root plus [data-theme="<id>"] token blocks only for the curated ids.
// Falls back to EmitAllCSS when ids is empty or none match registered themes.
func (m *Manager) EmitSubsetCSS(ids []string) string {
	if len(ids) == 0 {
		return m.EmitAllCSS()
	}
	seen := make(map[string]struct{}, len(ids))
	var chosen []*Theme
	for _, id := range ids {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, dup := seen[id]; dup {
			continue
		}
		if t, ok := m.Get(id); ok {
			seen[id] = struct{}{}
			chosen = append(chosen, t)
		}
	}
	if len(chosen) == 0 {
		return m.EmitAllCSS()
	}
	def := m.Default()
	if _, ok := seen[def.ID]; !ok {
		def = chosen[0]
	}
	var b strings.Builder
	b.WriteString(":root {\n")
	b.WriteString(def.EmitVars())
	b.WriteString("}\n\n")
	for _, t := range chosen {
		b.WriteString(`[data-theme="`)
		b.WriteString(t.ID)
		b.WriteString("\"] {\n")
		b.WriteString(t.EmitVars())
		b.WriteString("}\n\n")
	}
	return b.String()
}

// SortedIDs returns registered theme IDs sorted alphabetically.
func (m *Manager) SortedIDs() []string {
	ids := m.IDs()
	sort.Strings(ids)
	return ids
}

// ContrastRatio computes the WCAG 2.1 contrast ratio between two #RRGGBB hex colors.
// Returns 0 if either color cannot be parsed as a 6-digit hex color.
func ContrastRatio(hexA, hexB string) float64 {
	l1, ok1 := relativeLuminance(hexA)
	l2, ok2 := relativeLuminance(hexB)
	if !ok1 || !ok2 {
		return 0
	}
	if l1 < l2 {
		l1, l2 = l2, l1
	}
	return (l1 + 0.05) / (l2 + 0.05)
}

func relativeLuminance(hex string) (float64, bool) {
	s := strings.TrimPrefix(strings.TrimSpace(hex), "#")
	if len(s) != 6 {
		return 0, false
	}
	r, err1 := strconv.ParseUint(s[0:2], 16, 8)
	g, err2 := strconv.ParseUint(s[2:4], 16, 8)
	b, err3 := strconv.ParseUint(s[4:6], 16, 8)
	if err1 != nil || err2 != nil || err3 != nil {
		return 0, false
	}
	channel := func(v uint64) float64 {
		c := float64(v) / 255.0
		if c <= 0.03928 {
			return c / 12.92
		}
		return math.Pow((c+0.055)/1.055, 2.4)
	}
	return 0.2126*channel(r) + 0.7152*channel(g) + 0.0722*channel(b), true
}
