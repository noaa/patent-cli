package excerpt

import (
	"reflect"
	"strings"
	"testing"

	"github.com/area99/patent-cli/internal/parser"
)

func TestTerms(t *testing.T) {
	gs, err := Parse([]string{"seal*|waterproof", "hall sensor", "센서"})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct {
		g    int
		text string
		want []string
	}{
		{0, "A waterproof seal and a sealed housing", []string{"seal", "sealed", "waterproof"}},
		{0, "unsealed", nil},
		{1, "a Hall\n sensor; hall sensors", []string{"hall sensor"}},
		{2, "홀센서가 자기장을", []string{"센서"}},
	}
	for _, c := range cases {
		if got := gs[c.g].terms(c.text); !reflect.DeepEqual(got, c.want) {
			t.Errorf("group %d %q: got %v, want %v", c.g, c.text, got, c.want)
		}
	}
	if _, err := Parse([]string{"se*al"}); err == nil {
		t.Error("inner * should fail")
	}
	if _, err := Parse([]string{" | "}); err == nil {
		t.Error("empty pattern should fail")
	}
}

func TestFind(t *testing.T) {
	data := parser.PatentData{
		Abstract:         "A spectacle frame.",
		ClaimsStructured: []parser.StructuredClaim{{Number: "1", Text: "A frame with a sealed temple."}, {Number: "2", Text: "The frame of claim 1."}},
		DescriptionStructured: []parser.StructuredDescription{
			{Number: "1", Text: "Background."}, {Number: "2", Text: "The temple is potted."}, {Number: "3", Text: "A battery."}, {Number: "4", Text: "End."},
		},
		DescriptionSourceNumbered: true,
		DescriptionHeadings:       map[int][]string{1: {"DETAILED DESCRIPTION"}},
	}
	gs, _ := Parse([]string{"seal*|potted", "magnet"})
	r := Find(data, gs, Options{Context: 1})
	if r.Groups[0].Hits != 2 || !reflect.DeepEqual(r.Groups[0].Where, []string{"claim 1", "[0002]"}) {
		t.Errorf("group 1: %+v", r.Groups[0])
	}
	if r.Groups[1].Hits != 0 {
		t.Errorf("group 2: %+v", r.Groups[1])
	}
	var where []string
	for _, h := range r.Hits {
		w := h.Where
		if h.Context {
			w += "(c)"
		}
		where = append(where, w)
	}
	if want := []string{"claim 1", "[0001](c)", "[0002]", "[0003](c)"}; !reflect.DeepEqual(where, want) {
		t.Errorf("hits %v, want %v", where, want)
	}
	if r.Hits[2].Heading != "DETAILED DESCRIPTION" {
		t.Errorf("heading %q", r.Hits[2].Heading)
	}
	txt := RenderText("US1", "Frame", r)
	for _, s := range []string{`find 2 "magnet": no match`, "searched: abstract, 2 claims, 4 description paragraphs", "## DETAILED DESCRIPTION", "[0001] (context)"} {
		if !strings.Contains(txt, s) {
			t.Errorf("text lacks %q:\n%s", s, txt)
		}
	}
	r = Find(data, gs, Options{Parts: []string{"description"}})
	if r.Searched.Claims != 0 || r.Groups[0].Hits != 1 {
		t.Errorf("description only: %+v", r)
	}
}

func TestFindAll(t *testing.T) {
	data := parser.PatentData{
		Claims:                []string{"a coil", "a sealed coil", "a seal"},
		DescriptionStructured: []parser.StructuredDescription{{Number: "1", Text: "coil only"}},
	}
	gs, _ := Parse([]string{"coil*", "seal*"})
	r := Find(data, gs, Options{All: true})
	if len(r.Hits) != 1 || r.Hits[0].Where != "claim 2" || r.Groups[0].Hits != 3 || !r.Searched.SequentialNumbers {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(RenderText("US1", "t", r), "printed: 1 unit(s) matching every pattern") {
		t.Error(RenderText("US1", "t", r))
	}
}

func TestFindMax(t *testing.T) {
	data := parser.PatentData{Claims: []string{"coil a", "coil b", "coil c"}}
	gs, _ := Parse([]string{"coil"})
	r := Find(data, gs, Options{Max: 2})
	if len(r.Hits) != 2 || r.Searched.Matching != 3 || r.Searched.Omitted != 1 || r.Groups[0].Hits != 3 {
		t.Errorf("%+v", r)
	}
	if !strings.Contains(RenderText("US1", "t", r), "omitted: printed the first 2 of 3 matching parts") {
		t.Error(RenderText("US1", "t", r))
	}
}
