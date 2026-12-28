package i18n

import "strings"

// OptionalIndicLocales defines pluggable locale metadata for additional major Indian languages
// ready for apps to register with custom message packs via RegisterIndicLocale.
var OptionalIndicLocales = []LocaleInfo{
	{Code: "gu", NativeName: "ગુજરાતી", Name: "Gujarati", Script: "Gujarati", Dir: "ltr", Fallbacks: []string{"hi", "en"}},
	{Code: "bn", NativeName: "বাংলা", Name: "Bengali", Script: "Bengali", Dir: "ltr", Fallbacks: []string{"en"}},
	{Code: "ta", NativeName: "தமிழ்", Name: "Tamil", Script: "Tamil", Dir: "ltr", Fallbacks: []string{"en"}},
	{Code: "te", NativeName: "తెలుగు", Name: "Telugu", Script: "Telugu", Dir: "ltr", Fallbacks: []string{"en"}},
	{Code: "kn", NativeName: "ಕನ್ನಡ", Name: "Kannada", Script: "Kannada", Dir: "ltr", Fallbacks: []string{"en"}},
}

var indicDigitZero = map[string]rune{
	"hi": '०',
	"mr": '०',
	"gu": '૦',
	"bn": '০',
	"ta": '௦',
	"te": '౦',
	"kn": '೦',
}

// RegisterIndicLocale registers one of the optional Indic locales along with its translated
// message dictionary (falling back seamlessly to English for any omitted key).
func (c *Catalog) RegisterIndicLocale(code string, messages map[string]string) bool {
	for _, info := range OptionalIndicLocales {
		if info.Code == code {
			c.RegisterLocale(info)
			if len(messages) > 0 {
				c.LoadMessages(code, messages)
			}
			return true
		}
	}
	return false
}

// FormatIndicDigits converts ASCII digits (0-9) to the native numeral system of locale
// when supported (Devanagari, Gujarati, Bengali, Tamil, Telugu, Kannada).
func FormatIndicDigits(s, locale string) string {
	zero, ok := indicDigitZero[strings.ToLower(strings.TrimSpace(locale))]
	if !ok {
		return s
	}
	var b strings.Builder
	b.Grow(len(s) * 2)
	for _, r := range s {
		if r >= '0' && r <= '9' {
			b.WriteRune(zero + (r - '0'))
		} else {
			b.WriteRune(r)
		}
	}
	return b.String()
}
