package i18n

import (
	"fmt"
	"strings"

	"github.com/narayane88/GoUILib/v4/core"
)

// Locale metadata describes a supported language.
type LocaleInfo struct {
	Code       string `json:"code"`       // BCP-47 code: "en", "hi", "mr"
	NativeName string `json:"nativeName"` // English, हिन्दी, मराठी
	Name       string `json:"name"`       // English, Hindi, Marathi
	Script     string `json:"script"`     // Latin, Devanagari
	Dir        string `json:"dir"`        // ltr
	Fallbacks  []string
}

// SupportedLocales lists all built-in GoUILib locales in display order.
var SupportedLocales = []LocaleInfo{
	{Code: "en", NativeName: "English", Name: "English", Script: "Latin", Dir: "ltr"},
	{Code: "hi", NativeName: "हिन्दी", Name: "Hindi", Script: "Devanagari", Dir: "ltr", Fallbacks: []string{"en"}},
	{Code: "mr", NativeName: "मराठी", Name: "Marathi", Script: "Devanagari", Dir: "ltr", Fallbacks: []string{"hi", "en"}},
}

// Catalog stores localized message tables for all supported languages.
type Catalog struct {
	messages map[string]map[string]string // locale -> key -> template
	locales  map[string]LocaleInfo
	order    []string
	def      string
}

// NewCatalog creates a Catalog preloaded with English, Hindi, and Marathi base UI strings.
func NewCatalog() *Catalog {
	c := &Catalog{
		messages: make(map[string]map[string]string, 4),
		locales:  make(map[string]LocaleInfo, 4),
		def:      "en",
	}
	for _, info := range SupportedLocales {
		c.RegisterLocale(info)
	}
	c.LoadMessages("en", MessagesEN)
	c.LoadMessages("hi", MessagesHI)
	c.LoadMessages("mr", MessagesMR)
	return c
}

// DefaultCatalog is the global preloaded catalog.
var DefaultCatalog = NewCatalog()

// RegisterLocale adds or updates locale metadata.
func (c *Catalog) RegisterLocale(info LocaleInfo) {
	if info.Code == "" {
		return
	}
	if _, ok := c.locales[info.Code]; !ok {
		c.order = append(c.order, info.Code)
	}
	if info.Dir == "" {
		info.Dir = "ltr"
	}
	c.locales[info.Code] = info
	if c.messages[info.Code] == nil {
		c.messages[info.Code] = make(map[string]string)
	}
}

// LoadMessages merges key->template pairs into the given locale.
func (c *Catalog) LoadMessages(locale string, msgs map[string]string) {
	if c.messages[locale] == nil {
		c.messages[locale] = make(map[string]string, len(msgs))
	}
	for k, v := range msgs {
		c.messages[locale][k] = v
	}
}

// Locales returns all registered LocaleInfo entries in registration order.
func (c *Catalog) Locales() []LocaleInfo {
	out := make([]LocaleInfo, 0, len(c.order))
	for _, code := range c.order {
		if info, ok := c.locales[code]; ok {
			out = append(out, info)
		}
	}
	return out
}

// Normalize validates and normalizes a locale code, falling back to default.
func (c *Catalog) Normalize(locale string) string {
	code := strings.ToLower(strings.TrimSpace(locale))
	if code == "" {
		return c.def
	}
	if _, ok := c.locales[code]; ok {
		return code
	}
	// Accept tags like "mr-IN", "hi-IN", "en-US".
	if idx := strings.IndexAny(code, "-_"); idx > 0 {
		base := code[:idx]
		if _, ok := c.locales[base]; ok {
			return base
		}
	}
	return c.def
}

// LocaleMeta returns LocaleInfo for code (normalized).
func (c *Catalog) LocaleMeta(code string) LocaleInfo {
	norm := c.Normalize(code)
	return c.locales[norm]
}

// T resolves key for locale using fallback chain (e.g., mr -> hi -> en).
// Optional args may be a map[string]any for {{name}} interpolation or fmt args.
func (c *Catalog) T(locale, key string, args ...any) string {
	code := c.Normalize(locale)
	tpl, ok := c.lookup(code, key)
	if !ok {
		return key
	}
	if len(args) == 0 {
		return tpl
	}
	if m, isMap := args[0].(map[string]any); isMap {
		for k, v := range m {
			tpl = strings.ReplaceAll(tpl, "{{"+k+"}}", fmt.Sprint(v))
		}
		return tpl
	}
	return fmt.Sprintf(tpl, args...)
}

// Plural selects between key+".one" and key+".other" based on count.
func (c *Catalog) Plural(locale, key string, count int, extra ...map[string]any) string {
	suffix := ".other"
	if count == 1 {
		suffix = ".one"
	}
	params := map[string]any{"count": count}
	if len(extra) > 0 {
		for k, v := range extra[0] {
			params[k] = v
		}
	}
	if v := c.T(locale, key+suffix, params); v != key+suffix {
		return v
	}
	return c.T(locale, key, params)
}

func (c *Catalog) lookup(locale, key string) (string, bool) {
	if tbl, ok := c.messages[locale]; ok {
		if v, exists := tbl[key]; exists {
			return v, true
		}
	}
	if info, ok := c.locales[locale]; ok {
		for _, fb := range info.Fallbacks {
			if tbl, ok := c.messages[fb]; ok {
				if v, exists := tbl[key]; exists {
					return v, true
				}
			}
		}
	}
	if locale != c.def {
		if tbl, ok := c.messages[c.def]; ok {
			if v, exists := tbl[key]; exists {
				return v, true
			}
		}
	}
	return "", false
}

// MessagesFor returns a copy of all resolved messages for a locale (including fallbacks).
func (c *Catalog) MessagesFor(locale string) map[string]string {
	norm := c.Normalize(locale)
	out := make(map[string]string, len(c.messages[c.def]))
	for k, v := range c.messages[c.def] {
		out[k] = v
	}
	if info, ok := c.locales[norm]; ok {
		for i := len(info.Fallbacks) - 1; i >= 0; i-- {
			fb := info.Fallbacks[i]
			for k, v := range c.messages[fb] {
				out[k] = v
			}
		}
	}
	for k, v := range c.messages[norm] {
		out[k] = v
	}
	return out
}

// RawKeys returns all keys defined directly for locale (useful for parity tests).
func (c *Catalog) RawKeys(locale string) map[string]string {
	tbl := c.messages[locale]
	out := make(map[string]string, len(tbl))
	for k, v := range tbl {
		out[k] = v
	}
	return out
}

// ConfigureContext wires locale metadata, translation hook, and digit formatter into ctx.
func (c *Catalog) ConfigureContext(ctx *core.RenderContext, locale string, devanagariDigits bool) *core.RenderContext {
	if ctx == nil {
		ctx = core.NewRenderContext()
	}
	info := c.LocaleMeta(locale)
	ctx.Locale = info.Code
	ctx.Dir = info.Dir
	ctx.DevanagariDigits = devanagariDigits
	ctx.Translate = func(key string, args ...any) string {
		return c.T(info.Code, key, args...)
	}
	ctx.FormatDigits = ToDevanagariDigits
	return ctx
}

// ToDevanagariDigits converts ASCII digits '0'-'9' into Devanagari digits '०'-'९'.
func ToDevanagariDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s) * 2)
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune('०' + (r - '0'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// ToASCIIDigits converts Devanagari digits '०'-'९' back into ASCII digits '0'-'9'.
func ToASCIIDigits(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	for _, r := range s {
		if r >= '०' && r <= '९' {
			b.WriteRune('0' + (r - '०'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}

// FormatINR formats an integer rupee amount with Indian numbering (e.g., ₹12,34,567).
func FormatINR(amount int64, devanagariDigits bool) string {
	neg := amount < 0
	if neg {
		amount = -amount
	}
	s := fmt.Sprintf("%d", amount)
	if len(s) > 3 {
		head := s[:len(s)-3]
		tail := s[len(s)-3:]
		var parts []string
		for len(head) > 2 {
			parts = append([]string{head[len(head)-2:]}, parts...)
			head = head[:len(head)-2]
		}
		if len(head) > 0 {
			parts = append([]string{head}, parts...)
		}
		s = strings.Join(parts, ",") + "," + tail
	}
	if neg {
		s = "-₹" + s
	} else {
		s = "₹" + s
	}
	if devanagariDigits {
		return ToDevanagariDigits(s)
	}
	return s
}

// FormatDate formats a year/month/day using localized month names.
func (c *Catalog) FormatDate(locale string, day, month, year int, devanagariDigits bool) string {
	if month < 1 || month > 12 {
		return ""
	}
	mKey := fmt.Sprintf("month.%d", month)
	mName := c.T(locale, mKey)
	out := fmt.Sprintf("%d %s %d", day, mName, year)
	if devanagariDigits {
		return ToDevanagariDigits(out)
	}
	return out
}
