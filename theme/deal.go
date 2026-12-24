package theme

import (
	"fmt"
	"sort"
	"strings"
)

// DealResult holds a recommended theme and why it matched the prompt.
type DealResult struct {
	Theme  *Theme
	Score  int
	Reason string
}

// Deal recommends up to count material themes matching a prompt or domain description,
// skipping IDs in exclude so repeated builds stay visually diverse.
func (m *Manager) Deal(prompt string, count int, exclude ...string) []DealResult {
	if count <= 0 {
		count = 3
	}
	skip := make(map[string]struct{}, len(exclude))
	for _, id := range exclude {
		skip[strings.ToLower(strings.TrimSpace(id))] = struct{}{}
	}

	q := strings.ToLower(prompt)
	tokens := strings.FieldsFunc(q, func(r rune) bool {
		return !(r >= 'a' && r <= 'z') && !(r >= '0' && r <= '9') && r != '-'
	})

	results := make([]DealResult, 0, len(m.order))
	for _, t := range m.List() {
		if _, banned := skip[strings.ToLower(t.ID)]; banned {
			continue
		}
		score := 0
		var hits []string
		for _, kw := range t.Keywords {
			kwl := strings.ToLower(kw)
			if strings.Contains(q, kwl) {
				score += 3
				hits = append(hits, kw)
				continue
			}
			for _, tok := range tokens {
				if len(tok) >= 3 && strings.Contains(kwl, tok) {
					score += 1
					hits = append(hits, kw)
					break
				}
			}
		}
		if strings.Contains(q, strings.ToLower(string(t.Genre))) {
			score += 2
			hits = append(hits, string(t.Genre))
		}
		if strings.Contains(q, string(t.Polarity)) {
			score += 2
			hits = append(hits, string(t.Polarity))
		}
		reason := t.Material
		if reason == "" {
			reason = t.Description
		}
		if len(hits) > 0 {
			reason = fmt.Sprintf("matched [%s] — %s", strings.Join(uniqueStrings(hits, 3), ", "), reason)
		}
		results = append(results, DealResult{Theme: t, Score: score, Reason: reason})
	}

	sort.SliceStable(results, func(i, j int) bool {
		if results[i].Score != results[j].Score {
			return results[i].Score > results[j].Score
		}
		return results[i].Theme.Genre != GenreClassic && results[j].Theme.Genre == GenreClassic
	})

	if len(results) > count {
		results = results[:count]
	}
	return results
}

// ByGenre returns all registered themes matching genre.
func (m *Manager) ByGenre(g Genre) []*Theme {
	var out []*Theme
	for _, t := range m.List() {
		if t.Genre == g {
			out = append(out, t)
		}
	}
	return out
}

// Genres returns the distinct genres present in the manager in display order.
func (m *Manager) Genres() []Genre {
	want := []Genre{GenreModernMinimal, GenreEditorial, GenreAtmospheric, GenrePlayful, GenreClassic}
	var out []Genre
	for _, g := range want {
		if len(m.ByGenre(g)) > 0 {
			out = append(out, g)
		}
	}
	return out
}

// ContrastFinding records one WCAG contrast audit measurement.
type ContrastFinding struct {
	ThemeID string
	Pair    string
	Ratio   float64
	Target  float64
	Passed  bool
}

// AuditContrast checks WCAG AA/AAA ratios across all registered themes.
func (m *Manager) AuditContrast() []ContrastFinding {
	var out []ContrastFinding
	for _, t := range m.List() {
		target := 4.5
		if t.ID == "high-contrast" {
			target = 7.0
		}
		checks := []struct {
			pair string
			fg   string
			bg   string
			min  float64
		}{
			{"FgPrimary/BgCanvas", t.Colors.FgPrimary, t.Colors.BgCanvas, target},
			{"FgPrimary/BgSurface", t.Colors.FgPrimary, t.Colors.BgSurface, target},
			{"Primary.Fg/Primary.Base", t.Colors.Primary.Fg, t.Colors.Primary.Base, 4.5},
			{"Success.Fg/Success.Base", t.Colors.Success.Fg, t.Colors.Success.Base, 4.5},
			{"Danger.Fg/Danger.Base", t.Colors.Danger.Fg, t.Colors.Danger.Base, 4.5},
		}
		for _, ch := range checks {
			ratio := ContrastRatio(ch.fg, ch.bg)
			out = append(out, ContrastFinding{
				ThemeID: t.ID,
				Pair:    ch.pair,
				Ratio:   ratio,
				Target:  ch.min,
				Passed:  ratio >= ch.min,
			})
		}
	}
	return out
}

func uniqueStrings(in []string, max int) []string {
	seen := make(map[string]struct{}, len(in))
	var out []string
	for _, s := range in {
		if _, ok := seen[s]; ok {
			continue
		}
		seen[s] = struct{}{}
		out = append(out, s)
		if len(out) >= max {
			break
		}
	}
	return out
}
