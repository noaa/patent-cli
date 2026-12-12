//go:build integration

// Integration tests — hit live Google Patents.
// Run with: go test -tags integration ./tests/integration/ -v -timeout 300s
package integration

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var binaryPath string

func TestMain(m *testing.M) {
	wd, err := os.Getwd()
	if err != nil {
		panic(err)
	}
	repoRoot := filepath.Join(wd, "..", "..")

	tmp, err := os.MkdirTemp("", "gp-cli-inttest-*")
	if err != nil {
		panic(err)
	}
	binaryPath = filepath.Join(tmp, "gp-cli")

	cmd := exec.Command("go", "build", "-o", binaryPath, "./cmd/gp-cli/")
	cmd.Dir = repoRoot
	if out, err := cmd.CombinedOutput(); err != nil {
		panic("build failed: " + string(out))
	}

	code := m.Run()
	os.RemoveAll(tmp)
	os.Exit(code)
}

// runCLI executes the binary and returns (stdout, exit code).
func runCLI(t *testing.T, args ...string) ([]byte, int) {
	t.Helper()
	cmd := exec.Command(binaryPath, args...)
	out, err := cmd.Output()
	if err != nil {
		if exitErr, ok := err.(*exec.ExitError); ok {
			return out, exitErr.ExitCode()
		}
		t.Fatalf("exec error: %v", err)
	}
	return out, 0
}

// runCLIStderr executes the binary and returns (stderr, exit code).
// Use for commands expected to fail — error JSON is written to stderr.
func runCLIStderr(t *testing.T, args ...string) ([]byte, int) {
	t.Helper()
	cmd := exec.Command(binaryPath, args...)
	_, err := cmd.Output()
	if exitErr, ok := err.(*exec.ExitError); ok {
		return exitErr.Stderr, exitErr.ExitCode()
	}
	if err != nil {
		t.Fatalf("exec error: %v", err)
	}
	// Command succeeded (exit 0) — no stderr error JSON.
	return nil, 0
}

// patentResult is the top-level JSON envelope for a successful lookup.
type patentResult struct {
	OK      bool `json:"ok"`
	Results struct {
		PublicationNumber string `json:"publication_number"`
		Title             string `json:"title"`
		Country           string `json:"country"`
		Assignee          string `json:"assignee"`
	} `json:"results"`
}

// patentError is the top-level JSON envelope for an error response.
type patentError struct {
	OK    bool `json:"ok"`
	Error struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	} `json:"error"`
}

// TestLookup_ByCountry tests one patent per country from the US8725880B2 family.
func TestLookup_ByCountry(t *testing.T) {
	cases := []struct {
		country string
		patent  string
	}{
		{"US", "US8725880B2"},
		{"EP", "EP2556640B1"},
		{"KR", "KR101436225B1"},
		{"JP", "JP5596849B2"},
		{"CN", "CN102859962B"},
		{"GB", "GB2495814B"},
		{"DE", "DE112010005457B4"},
		{"AU", "AU2010350744B2"},
		{"BR", "BR112012025382B1"},
		{"MX", "MX2012011620A"},
		{"TW", "TWI551112B"},
		{"WO", "WO2011126505A1"},
	}

	for _, tc := range cases {
		tc := tc
		t.Run(tc.country+"/"+tc.patent, func(t *testing.T) {
			out, code := runCLI(t, "lookup", tc.patent, "--format", "json", "--quiet")

			if code != 0 {
				t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
			}

			var result patentResult
			if err := json.Unmarshal(out, &result); err != nil {
				t.Fatalf("stdout is not valid JSON: %v\nstdout: %s", err, out)
			}
			if !result.OK {
				t.Errorf("ok = false, want true")
			}
			if result.Results.Title == "" {
				t.Errorf("results.title is empty")
			}
		})
	}
}

// TestLookup_NotFound checks structured error and exit code 4 for unknown patents.
// Error JSON is written to stderr; use runCLIStderr to capture it.
func TestLookup_NotFound(t *testing.T) {
	errOut, code := runCLIStderr(t, "lookup", "US0000000X9")

	if code != 4 {
		t.Errorf("exit code = %d, want 4 (NOT_FOUND)", code)
	}

	var result patentError
	if err := json.Unmarshal(errOut, &result); err != nil {
		t.Fatalf("stderr is not valid JSON: %v\nstderr: %s", err, errOut)
	}
	if result.OK {
		t.Error("ok should be false for not-found")
	}
	if result.Error.Type != "NOT_FOUND" {
		t.Errorf("error.type = %q, want NOT_FOUND", result.Error.Type)
	}
}

// TestLookup_Minify checks that --minify produces single-line JSON.
func TestLookup_Minify(t *testing.T) {
	out, code := runCLI(t, "lookup", "US8725880B2", "--format", "json", "--minify", "--quiet")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}

	lines := 0
	for _, b := range out {
		if b == '\n' {
			lines++
		}
	}
	if lines > 1 {
		t.Errorf("--minify output has %d newlines, want ≤1", lines)
	}
	if !json.Valid(out) {
		t.Error("--minify output is not valid JSON")
	}
}

// TestLookup_Language checks that --language en translates non-English patents.
func TestLookup_Language(t *testing.T) {
	// KR101436225B1 is in Korean; --language en should return an English title.
	out, code := runCLI(t, "lookup", "KR101436225B1", "--language", "en", "--format", "json", "--quiet")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}

	var result patentResult
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("stdout is not valid JSON: %v\nstdout: %s", err, out)
	}
	if !result.OK {
		t.Error("ok = false, want true")
	}
	if result.Results.Title == "" {
		t.Error("results.title is empty for translated patent")
	}
	// The translated title should be in Latin script, not Korean Hangul.
	for _, r := range result.Results.Title {
		if r >= 0xAC00 && r <= 0xD7A3 {
			t.Errorf("title contains Korean characters after --language en: %q", result.Results.Title)
			break
		}
	}
}

// TestLookup_ClaimsStructured checks that --fields claims_structured returns
// structured claim objects with number, type, and text for a US patent.
func TestLookup_ClaimsStructured(t *testing.T) {
	out, code := runCLI(t, "lookup", "US8725880B2", "--fields", "claims_structured", "--format", "json", "--quiet")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}

	var result struct {
		OK      bool `json:"ok"`
		Results struct {
			ClaimsStructured []struct {
				Number    string   `json:"number"`
				Type      string   `json:"type"`
				DependsOn []string `json:"depends_on"`
				Text      string   `json:"text"`
			} `json:"claims_structured"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	if !result.OK {
		t.Error("ok = false, want true")
	}
	claims := result.Results.ClaimsStructured
	if len(claims) == 0 {
		t.Fatal("claims_structured is empty; expected at least one claim")
	}
	// US patent should have type info.
	hasType := false
	for _, c := range claims {
		if c.Type == "independent" || c.Type == "dependent" {
			hasType = true
			break
		}
	}
	if !hasType {
		t.Error("US patent claims_structured should have at least one claim with type set")
	}
	// All claims should have non-empty text.
	for _, c := range claims {
		if c.Text == "" {
			t.Errorf("claim %s has empty text", c.Number)
		}
	}
}

// TestLookup_DescriptionStructured checks that --fields description_structured
// returns numbered description paragraphs for a US patent.
func TestLookup_DescriptionStructured(t *testing.T) {
	out, code := runCLI(t, "lookup", "US8725880B2", "--fields", "description_structured", "--format", "json", "--quiet")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}

	var result struct {
		OK      bool `json:"ok"`
		Results struct {
			DescriptionStructured []struct {
				Number string `json:"number"`
				ID     string `json:"id"`
				Text   string `json:"text"`
			} `json:"description_structured"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	if !result.OK {
		t.Error("ok = false, want true")
	}
	descs := result.Results.DescriptionStructured
	if len(descs) == 0 {
		t.Fatal("description_structured is empty; expected at least one paragraph")
	}
	for _, d := range descs {
		if d.Number == "" {
			t.Error("description paragraph has empty number")
		}
		if d.Text == "" {
			t.Errorf("description paragraph %s has empty text", d.Number)
		}
	}
}

// TestLookup_DescriptionStructured_USPublication checks US pre-grant publications (A1),
// whose paragraphs use div.description-line: numbers come from num (the printed ¶
// number), and --description-format numbered emits "[0012] text" lines.
func TestLookup_DescriptionStructured_USPublication(t *testing.T) {
	out, code := runCLI(t, "lookup", "US20090152362A1", "--fields", "description,description_structured",
		"--description-format", "numbered", "--format", "json", "--quiet")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}

	var result struct {
		Results struct {
			Description           string     `json:"description"`
			DescriptionStructured []descPara `json:"description_structured"`
		} `json:"results"`
		Warnings []struct {
			Code string `json:"code"`
		} `json:"_warnings"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	descs := result.Results.DescriptionStructured
	if len(descs) < 60 {
		t.Fatalf("description_structured has %d paragraphs, want ~69", len(descs))
	}
	var p12 string
	for _, p := range descs {
		if strings.Contains(p.Text, "[00") {
			t.Errorf("paragraph %s still contains a [00xx] marker: %q", p.Number, p.Text)
		}
		if p.Number == "12" {
			p12 = p.Text
		}
	}
	if !strings.HasPrefix(p12, "One solution (used for example by Smart Packaging Solutions") {
		t.Errorf("¶12 = %q, want the 'One solution …' paragraph (num, not id, numbering)", p12)
	}
	if !strings.Contains(result.Results.Description, "\n[0012] One solution") {
		t.Error("numbered description lacks a '[0012] One solution' line")
	}
	if !strings.HasPrefix(result.Results.Description, "## FIELD OF THE INVENTION\n[0001] ") {
		t.Errorf("numbered description should open with the source heading, got %.60q", result.Results.Description)
	}
	if len(result.Warnings) != 0 {
		t.Errorf("_warnings = %+v, want none for a source-numbered publication", result.Warnings)
	}
}

// descriptionSectionsResult mirrors the description_sections JSON shape, keyed by
// the original KIPO XML tag names.
type descriptionSectionsResult struct {
	CrossReference           []descPara `json:"cross-reference"`
	TechnicalField           []descPara `json:"technical-field"`
	BackgroundArt            []descPara `json:"background-art"`
	SummaryOfInvention       []descPara `json:"summary-of-invention"`
	DescriptionOfDrawings    []descPara `json:"description-of-drawings"`
	DescriptionOfEmbodiments []descPara `json:"description-of-embodiments"`
	ReferenceSignsList       []descPara `json:"reference-signs-list"`
	Other                    []descPara `json:"other"`
}

type descPara struct {
	Number string `json:"number"`
	ID     string `json:"id"`
	Text   string `json:"text"`
}

// TestLookup_DescriptionSections_KR checks that --fields description_sections
// groups a native (Korean-language) KR patent's description into KIPO sections.
func TestLookup_DescriptionSections_KR(t *testing.T) {
	out, code := runCLI(t, "lookup", "KR101436225B1", "--fields", "description_sections", "--format", "json", "--quiet")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}

	var result struct {
		OK      bool `json:"ok"`
		Results struct {
			DescriptionSections descriptionSectionsResult `json:"description_sections"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	if !result.OK {
		t.Error("ok = false, want true")
	}
	sec := result.Results.DescriptionSections
	if len(sec.TechnicalField) == 0 {
		t.Error("technical-field is empty; expected at least one paragraph")
	}
	if len(sec.BackgroundArt) == 0 {
		t.Error("background-art is empty; expected at least one paragraph")
	}
	if len(sec.SummaryOfInvention) == 0 {
		t.Error("summary-of-invention is empty; expected at least one paragraph")
	}
	for _, p := range sec.TechnicalField {
		if p.Text == "" {
			t.Errorf("technical-field paragraph %s has empty text", p.Number)
		}
	}
}

// TestLookup_DescriptionSections_Translated checks that description_sections still
// groups paragraphs by KIPO section when the KR patent is fetched via --language en,
// and that the paragraph text is the English translation, not the Korean original.
func TestLookup_DescriptionSections_Translated(t *testing.T) {
	out, code := runCLI(t, "lookup", "KR101436225B1", "--language", "en", "--fields", "description_sections", "--format", "json", "--quiet")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}

	var result struct {
		OK      bool `json:"ok"`
		Results struct {
			DescriptionSections descriptionSectionsResult `json:"description_sections"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	if !result.OK {
		t.Error("ok = false, want true")
	}
	sec := result.Results.DescriptionSections
	if len(sec.TechnicalField) == 0 {
		t.Fatal("technical-field is empty; expected at least one paragraph")
	}
	for _, p := range sec.TechnicalField {
		if p.Text == "" {
			t.Errorf("technical-field paragraph %s has empty text", p.Number)
		}
		for _, r := range p.Text {
			if r >= '가' && r <= '힣' {
				t.Errorf("technical-field paragraph %s contains Korean text (should be English translation): %q", p.Number, p.Text)
				break
			}
		}
	}
}

// TestLookup_DescriptionSections_US checks that a US publication is split into sections
// at its <heading> elements (FIELD OF THE INVENTION, STATE OF THE ART, SUMMARY …,
// BRIEF DESCRIPTION OF THE DRAWINGS, DETAILED DESCRIPTION, LIST OF NUMERICAL REFERENCES).
func TestLookup_DescriptionSections_US(t *testing.T) {
	out, code := runCLI(t, "lookup", "US20090152362A1", "--fields", "description_sections", "--format", "json", "--quiet")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}
	var result struct {
		Results struct {
			DescriptionSections descriptionSectionsResult `json:"description_sections"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	sec := result.Results.DescriptionSections
	if len(sec.TechnicalField) != 1 || sec.TechnicalField[0].Number != "1" {
		t.Errorf("technical-field = %+v, want only ¶1", sec.TechnicalField)
	}
	if len(sec.BackgroundArt) < 10 || sec.BackgroundArt[0].Number != "2" {
		t.Errorf("background-art has %d paragraphs, want ~19 starting at ¶2", len(sec.BackgroundArt))
	}
	for name, paras := range map[string][]descPara{
		"summary-of-invention":       sec.SummaryOfInvention,
		"description-of-drawings":    sec.DescriptionOfDrawings,
		"description-of-embodiments": sec.DescriptionOfEmbodiments,
		"reference-signs-list":       sec.ReferenceSignsList,
	} {
		if len(paras) == 0 {
			t.Errorf("%s is empty", name)
		}
	}
	if len(sec.Other) != 0 {
		t.Errorf("other = %+v, want none (the page opens with a heading)", sec.Other)
	}
}

// TestLookup_StructuredFields_NotInDefaultOutput checks that claims_structured
// is absent when not explicitly requested.
func TestLookup_StructuredFields_NotInDefaultOutput(t *testing.T) {
	out, code := runCLI(t, "lookup", "US8725880B2", "--format", "json", "--quiet")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}

	var result struct {
		Results map[string]json.RawMessage `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	if _, ok := result.Results["claims_structured"]; ok {
		t.Error("claims_structured should not appear in default output")
	}
	if _, ok := result.Results["description_structured"]; ok {
		t.Error("description_structured should not appear in default output")
	}
	if _, ok := result.Results["description_sections"]; ok {
		t.Error("description_sections should not appear in default output")
	}
	for _, k := range []string{"events", "parent_applications", "child_applications", "priority_claims"} {
		if _, ok := result.Results[k]; ok {
			t.Errorf("%s should not appear in default output", k)
		}
	}
	if _, ok := result.Results["priority_date"]; !ok {
		t.Error("priority_date should appear in default output")
	}
}

// TestLookup_PriorityDate checks a continuation patent: priority_date must be the
// earliest date in the chain (provisional 60/748,988, 2005-12-09), not the filing
// date, and the opt-in events timeline must mark the current legal status. The opt-in
// continuation fields give the direct parent/child and the whole priority chain.
func TestLookup_PriorityDate(t *testing.T) {
	out, code := runCLI(t, "lookup", "US9584453B2", "--fields",
		"priority_date,filing_date,events,parent_applications,child_applications,priority_claims", "--quiet")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}
	var result struct {
		Results struct {
			PriorityDate string `json:"priority_date"`
			FilingDate   string `json:"filing_date"`
			Events       []struct {
				Date    string `json:"date"`
				Type    string `json:"type"`
				Title   string `json:"title"`
				Current bool   `json:"current"`
			} `json:"events"`
			ParentApplications []relatedApp `json:"parent_applications"`
			ChildApplications  []relatedApp `json:"child_applications"`
			PriorityClaims     []relatedApp `json:"priority_claims"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	r := result.Results
	if want := (relatedApp{"US12/774,700", "Continuation", "US8510395B2"}); len(r.ParentApplications) != 1 || r.ParentApplications[0] != want {
		t.Errorf("parent_applications = %+v, want [%+v]", r.ParentApplications, want)
	}
	if want := (relatedApp{"US15/369,112", "Continuation", "US10536412B2"}); len(r.ChildApplications) != 1 || r.ChildApplications[0] != want {
		t.Errorf("child_applications = %+v, want [%+v]", r.ChildApplications, want)
	}
	var chain []string
	for _, a := range r.PriorityClaims {
		chain = append(chain, a.ApplicationNumber)
	}
	if want := "US74898805P,US11/637,316,US12/774,700"; strings.Join(chain, ",") != want {
		t.Errorf("priority_claims = %v, want %s", chain, want)
	}
	if r.PriorityDate != "2005-12-09" {
		t.Errorf("priority_date = %q, want 2005-12-09", r.PriorityDate)
	}
	if r.FilingDate != "2013-07-12" {
		t.Errorf("filing_date = %q, want 2013-07-12", r.FilingDate)
	}
	current := 0
	for _, e := range r.Events {
		if e.Type == "" || e.Title == "" {
			t.Errorf("event missing type/title: %+v", e)
		}
		if e.Current {
			current++
		}
	}
	if len(r.Events) == 0 || current != 1 {
		t.Errorf("got %d events with %d current, want >0 events and exactly 1 current", len(r.Events), current)
	}
}

type relatedApp struct {
	ApplicationNumber string `json:"application_number"`
	RelationType      string `json:"relation_type"`
	PublicationNumber string `json:"publication_number"`
}

// TestLookup_FieldFilter checks that --fields limits output keys.
func TestLookup_FieldFilter(t *testing.T) {
	out, code := runCLI(t, "lookup", "US8725880B2", "--fields", "title,assignee", "--quiet")

	if code != 0 {
		t.Fatalf("exit code = %d, want 0", code)
	}

	var result struct {
		OK      bool                   `json:"ok"`
		Results map[string]interface{} `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v", err)
	}
	if _, ok := result.Results["title"]; !ok {
		t.Error("results should contain 'title'")
	}
	if _, ok := result.Results["assignee"]; !ok {
		t.Error("results should contain 'assignee'")
	}
	if _, ok := result.Results["filing_date"]; ok {
		t.Error("results should not contain 'filing_date' when not requested")
	}
}

// TestLookup_SkipExistingAndRequire saves a patent with --require satisfied, then
// reruns with --skip-existing and checks that no request is made (no delay, and the
// file is left untouched).
func TestLookup_SkipExistingAndRequire(t *testing.T) {
	dir := t.TempDir()
	_, code := runCLI(t, "lookup", "US8725880B2", "--fields", "title", "--require", "title,claims",
		"--output-dir", dir, "--quiet")
	if code != 0 {
		t.Fatalf("first run exit code = %d, want 0", code)
	}
	dest := filepath.Join(dir, "US8725880B2.json")
	before, err := os.Stat(dest)
	if err != nil {
		t.Fatalf("output file not written: %v", err)
	}

	start := time.Now()
	_, code = runCLI(t, "lookup", "US8725880B2", "--fields", "title", "--output-dir", dir,
		"--skip-existing", "--quiet")
	if code != 0 {
		t.Fatalf("skip-existing run exit code = %d, want 0", code)
	}
	if elapsed := time.Since(start); elapsed > time.Second {
		t.Errorf("skip-existing run took %v; expected no request or delay", elapsed)
	}
	after, _ := os.Stat(dest)
	if !after.ModTime().Equal(before.ModTime()) {
		t.Error("existing output file was rewritten despite --skip-existing")
	}
}

// TestLookup_RequireMissing checks that an empty required field fails the patent:
// exit 1, MISSING_FIELDS on stderr, and no output file.
func TestLookup_RequireMissing(t *testing.T) {
	dir := t.TempDir()
	// This 2015 grant cites no non-patent literature; its citation list is fixed.
	errOut, code := runCLIStderr(t, "lookup", "US9152180B2", "--fields", "title",
		"--require", "title,non_patent_citations", "--output-dir", dir, "--quiet")
	if code != 1 {
		t.Fatalf("exit code = %d, want 1\nstderr: %s", code, errOut)
	}
	if !strings.Contains(string(errOut), "MISSING_FIELDS") || !strings.Contains(string(errOut), "non_patent_citations") {
		t.Errorf("stderr lacks MISSING_FIELDS for non_patent_citations: %s", errOut)
	}
	if _, err := os.Stat(filepath.Join(dir, "US9152180B2.json")); err == nil {
		t.Error("output file written despite a missing required field")
	}
}

// TestLookup_FamilyID checks family_id and the normalized application numbers: the
// patent's own application_number must appear among family_applications.
func TestLookup_FamilyID(t *testing.T) {
	out, code := runCLI(t, "lookup", "US9584453B2", "--fields", "application_number,family_id,family_applications", "--quiet")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}
	var result struct {
		Results struct {
			ApplicationNumber  string `json:"application_number"`
			FamilyID           string `json:"family_id"`
			FamilyApplications []struct {
				ApplicationNumber           string `json:"application_number"`
				ApplicationNumberNormalized string `json:"application_number_normalized"`
			} `json:"family_applications"`
		} `json:"results"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	r := result.Results
	if r.FamilyID != "38442005" {
		t.Errorf("family_id = %q, want 38442005", r.FamilyID)
	}
	found := false
	for _, a := range r.FamilyApplications {
		if a.ApplicationNumberNormalized == r.ApplicationNumber {
			found = true
		}
		if a.ApplicationNumber != "" && a.ApplicationNumberNormalized == "" {
			t.Errorf("no normalized form for %q", a.ApplicationNumber)
		}
	}
	if r.ApplicationNumber != "US13941354" || !found {
		t.Errorf("application_number = %q (want US13941354) found among family_applications = %v", r.ApplicationNumber, found)
	}
}

// TestLookup_WOClaimsOCR checks a WIPO OCR page, whose claims are bare <claim num>
// elements inside div.claims (they used to parse as empty).
func TestLookup_WOClaimsOCR(t *testing.T) {
	out, code := runCLI(t, "lookup", "WO2011126505A1", "--fields", "claims", "--quiet")
	if code != 0 {
		t.Fatalf("exit code = %d, want 0\nstdout: %s", code, out)
	}
	var result struct {
		Results struct {
			Claims []string `json:"claims"`
		} `json:"results"`
		Warnings []struct {
			Code string `json:"code"`
		} `json:"_warnings"`
	}
	if err := json.Unmarshal(out, &result); err != nil {
		t.Fatalf("invalid JSON: %v\nstdout: %s", err, out)
	}
	if len(result.Results.Claims) < 20 || !strings.HasPrefix(result.Results.Claims[0], "1. ") {
		t.Errorf("got %d claims (first %.40q), want 24 starting with \"1. \"", len(result.Results.Claims), result.Results.Claims)
	}
	if len(result.Warnings) != 0 {
		t.Errorf("unexpected _warnings: %+v", result.Warnings)
	}
}

// TestLookup_InvalidOptions checks option validation that happens before any request,
// including the removed --delay and --timeout flags (delay is config-only now).
func TestLookup_InvalidOptions(t *testing.T) {
	for _, args := range [][]string{
		{"lookup", "US8725880B2", "--delay", "2000"},
		{"lookup", "US8725880B2", "--require", "bogus"},
		{"lookup", "US8725880B2", "--skip-existing"},
		{"lookup", "US8725880B2", "--timeout", "10"},
	} {
		start := time.Now()
		_, code := runCLIStderr(t, args...)
		if code != 1 {
			t.Errorf("%v: exit code = %d, want 1", args, code)
		}
		if elapsed := time.Since(start); elapsed > time.Second {
			t.Errorf("%v: took %v; expected to fail before any request", args, elapsed)
		}
	}
}
