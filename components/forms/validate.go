package forms

import (
	"fmt"
	"net/mail"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/narayane88/GoUILib/v3/core"
)

// FieldRule defines server-side validation constraints for one named form field.
type FieldRule struct {
	Name     string
	Label    string
	Required bool
	MinLen   int
	MaxLen   int
	Email    bool
	HasMin   bool
	MinNum   float64
	HasMax   bool
	MaxNum   float64
	Pattern  *regexp.Regexp
	Msg      string // optional custom error override
}

// ValidationResult collects localized field errors from Validate.
type ValidationResult struct {
	Errors map[string]string
}

// Valid reports whether all rules passed with zero errors.
func (vr ValidationResult) Valid() bool {
	return len(vr.Errors) == 0
}

// Error returns the validation error for field name, or empty string if valid.
func (vr ValidationResult) Error(name string) string {
	return vr.Errors[name]
}

// Validate runs typed validation rules against submitted form values (e.g. req.Form)
// and returns localized EN / HI / MR error messages via ctx.T.
func Validate(ctx *core.RenderContext, values url.Values, rules []FieldRule) ValidationResult {
	res := ValidationResult{Errors: make(map[string]string)}
	for _, r := range rules {
		label := r.Label
		if label == "" {
			label = r.Name
		}
		raw := strings.TrimSpace(values.Get(r.Name))
		setErr := func(msg string) {
			if r.Msg != "" {
				res.Errors[r.Name] = r.Msg
			} else {
				res.Errors[r.Name] = msg
			}
		}
		if r.Required && raw == "" {
			setErr(fmt.Sprintf("%s: %s", label, ctx.T("val.required", "is required")))
			continue
		}
		if raw == "" {
			continue
		}
		n := utf8.RuneCountInString(raw)
		if r.MinLen > 0 && n < r.MinLen {
			setErr(fmt.Sprintf("%s: %s %s", label, ctx.T("val.minLen", "minimum length"), ctx.Digits(fmt.Sprintf("%d", r.MinLen))))
			continue
		}
		if r.MaxLen > 0 && n > r.MaxLen {
			setErr(fmt.Sprintf("%s: %s %s", label, ctx.T("val.maxLen", "maximum length"), ctx.Digits(fmt.Sprintf("%d", r.MaxLen))))
			continue
		}
		if r.Email {
			if _, err := mail.ParseAddress(raw); err != nil {
				setErr(fmt.Sprintf("%s: %s", label, ctx.T("val.email", "enter a valid email address")))
				continue
			}
		}
		if r.HasMin || r.HasMax {
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				setErr(fmt.Sprintf("%s: %s", label, ctx.T("val.number", "must be a number")))
				continue
			}
			if r.HasMin && v < r.MinNum {
				setErr(fmt.Sprintf("%s: %s %s", label, ctx.T("val.minNum", "must be at least"), ctx.Digits(strconv.FormatFloat(r.MinNum, 'f', -1, 64))))
				continue
			}
			if r.HasMax && v > r.MaxNum {
				setErr(fmt.Sprintf("%s: %s %s", label, ctx.T("val.maxNum", "must be at most"), ctx.Digits(strconv.FormatFloat(r.MaxNum, 'f', -1, 64))))
				continue
			}
		}
		if r.Pattern != nil && !r.Pattern.MatchString(raw) {
			setErr(fmt.Sprintf("%s: %s", label, ctx.T("val.invalid", "invalid format")))
		}
	}
	return res
}
