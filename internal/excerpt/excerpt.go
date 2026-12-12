// Package excerpt finds the parts of a patent page (abstract, claims,
// description paragraphs) that contain given terms, so that a long
// specification can be read by excerpt (gp-cli lookup --find).
//
// A pattern is one concept: alternatives joined with "|" ("seal*|waterproof|
// moisture proof"). A term ending in "*" matches any word starting with it; a
// term of several words matches them in order with any whitespace between.
// Matching ignores case. A term end made of ASCII letters or digits must sit at
// a word boundary ("seal" does not match "sealant"; "seal*" does); a Hangul or
// other non-ASCII end has no boundary, so Korean terms match before particles
// and inside compounds ("센서" matches "센서가", "홀센서").
package excerpt

import (
	"fmt"
	"regexp"
	"sort"
	"strings"
	"unicode"

	"github.com/area99/patent-cli/internal/parser"
)

// Parts are the page parts --find can search.
var Parts = []string{"abstract", "claims", "description"}

// Group is one parsed pattern.
type Group struct {
	Pattern string
	terms_  []term
}

// term is one alternative: re finds it after an optional left boundary
// (group 1) and captures it in group 2; endBoundary asks for a non-letter,
// non-digit character (or the end) right after it, checked outside the
// regexp so that it is not consumed.
type term struct {
	re          *regexp.Regexp
	endBoundary bool
}

// Parse compiles patterns; each pattern is one group.
func Parse(patterns []string) ([]Group, error) {
	var out []Group
	for _, p := range patterns {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		g := Group{Pattern: p}
		for _, t := range strings.Split(p, "|") {
			t = strings.TrimSpace(t)
			if t == "" {
				continue
			}
			prefix := strings.HasSuffix(t, "*")
			t = strings.TrimSpace(strings.TrimRight(t, "*"))
			if t == "" {
				return nil, fmt.Errorf("--find %q: a term is only \"*\"", p)
			}
			if strings.ContainsAny(t, "*?") {
				return nil, fmt.Errorf("--find %q: \"*\" is allowed only at the end of a term", p)
			}
			words := strings.Fields(t)
			for i, w := range words {
				words[i] = regexp.QuoteMeta(w)
			}
			expr := strings.Join(words, `\s+`)
			if prefix {
				expr += `[\p{L}\p{N}]*`
			}
			left := `()`
			if asciiAlnum(firstRune(t)) {
				left = `(^|[^\p{L}\p{N}])`
			}
			re, err := regexp.Compile(`(?i)` + left + `(` + expr + `)`)
			if err != nil {
				return nil, fmt.Errorf("--find %q: %v", p, err)
			}
			g.terms_ = append(g.terms_, term{re: re, endBoundary: !prefix && asciiAlnum(lastRune(t))})
		}
		if len(g.terms_) > 0 {
			out = append(out, g)
		}
	}
	if len(out) == 0 {
		return nil, fmt.Errorf("--find needs at least one term")
	}
	return out, nil
}

func firstRune(s string) rune {
	for _, r := range s {
		return r
	}
	return 0
}

func lastRune(s string) rune {
	rs := []rune(s)
	if len(rs) == 0 {
		return 0
	}
	return rs[len(rs)-1]
}

func asciiAlnum(r rune) bool {
	return r < unicode.MaxASCII && (unicode.IsLetter(r) || unicode.IsDigit(r))
}

func wordRune(r rune) bool { return unicode.IsLetter(r) || unicode.IsDigit(r) }

// terms returns the distinct matched terms in text, lower-cased, in order of
// the pattern's alternatives.
func (g Group) terms(text string) []string {
	var out []string
	seen := map[string]bool{}
	for _, t := range g.terms_ {
		for _, m := range t.re.FindAllStringSubmatchIndex(text, -1) {
			end := m[5]
			if t.endBoundary && end < len(text) {
				if r := []rune(text[end:min(end+4, len(text))]); len(r) > 0 && wordRune(r[0]) {
					continue
				}
			}
			w := strings.ToLower(strings.Join(strings.Fields(text[m[4]:m[5]]), " "))
			if !seen[w] {
				seen[w] = true
				out = append(out, w)
			}
		}
	}
	return out
}

// Options select what Find searches.
type Options struct {
	Parts   []string // subset of Parts; empty = all
	Context int      // description paragraphs printed before and after each hit
	All     bool     // print only units that match every pattern (the counts still cover all units)
	Max     int      // print at most this many matching units (0 = all); the counts still cover all units
}

// Hit is one printed unit.
type Hit struct {
	Where   string   `json:"where"` // "abstract", "claim 3", "[0012]"
	Part    string   `json:"part"`  // abstract | claims | description
	Heading string   `json:"heading,omitempty"`
	Groups  []int    `json:"groups,omitempty"` // 1-based --find patterns matched
	Terms   []string `json:"terms,omitempty"`
	Context bool     `json:"context,omitempty"` // printed only as context of a neighbouring hit
	Text    string   `json:"text"`
}

// GroupSummary tells where one pattern matched.
type GroupSummary struct {
	N       int      `json:"n"`
	Pattern string   `json:"pattern"`
	Hits    int      `json:"hits"` // units that match
	Where   []string `json:"where"`
}

// Searched tells what was searched, so that "no hits" can be judged.
type Searched struct {
	Abstract   bool `json:"abstract"`
	Claims     int  `json:"claims"`
	Paragraphs int  `json:"paragraphs"`
	// FlatDescription is set when the description could not be split into
	// paragraphs and was searched as one unit.
	FlatDescription bool `json:"flat_description,omitempty"`
	// SequentialNumbers is set when the source has no paragraph numbers and
	// paragraphs are labelled [P001], [P002], … in page order.
	SequentialNumbers bool `json:"sequential_numbers,omitempty"`
	// AllPatterns is set with Options.All: only units matching every pattern are printed.
	AllPatterns bool `json:"all_patterns,omitempty"`
	// Matching counts the units that matched (every pattern with All);
	// Omitted counts those not printed because of Options.Max.
	Matching int `json:"matching"`
	Omitted  int `json:"omitted,omitempty"`
}

// Result is the excerpt of one patent.
type Result struct {
	Groups   []GroupSummary `json:"find"`
	Searched Searched       `json:"searched"`
	Hits     []Hit          `json:"matches"`
}

type unit struct {
	where, part, heading, text string
}

// Find searches data for groups.
func Find(data parser.PatentData, groups []Group, opt Options) Result {
	want := map[string]bool{}
	for _, p := range opt.Parts {
		want[p] = true
	}
	if len(want) == 0 {
		for _, p := range Parts {
			want[p] = true
		}
	}

	var units []unit
	var res Result
	if want["abstract"] && strings.TrimSpace(data.Abstract) != "" {
		units = append(units, unit{where: "abstract", part: "abstract", text: data.Abstract})
		res.Searched.Abstract = true
	}
	if want["claims"] {
		if len(data.ClaimsStructured) > 0 {
			for _, c := range data.ClaimsStructured {
				units = append(units, unit{where: "claim " + strings.TrimLeft(c.Number, "0"), part: "claims", text: c.Text})
			}
			res.Searched.Claims = len(data.ClaimsStructured)
		} else {
			for i, c := range data.Claims {
				units = append(units, unit{where: fmt.Sprintf("claim %d", i+1), part: "claims", text: c})
			}
			res.Searched.Claims = len(data.Claims)
		}
	}
	descStart := len(units)
	if want["description"] {
		if len(data.DescriptionStructured) > 0 {
			heading := ""
			for i, p := range data.DescriptionStructured {
				if hs := data.DescriptionHeadings[i]; len(hs) > 0 {
					heading = hs[len(hs)-1]
				}
				units = append(units, unit{where: paraLabel(data, i), part: "description", heading: heading, text: p.Text})
			}
			res.Searched.Paragraphs = len(data.DescriptionStructured)
			res.Searched.SequentialNumbers = !data.DescriptionSourceNumbered
		} else if strings.TrimSpace(data.Description) != "" {
			units = append(units, unit{where: "description", part: "description", text: data.Description})
			res.Searched.FlatDescription = true
		}
	}

	res.Groups = make([]GroupSummary, len(groups))
	for gi, g := range groups {
		res.Groups[gi] = GroupSummary{N: gi + 1, Pattern: g.Pattern, Where: []string{}}
	}
	matched := make([]Hit, len(units))
	isHit := make([]bool, len(units))
	for ui, u := range units {
		h := Hit{Where: u.where, Part: u.part, Heading: u.heading, Text: u.text}
		for gi, g := range groups {
			if ts := g.terms(u.text); len(ts) > 0 {
				h.Groups = append(h.Groups, gi+1)
				h.Terms = append(h.Terms, ts...)
				res.Groups[gi].Hits++
				res.Groups[gi].Where = append(res.Groups[gi].Where, u.where)
			}
		}
		matched[ui] = h
		isHit[ui] = len(h.Groups) > 0
		if opt.All {
			isHit[ui] = len(h.Groups) == len(groups)
		}
	}
	res.Searched.AllPatterns = opt.All

	// Context: neighbouring description paragraphs of a description hit.
	show := map[int]bool{}
	printed := 0
	for ui := range units {
		if !isHit[ui] {
			continue
		}
		res.Searched.Matching++
		if opt.Max > 0 && printed >= opt.Max {
			res.Searched.Omitted++
			continue
		}
		printed++
		show[ui] = true
		if units[ui].part != "description" || opt.Context <= 0 {
			continue
		}
		for d := 1; d <= opt.Context; d++ {
			if j := ui - d; j >= descStart {
				show[j] = true
			}
			if j := ui + d; j < len(units) {
				show[j] = true
			}
		}
	}
	idx := make([]int, 0, len(show))
	for i := range show {
		idx = append(idx, i)
	}
	sort.Ints(idx)
	res.Hits = []Hit{}
	for _, i := range idx {
		h := matched[i]
		h.Context = !isHit[i]
		res.Hits = append(res.Hits, h)
	}
	return res
}

// paraLabel labels description paragraph i like lookup --description-format
// numbered: the source number ("[0012]") or a sequential one ("[P012]").
func paraLabel(data parser.PatentData, i int) string {
	if data.DescriptionSourceNumbered {
		n := data.DescriptionStructured[i].Number
		for len(n) < 4 {
			n = "0" + n
		}
		return "[" + n + "]"
	}
	return fmt.Sprintf("[P%03d]", i+1)
}

// RenderText renders one patent's excerpt for reading.
func RenderText(number, title string, r Result) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s — %s\n", number, title)
	for _, g := range r.Groups {
		if g.Hits == 0 {
			fmt.Fprintf(&b, "find %d %q: no match\n", g.N, g.Pattern)
			continue
		}
		fmt.Fprintf(&b, "find %d %q: %d — %s\n", g.N, g.Pattern, g.Hits, strings.Join(g.Where, ", "))
	}
	s := r.Searched
	desc := fmt.Sprintf("%d description paragraphs", s.Paragraphs)
	if s.FlatDescription {
		desc = "description (not split into paragraphs)"
	}
	abs := ""
	if s.Abstract {
		abs = "abstract, "
	}
	fmt.Fprintf(&b, "searched: %s%d claims, %s\n", abs, s.Claims, desc)
	if s.SequentialNumbers {
		b.WriteString("note: the source has no paragraph numbers; [P001], [P002], … count paragraphs in page order\n")
	}
	if s.AllPatterns {
		fmt.Fprintf(&b, "printed: %d unit(s) matching every pattern\n", s.Matching-s.Omitted)
	}
	if s.Omitted > 0 {
		fmt.Fprintf(&b, "omitted: printed the first %d of %d matching parts; narrow with --find-all or --find-in, or raise --max-matches (0 = all)\n", s.Matching-s.Omitted, s.Matching)
	}
	heading := ""
	for _, h := range r.Hits {
		if h.Heading != "" && h.Heading != heading {
			fmt.Fprintf(&b, "\n## %s\n", h.Heading)
			heading = h.Heading
		}
		tag := ""
		switch {
		case h.Context:
			tag = " (context)"
		case len(h.Groups) > 0:
			gs := make([]string, len(h.Groups))
			for i, g := range h.Groups {
				gs[i] = fmt.Sprint(g)
			}
			tag = fmt.Sprintf(" {find %s: %s}", strings.Join(gs, ","), strings.Join(h.Terms, ", "))
		}
		fmt.Fprintf(&b, "\n%s%s\n%s\n", h.Where, tag, h.Text)
	}
	return b.String()
}
