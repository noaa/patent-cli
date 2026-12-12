package formatter

import (
	"bytes"
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/area99/patent-cli/internal/parser"
)

func sampleDataMap() *DataMap {
	data := parser.PatentData{
		PublicationNumber: "US8725880B2",
		Title:             "Test Patent Title",
		Assignee:          "ACME Corp",
		FilingDate:        "2010-09-20",
	}
	return ToDataMap(data)
}

func TestRender_JSON_Envelope(t *testing.T) {
	dm := sampleDataMap()
	out := Render(dm, "json", false, false)

	var env struct {
		OK      bool            `json:"ok"`
		Results json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, out)
	}
	if !env.OK {
		t.Error("ok should be true")
	}
	if len(env.Results) == 0 {
		t.Error("results should not be empty")
	}
}

func TestRender_JSON_ResultsFields(t *testing.T) {
	dm := sampleDataMap()
	out := Render(dm, "json", false, false)

	var env struct {
		Results map[string]interface{} `json:"results"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if env.Results["title"] != "Test Patent Title" {
		t.Errorf("results.title = %v, want %q", env.Results["title"], "Test Patent Title")
	}
	if env.Results["assignee"] != "ACME Corp" {
		t.Errorf("results.assignee = %v, want %q", env.Results["assignee"], "ACME Corp")
	}
}

func TestRender_JSON_Minify(t *testing.T) {
	dm := sampleDataMap()
	compact := Render(dm, "json", true, false)
	indented := Render(dm, "json", false, false)

	if strings.Contains(compact, "\n") {
		t.Error("minified output should not contain newlines")
	}
	if len(compact) >= len(indented) {
		t.Error("minified output should be shorter than indented")
	}
	// both must be valid JSON
	if !json.Valid([]byte(compact)) {
		t.Error("minified output is not valid JSON")
	}
}

func TestRender_Text_NoEnvelope(t *testing.T) {
	dm := sampleDataMap()
	out := Render(dm, "text", false, false)

	if strings.HasPrefix(out, "{") {
		t.Error("text output should not start with '{' (no JSON envelope)")
	}
	if !strings.Contains(out, "Test Patent Title") {
		t.Error("text output should contain the title")
	}
}

func TestRender_TSV_HasHeader(t *testing.T) {
	dm := sampleDataMap()
	out := Render(dm, "tsv", false, false)

	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) < 2 {
		t.Fatalf("TSV output should have at least a header and data row, got %d lines", len(lines))
	}
	if !strings.Contains(lines[0], "publication_number") {
		t.Error("TSV header should contain 'publication_number'")
	}
}

func TestSelectFields(t *testing.T) {
	dm := sampleDataMap()
	filtered := SelectFields(dm, []string{"title", "assignee"})

	if _, ok := filtered.Get("title"); !ok {
		t.Error("filtered map should contain 'title'")
	}
	if _, ok := filtered.Get("assignee"); !ok {
		t.Error("filtered map should contain 'assignee'")
	}
	if _, ok := filtered.Get("filing_date"); ok {
		t.Error("filtered map should not contain 'filing_date'")
	}
}

func TestSelectFields_WarningsCarriedOver(t *testing.T) {
	dm := sampleDataMap()
	dm.warnings = []Warning{
		{Field: "title", Code: "SECTION_PRESENT_BUT_EMPTY", Message: "test"},
		{Field: "claims_structured", Code: "TRANSLATED_PAGE_NO_TYPE_INFO", Message: "test"},
	}

	filtered := SelectFields(dm, []string{"title"})
	if len(filtered.warnings) != 1 || filtered.warnings[0].Field != "title" {
		t.Errorf("SelectFields must keep only the selected fields' warnings, got %+v", filtered.warnings)
	}
}

func TestEmptySectionWarnings(t *testing.T) {
	data := parser.PatentData{
		Title:           "T",
		Abstract:        "present",
		SectionsPresent: map[string]bool{"abstract": true, "claims": true, "description": true, "forward_citations": true},
	}
	dm := ToDataMap(data)
	got := map[string]bool{}
	for _, w := range dm.Warnings() {
		if w.Code != "SECTION_PRESENT_BUT_EMPTY" {
			t.Errorf("unexpected warning %+v", w)
		}
		got[w.Field] = true
	}
	want := map[string]bool{"claims": true, "description": true, "forward_citations": true}
	if len(got) != len(want) {
		t.Errorf("warned fields = %v, want %v", got, want)
	}
	for f := range want {
		if !got[f] {
			t.Errorf("missing warning for %s", f)
		}
	}

	AddStructuredFields(dm, data)
	structured := 0
	for _, w := range dm.Warnings() {
		if w.Field == "claims_structured" || w.Field == "description_structured" {
			structured++
		}
	}
	if structured != 2 {
		t.Errorf("got %d structured-field warnings, want 2", structured)
	}

	if w := ToDataMap(parser.PatentData{}).Warnings(); len(w) != 0 {
		t.Errorf("no sections present: got warnings %+v", w)
	}
}

func TestWarnings_NoTypeInfo(t *testing.T) {
	// Translated page: claims present but none have Type set
	claims := []parser.StructuredClaim{
		{Number: "1", Text: "A method comprising doing something substantial enough to be a real claim."},
		{Number: "2", Text: "The method of claim 1, further comprising another step that is quite long."},
	}
	warnings := claimsStructuredWarnings(claims)

	found := false
	for _, w := range warnings {
		if w.Code == "TRANSLATED_PAGE_NO_TYPE_INFO" {
			found = true
		}
	}
	if !found {
		t.Error("expected TRANSLATED_PAGE_NO_TYPE_INFO warning for claims without type")
	}
}

func TestWarnings_WithTypeInfo_NoWarning(t *testing.T) {
	// Non-translated page: claims have Type set → no warning
	claims := []parser.StructuredClaim{
		{Number: "1", Type: "independent", Text: "A method comprising doing something substantial enough."},
		{Number: "2", Type: "dependent", DependsOn: []string{"1"}, Text: "The method of claim 1, further comprising another step."},
	}
	warnings := claimsStructuredWarnings(claims)

	for _, w := range warnings {
		if w.Code == "TRANSLATED_PAGE_NO_TYPE_INFO" {
			t.Error("unexpected TRANSLATED_PAGE_NO_TYPE_INFO warning when type info is present")
		}
	}
}

func TestWarnings_SuspiciouslyShortText(t *testing.T) {
	claims := []parser.StructuredClaim{
		{Number: "1", Text: "delete"},
		{Number: "2", Text: "A method comprising a substantially long claim text that is fine."},
	}
	warnings := claimsStructuredWarnings(claims)

	found := false
	for _, w := range warnings {
		if w.Code == "SUSPICIOUSLY_SHORT_CLAIM_TEXT" {
			found = true
			if !strings.Contains(w.Message, "1") {
				t.Error("warning message should mention claim 1")
			}
		}
	}
	if !found {
		t.Error("expected SUSPICIOUSLY_SHORT_CLAIM_TEXT warning for claim with 'delete' text")
	}
}

func TestWarnings_AppearsInJSONEnvelope(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "KR102345678B1",
		ClaimsStructured: []parser.StructuredClaim{
			{Number: "1", Text: "delete"},
			{Number: "2", Text: "A device comprising components as described in claim 1 with sufficient length."},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	out := Render(dm, "json", false, false)

	var env struct {
		OK       bool            `json:"ok"`
		Results  json.RawMessage `json:"results"`
		Warnings []Warning       `json:"_warnings"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, out)
	}
	if len(env.Warnings) == 0 {
		t.Error("expected _warnings in JSON envelope when claims have quality issues")
	}
}

func TestWarnings_AbsentInTextOutput(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "KR102345678B1",
		ClaimsStructured: []parser.StructuredClaim{
			{Number: "1", Text: "delete"},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	out := Render(dm, "text", false, false)
	if strings.Contains(out, "_warnings") {
		t.Error("_warnings should not appear in text output")
	}
}

func TestWarnings_AbsentWhenNoIssues(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "US8725880B2",
		ClaimsStructured: []parser.StructuredClaim{
			{Number: "1", Type: "independent", Text: "A method comprising a substantially long and well-formed claim text."},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	out := Render(dm, "json", false, false)

	var env struct {
		Warnings *[]Warning `json:"_warnings"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if env.Warnings != nil {
		t.Errorf("_warnings should be absent when no issues detected, got: %v", *env.Warnings)
	}
}

// ── AddStructuredFields ───────────────────────────────────────────────────────

func TestAddStructuredFields_PopulatesDataMap(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "US8725880B2",
		ClaimsStructured: []parser.StructuredClaim{
			{Number: "1", Type: "independent", Text: "A method comprising a novel step."},
			{Number: "2", Type: "dependent", DependsOn: []string{"1"}, Text: "The method of claim 1, further comprising."},
		},
		DescriptionStructured: []parser.StructuredDescription{
			{Number: "1", ID: "p-0001", Text: "This invention relates to a novel device."},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	if _, ok := dm.Get("claims_structured"); !ok {
		t.Error("claims_structured should be present after AddStructuredFields")
	}
	if _, ok := dm.Get("description_structured"); !ok {
		t.Error("description_structured should be present after AddStructuredFields")
	}
}

func TestAddStructuredFields_DescriptionSections(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "KR101436225B1",
		DescriptionSections: &parser.DescriptionSections{
			TechnicalField: []parser.StructuredDescription{
				{Number: "1", Text: "기술분야 내용."},
			},
			BackgroundArt: []parser.StructuredDescription{
				{Number: "2", Text: "배경기술 내용."},
			},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	v, ok := dm.Get("description_sections")
	if !ok {
		t.Fatal("description_sections should be present after AddStructuredFields")
	}
	sec, ok := v.(parser.DescriptionSections)
	if !ok {
		t.Fatalf("description_sections value type = %T, want parser.DescriptionSections", v)
	}
	if len(sec.TechnicalField) != 1 {
		t.Errorf("TechnicalField len = %d, want 1", len(sec.TechnicalField))
	}
	if len(sec.DescriptionOfDrawings) != 0 {
		t.Errorf("DescriptionOfDrawings len = %d, want 0 (absent tag)", len(sec.DescriptionOfDrawings))
	}
}

func TestAddStructuredFields_DescriptionSections_NilFallsBackToEmpty(t *testing.T) {
	data := parser.PatentData{PublicationNumber: "US9999999B2"}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	v, ok := dm.Get("description_sections")
	if !ok {
		t.Fatal("description_sections key should be present even when data is empty")
	}
	sec, ok := v.(parser.DescriptionSections)
	if !ok {
		t.Fatalf("description_sections value type = %T, want parser.DescriptionSections", v)
	}
	if len(sec.TechnicalField) != 0 || len(sec.BackgroundArt) != 0 {
		t.Errorf("expected empty DescriptionSections, got %+v", sec)
	}
}

func TestAddStructuredFields_EmptyData_SetsEmptySlices(t *testing.T) {
	data := parser.PatentData{PublicationNumber: "US9999999B2"}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	v, ok := dm.Get("claims_structured")
	if !ok {
		t.Fatal("claims_structured key should be present even when data is empty")
	}
	claims, ok := v.([]parser.StructuredClaim)
	if !ok {
		t.Fatalf("claims_structured value type = %T, want []parser.StructuredClaim", v)
	}
	if len(claims) != 0 {
		t.Errorf("expected empty claims slice, got %d items", len(claims))
	}
}

func TestAddStructuredFields_NotInDefaultOutput(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "US8725880B2",
		ClaimsStructured: []parser.StructuredClaim{
			{Number: "1", Type: "independent", Text: "A method comprising something."},
		},
	}
	dm := ToDataMap(data)
	// Without calling AddStructuredFields, claims_structured must not appear.
	if _, ok := dm.Get("claims_structured"); ok {
		t.Error("claims_structured should not be in default DataMap (opt-in only)")
	}
}

// ── StructuredFieldNames ──────────────────────────────────────────────────────

func TestStructuredFieldNames_Contents(t *testing.T) {
	want := map[string]bool{
		"claims_structured":      true,
		"description_structured": true,
		"description_sections":   true,
		"events":                 true,
		"parent_applications":    true,
		"child_applications":     true,
		"priority_claims":        true,
		"cpc_structured":         true,
	}
	if len(StructuredFieldNames) != len(want) {
		t.Errorf("StructuredFieldNames has %d entries, want %d", len(StructuredFieldNames), len(want))
	}
	for _, name := range StructuredFieldNames {
		if !want[name] {
			t.Errorf("unexpected entry in StructuredFieldNames: %q", name)
		}
	}
}

// ── TSV serialization of structured types ────────────────────────────────────

func TestRelatedApplications_OptInAndTSV(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "US9584453B2",
		ParentApplications: []parser.RelatedApplication{
			{ApplicationNumber: "US12/774,700", RelationType: "Continuation", PublicationNumber: "US8510395B2", FilingDate: "2010-05-05"},
		},
	}
	dm := ToDataMap(data)
	if _, ok := dm.Get("parent_applications"); ok {
		t.Fatal("parent_applications should not be in default DataMap (opt-in only)")
	}
	AddStructuredFields(dm, data)
	if v, _ := dm.Get("child_applications"); v == nil || len(v.([]parser.RelatedApplication)) != 0 {
		t.Errorf("child_applications = %#v, want empty list", v)
	}
	sel := SelectFields(dm, []string{"parent_applications"})
	out := Render(sel, "tsv", false, false)
	if want := "US12/774,700 (Continuation) US8510395B2 2010-05-05"; !strings.Contains(out, want) {
		t.Errorf("TSV output %q does not contain %q", out, want)
	}
}

func TestCPCStructured_OptInAndTSV(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "US9584453B2",
		CPCCodes:          []string{"G06Q10/10", "H04L51/16"},
		CPCStructured: []parser.CPCClassification{
			{Code: "G06Q10/10", Description: "Office automation; Time management", Leaf: true},
			{Code: "H04L51/16", Leaf: true, First: true},
		},
	}
	dm := ToDataMap(data)
	if _, ok := dm.Get("cpc_structured"); ok {
		t.Fatal("cpc_structured should not be in default DataMap (opt-in only)")
	}
	AddStructuredFields(dm, data)
	out := Render(SelectFields(dm, []string{"cpc_structured"}), "tsv", false, false)
	if want := "G06Q10/10 [leaf]: Office automation; Time management; H04L51/16 [leaf, first]"; !strings.Contains(out, want) {
		t.Errorf("TSV output %q does not contain %q", out, want)
	}

	empty := ToDataMap(parser.PatentData{})
	AddStructuredFields(empty, parser.PatentData{})
	if v, _ := empty.Get("cpc_structured"); v == nil || len(v.([]parser.CPCClassification)) != 0 {
		t.Errorf("cpc_structured = %#v, want empty list", v)
	}
}

func TestRender_TSV_StructuredClaims(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "US8725880B2",
		ClaimsStructured: []parser.StructuredClaim{
			{Number: "1", Type: "independent", Text: "Claim one text."},
			{Number: "2", Type: "dependent", DependsOn: []string{"1"}, Text: "Claim two text."},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	out := Render(dm, "tsv", false, false)
	if !strings.Contains(out, "claims_structured") {
		t.Error("TSV output should contain claims_structured header")
	}
	if !strings.Contains(out, "Claim one text") {
		t.Error("TSV output should contain claim text")
	}
}

func TestRender_TSV_StructuredDescription(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "US8725880B2",
		DescriptionStructured: []parser.StructuredDescription{
			{Number: "1", ID: "p-0001", Text: "First paragraph."},
			{Number: "2", ID: "p-0002", Text: "Second paragraph."},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	out := Render(dm, "tsv", false, false)
	if !strings.Contains(out, "description_structured") {
		t.Error("TSV output should contain description_structured header")
	}
	if !strings.Contains(out, "First paragraph") {
		t.Error("TSV output should contain description text")
	}
}

func TestRender_TSV_DescriptionSections(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "KR101436225B1",
		DescriptionSections: &parser.DescriptionSections{
			TechnicalField: []parser.StructuredDescription{
				{Number: "1", Text: "기술분야 내용."},
			},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	out := Render(dm, "tsv", false, false)
	if !strings.Contains(out, "description_sections") {
		t.Error("TSV output should contain description_sections header")
	}
	if !strings.Contains(out, "technical-field") {
		t.Error("TSV output should contain the technical-field section tag")
	}
	if !strings.Contains(out, "기술분야 내용") {
		t.Error("TSV output should contain the section paragraph text")
	}
}

func TestRender_JSON_StructuredClaims_HasTypeAndDependsOn(t *testing.T) {
	data := parser.PatentData{
		PublicationNumber: "US8725880B2",
		ClaimsStructured: []parser.StructuredClaim{
			{Number: "1", Type: "independent", Text: "A method comprising something."},
			{Number: "2", Type: "dependent", DependsOn: []string{"1"}, Text: "The method of claim 1."},
		},
	}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)

	out := Render(dm, "json", false, false)

	var env struct {
		Results struct {
			ClaimsStructured []struct {
				Number    string   `json:"number"`
				Type      string   `json:"type"`
				DependsOn []string `json:"depends_on"`
				Text      string   `json:"text"`
			} `json:"claims_structured"`
		} `json:"results"`
	}
	if err := json.Unmarshal([]byte(out), &env); err != nil {
		t.Fatalf("invalid JSON: %v\noutput: %s", err, out)
	}
	claims := env.Results.ClaimsStructured
	if len(claims) != 2 {
		t.Fatalf("got %d claims in JSON, want 2", len(claims))
	}
	if claims[0].Type != "independent" {
		t.Errorf("claims[0].type = %q, want independent", claims[0].Type)
	}
	if claims[1].Type != "dependent" {
		t.Errorf("claims[1].type = %q, want dependent", claims[1].Type)
	}
	if len(claims[1].DependsOn) != 1 || claims[1].DependsOn[0] != "1" {
		t.Errorf("claims[1].depends_on = %v, want [1]", claims[1].DependsOn)
	}
}

func TestPrintErrorJSON(t *testing.T) {
	// Capture stderr (PrintErrorJSON writes to stderr)
	orig := os.Stderr
	r, w, _ := os.Pipe()
	os.Stderr = w

	PrintErrorJSON("NOT_FOUND", "patent not found: US123")

	w.Close()
	os.Stderr = orig

	var buf bytes.Buffer
	buf.ReadFrom(r)

	var env struct {
		OK    bool `json:"ok"`
		Error struct {
			Type    string `json:"type"`
			Message string `json:"message"`
		} `json:"error"`
	}
	if err := json.Unmarshal(bytes.TrimSpace(buf.Bytes()), &env); err != nil {
		t.Fatalf("PrintErrorJSON output is not valid JSON: %v\noutput: %s", err, buf.String())
	}
	if env.OK {
		t.Error("ok should be false")
	}
	if env.Error.Type != "NOT_FOUND" {
		t.Errorf("error.type = %q, want NOT_FOUND", env.Error.Type)
	}
	if env.Error.Message != "patent not found: US123" {
		t.Errorf("error.message = %q, want %q", env.Error.Message, "patent not found: US123")
	}
}

// ── ApplyDescriptionFormat ────────────────────────────────────────────────────

func descFormatData(sourceNumbered bool) parser.PatentData {
	return parser.PatentData{
		Description: "First para. Second para.",
		DescriptionStructured: []parser.StructuredDescription{
			{Number: "1", Text: "First para."},
			{Number: "12", Text: "Second para."},
		},
		DescriptionSourceNumbered: sourceNumbered,
	}
}

func TestApplyDescriptionFormat(t *testing.T) {
	cases := []struct {
		format         string
		sourceNumbered bool
		want           string
		wantWarning    string
	}{
		{"flat", true, "First para. Second para.", ""},
		{"paragraphs", true, "First para.\nSecond para.", ""},
		{"numbered", true, "[0001] First para.\n[0012] Second para.", ""},
		{"numbered", false, "[P001] First para.\n[P002] Second para.", "DESCRIPTION_NO_SOURCE_NUMBERS"},
	}
	for _, c := range cases {
		data := descFormatData(c.sourceNumbered)
		dm := ToDataMap(data)
		if err := ApplyDescriptionFormat(dm, data, c.format); err != nil {
			t.Fatalf("%s: unexpected error: %v", c.format, err)
		}
		if got, _ := dm.Get("description"); got != c.want {
			t.Errorf("%s (sourceNumbered=%v): description = %q, want %q", c.format, c.sourceNumbered, got, c.want)
		}
		var codes []string
		for _, w := range dm.Warnings() {
			codes = append(codes, w.Code)
		}
		if strings.Join(codes, ",") != c.wantWarning {
			t.Errorf("%s (sourceNumbered=%v): warnings = %v, want %q", c.format, c.sourceNumbered, codes, c.wantWarning)
		}
	}
}

func TestApplyDescriptionFormat_Headings(t *testing.T) {
	data := descFormatData(true)
	data.DescriptionHeadings = map[int][]string{0: {"BACKGROUND"}, 1: {"SUMMARY", "Overview"}}
	for format, want := range map[string]string{
		"numbered":   "## BACKGROUND\n[0001] First para.\n## SUMMARY\n## Overview\n[0012] Second para.",
		"paragraphs": "## BACKGROUND\nFirst para.\n## SUMMARY\n## Overview\nSecond para.",
	} {
		dm := ToDataMap(data)
		if err := ApplyDescriptionFormat(dm, data, format); err != nil {
			t.Fatal(err)
		}
		if got, _ := dm.Get("description"); got != want {
			t.Errorf("%s: description = %q, want %q", format, got, want)
		}
	}
}

func TestApplyDescriptionFormat_NotSegmentedKeepsFlat(t *testing.T) {
	data := parser.PatentData{Description: "Only flat text."}
	dm := ToDataMap(data)
	if err := ApplyDescriptionFormat(dm, data, "numbered"); err != nil {
		t.Fatal(err)
	}
	if got, _ := dm.Get("description"); got != "Only flat text." {
		t.Errorf("description = %q, want flat text kept", got)
	}
	if w := dm.Warnings(); len(w) != 1 || w[0].Code != "DESCRIPTION_NOT_SEGMENTED" {
		t.Errorf("warnings = %+v, want DESCRIPTION_NOT_SEGMENTED", w)
	}
}

func TestApplyDescriptionFormat_Invalid(t *testing.T) {
	data := descFormatData(true)
	if err := ApplyDescriptionFormat(ToDataMap(data), data, "bogus"); err == nil {
		t.Error("expected error for invalid format")
	}
}

// ── MissingFields / IsKnownField ─────────────────────────────────────────────

func TestMissingFields(t *testing.T) {
	data := parser.PatentData{Title: "T", Claims: []string{"1. A device."}}
	dm := ToDataMap(data)
	AddStructuredFields(dm, data)
	got := MissingFields(dm, []string{"title", "claims", "abstract", "description", "cpc_codes", "description_sections"})
	want := "abstract,description,cpc_codes,description_sections"
	if strings.Join(got, ",") != want {
		t.Errorf("MissingFields = %v, want %s", got, want)
	}
}

func TestIsKnownField(t *testing.T) {
	for _, f := range []string{"title", "description", "claims_structured"} {
		if !IsKnownField(f) {
			t.Errorf("IsKnownField(%q) = false, want true", f)
		}
	}
	if IsKnownField("bogus") {
		t.Error("IsKnownField(bogus) = true, want false")
	}
}
