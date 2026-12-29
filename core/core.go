package core

import (
	"html"
	"sort"
	"strings"
)

// Node is the fundamental renderable unit across GoUILib.
// Every component, layout container, icon, and raw fragment implements Node.
type Node interface {
	Render(ctx *RenderContext) string
}

// NodeFunc adapts a function to the Node interface.
type NodeFunc func(ctx *RenderContext) string

// Render invokes the underlying function.
func (f NodeFunc) Render(ctx *RenderContext) string {
	if f == nil {
		return ""
	}
	return f(ctx)
}

// RenderContext carries active request/view state down the component tree.
// It holds the active theme ID, locale code, numeral preference, translator hook,
// and an optional CSP nonce.
type RenderContext struct {
	ThemeID          string
	Locale           string
	DevanagariDigits bool
	Dir              string
	Density          string
	CSPNonce         string
	Translate        func(key string, args ...any) string
	FormatDigits     func(s string) string
}

// NewRenderContext creates a RenderContext with sensible defaults.
func NewRenderContext() *RenderContext {
	return &RenderContext{
		ThemeID: "light",
		Locale:  "en",
		Dir:     "ltr",
	}
}

// T resolves a translation key using the context's translator, falling back to fallback.
func (c *RenderContext) T(key, fallback string, args ...any) string {
	if c != nil && c.Translate != nil {
		if v := c.Translate(key, args...); v != "" && v != key {
			return v
		}
	}
	return fallback
}

// Digits converts ASCII digits in s according to the context's numeral preference.
func (c *RenderContext) Digits(s string) string {
	if c != nil && c.DevanagariDigits && c.FormatDigits != nil {
		return c.FormatDigits(s)
	}
	return s
}

// Lang returns the active BCP-47 language tag (defaults to "en").
func (c *RenderContext) Lang() string {
	if c != nil && c.Locale != "" {
		return c.Locale
	}
	return "en"
}

// Theme returns the active theme ID (defaults to "light").
func (c *RenderContext) Theme() string {
	if c != nil && c.ThemeID != "" {
		return c.ThemeID
	}
	return "light"
}

// Text escapes and renders plain text.
func Text(s string) Node {
	return NodeFunc(func(_ *RenderContext) string {
		return html.EscapeString(s)
	})
}

// Raw renders trusted, pre-sanitized HTML or SVG markup directly.
// Callers must ensure s is safe and never pass untrusted user input.
func Raw(s string) Node {
	return NodeFunc(func(_ *RenderContext) string {
		return s
	})
}

// Fragment groups multiple nodes without a wrapper element.
func Fragment(children ...Node) Node {
	return NodeFunc(func(ctx *RenderContext) string {
		var b strings.Builder
		for _, ch := range children {
			if ch != nil {
				b.WriteString(ch.Render(ctx))
			}
		}
		return b.String()
	})
}

// If conditionally renders node when cond is true.
func If(cond bool, node Node) Node {
	if !cond {
		return nil
	}
	return node
}

// IfElse renders trueNode when cond is true, otherwise falseNode.
func IfElse(cond bool, trueNode, falseNode Node) Node {
	if cond {
		return trueNode
	}
	return falseNode
}

// Map transforms a slice of items into a Fragment of nodes.
func Map[T any](items []T, fn func(item T, index int) Node) Node {
	nodes := make([]Node, 0, len(items))
	for i, item := range items {
		if n := fn(item, i); n != nil {
			nodes = append(nodes, n)
		}
	}
	return Fragment(nodes...)
}

// Attrs is a string map of HTML attributes.
// Empty string values omit boolean-false semantics; use BoolAttr for boolean attributes.
type Attrs map[string]string

// MergeAttrs returns a new Attrs merging overrides on top of base.
func MergeAttrs(base, overrides Attrs) Attrs {
	if len(base) == 0 && len(overrides) == 0 {
		return nil
	}
	out := make(Attrs, len(base)+len(overrides))
	for k, v := range base {
		out[k] = v
	}
	for k, v := range overrides {
		if k == "class" && out["class"] != "" && v != "" {
			out["class"] = Classes(out["class"], v)
		} else {
			out[k] = v
		}
	}
	return out
}

// BoolAttrKey marks an attribute rendered as a valueless boolean HTML attribute.
const BoolAttrValue = "\x00__BOOL_TRUE__\x00"

// SetBool sets or deletes a boolean HTML attribute.
func (a Attrs) SetBool(name string, on bool) {
	if on {
		a[name] = BoolAttrValue
	} else {
		delete(a, name)
	}
}

// WriteAttrs writes sorted, safely escaped HTML attributes to b.
func WriteAttrs(b *strings.Builder, attrs Attrs) {
	if len(attrs) == 0 {
		return
	}
	keys := make([]string, 0, len(attrs))
	for k := range attrs {
		if k != "" {
			keys = append(keys, k)
		}
	}
	sort.Strings(keys)
	for _, k := range keys {
		v := attrs[k]
		if v == BoolAttrValue {
			b.WriteByte(' ')
			b.WriteString(EscapeAttrName(k))
			continue
		}
		if v == "" && k != "value" && k != "alt" && k != "placeholder" {
			continue
		}
		b.WriteByte(' ')
		b.WriteString(EscapeAttrName(k))
		b.WriteString(`="`)
		b.WriteString(html.EscapeString(v))
		b.WriteByte('"')
	}
}

// EscapeAttrName strips characters unsafe in HTML attribute names.
func EscapeAttrName(name string) string {
	var b strings.Builder
	b.Grow(len(name))
	for i := 0; i < len(name); i++ {
		c := name[i]
		if (c >= 'a' && c <= 'z') || (c >= 'A' && c <= 'Z') || (c >= '0' && c <= '9') || c == '-' || c == '_' || c == ':' || c == '.' {
			b.WriteByte(c)
		}
	}
	return b.String()
}

// Classes joins non-empty CSS class names, deduplicating exact duplicates while preserving order.
func Classes(parts ...string) string {
	var out []string
	seen := make(map[string]struct{}, len(parts))
	for _, p := range parts {
		for _, tok := range strings.Fields(p) {
			if tok == "" {
				continue
			}
			if _, ok := seen[tok]; !ok {
				seen[tok] = struct{}{}
				out = append(out, tok)
			}
		}
	}
	return strings.Join(out, " ")
}

// El builds a standard HTML element with escaped attributes and child nodes.
type El struct {
	Tag      string
	Attrs    Attrs
	Children []Node
	Void     bool
}

// H creates a generic HTML element node.
func H(tag string, attrs Attrs, children ...Node) *El {
	return &El{
		Tag:      tag,
		Attrs:    attrs,
		Children: children,
		Void:     isVoidTag(tag),
	}
}

// Render emits the HTML string for El.
func (e *El) Render(ctx *RenderContext) string {
	if e == nil || e.Tag == "" {
		return ""
	}
	tag := EscapeAttrName(e.Tag)
	var b strings.Builder
	b.WriteByte('<')
	b.WriteString(tag)
	WriteAttrs(&b, e.Attrs)
	if e.Void {
		b.WriteByte('>')
		return b.String()
	}
	b.WriteByte('>')
	for _, ch := range e.Children {
		if ch != nil {
			b.WriteString(ch.Render(ctx))
		}
	}
	b.WriteString("</")
	b.WriteString(tag)
	b.WriteByte('>')
	return b.String()
}

func isVoidTag(tag string) bool {
	switch strings.ToLower(tag) {
	case "area", "base", "br", "col", "embed", "hr", "img", "input", "link", "meta", "param", "source", "track", "wbr":
		return true
	default:
		return false
	}
}

// Escape is a convenience wrapper around html.EscapeString.
func Escape(s string) string {
	return html.EscapeString(s)
}

// SafeURL sanitizes URLs for href/src attributes, allowing http, https, mailto, tel,
// hash anchors, and relative paths while rejecting javascript:/vbscript:/data: HTML schemes.
func SafeURL(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return ""
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "javascript:") ||
		strings.HasPrefix(lower, "vbscript:") ||
		strings.HasPrefix(lower, "data:text/html") {
		return "#"
	}
	return s
}

// Style builds an inline CSS declaration string from key-value pairs (e.g. "gap", "1rem").
func Style(pairs ...string) string {
	var b strings.Builder
	for i := 0; i+1 < len(pairs); i += 2 {
		k := strings.TrimSpace(pairs[i])
		v := strings.TrimSpace(pairs[i+1])
		if k == "" || v == "" {
			continue
		}
		if b.Len() > 0 {
			b.WriteString("; ")
		}
		b.WriteString(k)
		b.WriteString(": ")
		b.WriteString(v)
	}
	return b.String()
}

// Aria returns an Attrs map with "aria-" prefixed keys for accessibility.
func Aria(pairs ...string) Attrs {
	a := make(Attrs, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i] != "" && pairs[i+1] != "" {
			a["aria-"+pairs[i]] = pairs[i+1]
		}
	}
	return a
}

// Data returns an Attrs map with "data-" prefixed keys.
func Data(pairs ...string) Attrs {
	a := make(Attrs, len(pairs)/2)
	for i := 0; i+1 < len(pairs); i += 2 {
		if pairs[i] != "" && pairs[i+1] != "" {
			a["data-"+pairs[i]] = pairs[i+1]
		}
	}
	return a
}
