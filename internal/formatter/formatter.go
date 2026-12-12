package formatter

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"

	"github.com/area99/patent-cli/internal/parser"
)

// FieldOrder defines the canonical output order for all fields.
var FieldOrder = []string{
	"publication_number",
	"number_without_kind",
	"application_number",
	"kind_code",
	"country",
	"title",
	"abstract",
	"inventors",
	"assignee",
	"priority_date",
	"filing_date",
	"publication_date",
	"cpc_codes",
	"claims",
	"description",
	"patent_url",
	"backward_citations",
	"backward_citations_family",
	"non_patent_citations",
	"forward_citations",
	"forward_citations_family",
	"similar_documents",
	"family_id",
	"family_applications",
}

var labels = map[string]string{
	"publication_number":        "Publication Number",
	"number_without_kind":       "Number (no kind)",
	"application_number":        "Application Number",
	"kind_code":                 "Kind Code",
	"country":                   "Country",
	"title":                     "Title",
	"abstract":                  "Abstract",
	"inventors":                 "Inventors",
	"assignee":                  "Assignee",
	"priority_date":             "Priority Date",
	"filing_date":               "Filing Date",
	"publication_date":          "Publication Date",
	"cpc_codes":                 "CPC Codes",
	"cpc_structured":            "CPC Codes (Structured)",
	"claims":                    "Claims",
	"claims_structured":         "Claims (Structured)",
	"description":               "Description",
	"description_structured":    "Description (Structured)",
	"description_sections":      "Description (Sections)",
	"events":                    "Events (Timeline)",
	"parent_applications":       "Parent Applications",
	"child_applications":        "Child Applications",
	"priority_claims":           "Priority Claims",
	"patent_url":                "Patent URL",
	"backward_citations":        "Backward Citations",
	"backward_citations_family": "Backward Citations (Family)",
	"non_patent_citations":      "Non-Patent Citations",
	"forward_citations":         "Forward Citations",
	"forward_citations_family":  "Forward Citations (Family)",
	"similar_documents":         "Similar Documents",
	"family_id":                 "Family ID",
	"family_applications":       "Family Applications (Worldwide)",
}

// StructuredFieldNames lists the opt-in structured fields not included in default output.
var StructuredFieldNames = []string{"claims_structured", "description_structured", "description_sections", "events", "parent_applications", "child_applications", "priority_claims", "cpc_structured"}

// Warning represents a data quality issue detected during parsing or formatting.
type Warning struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// DataMap is an ordered map of field name → value (interface{} for JSON compat).
type DataMap struct {
	keys     []string
	values   map[string]interface{}
	warnings []Warning
}

func newDataMap() *DataMap {
	return &DataMap{values: make(map[string]interface{})}
}

func (d *DataMap) set(k string, v interface{}) {
	if _, exists := d.values[k]; !exists {
		d.keys = append(d.keys, k)
	}
	d.values[k] = v
}

func (d *DataMap) get(k string) (interface{}, bool) {
	v, ok := d.values[k]
	return v, ok
}

// Get is the exported version of get, used by cmd/gp-cli.
func (d *DataMap) Get(k string) (interface{}, bool) {
	return d.get(k)
}

// LabelFor returns the human-readable label for a field key.
func LabelFor(k string) string {
	return labelFor(k)
}

func (d *DataMap) MarshalJSON() ([]byte, error) {
	// preserve insertion order
	var sb strings.Builder
	sb.WriteString("{")
	for i, k := range d.keys {
		kb, _ := json.Marshal(k)
		vb, _ := json.Marshal(d.values[k])
		if i > 0 {
			sb.WriteString(",")
		}
		sb.Write(kb)
		sb.WriteString(":")
		sb.Write(vb)
	}
	sb.WriteString("}")
	return []byte(sb.String()), nil
}

// ToDataMap converts PatentData to an ordered DataMap.
func ToDataMap(data parser.PatentData) *DataMap {
	dm := newDataMap()
	dm.set("publication_number", nilIfEmpty(data.PublicationNumber))
	dm.set("number_without_kind", nilIfEmpty(data.NumberWithoutKind))
	dm.set("application_number", nilIfEmpty(data.ApplicationNumber))
	dm.set("kind_code", nilIfEmpty(data.KindCode))
	dm.set("country", nilIfEmpty(data.Country))
	dm.set("title", nilIfEmpty(data.Title))
	dm.set("abstract", nilIfEmpty(data.Abstract))
	dm.set("inventors", strSliceOrNil(data.Inventors))
	dm.set("assignee", nilIfEmpty(data.Assignee))
	dm.set("priority_date", nilIfEmpty(data.PriorityDate))
	dm.set("filing_date", nilIfEmpty(data.FilingDate))
	dm.set("publication_date", nilIfEmpty(data.PublicationDate))
	dm.set("cpc_codes", strSliceOrNil(data.CPCCodes))
	dm.set("claims", strSliceOrNil(data.Claims))
	dm.set("description", nilIfEmpty(data.Description))
	dm.set("patent_url", nilIfEmpty(data.PatentURL))
	dm.set("backward_citations", citationsOrNil(data.BackwardCitations))
	dm.set("backward_citations_family", citationsOrNil(data.BackwardCitationsFamily))
	dm.set("non_patent_citations", nonPatentOrNil(data.NonPatentCitations))
	dm.set("forward_citations", citationsOrNil(data.ForwardCitations))
	dm.set("forward_citations_family", citationsOrNil(data.ForwardCitationsFamily))
	dm.set("similar_documents", similarOrNil(data.SimilarDocuments))
	dm.set("family_id", nilIfEmpty(data.FamilyID))
	dm.set("family_applications", familyOrNil(data.FamilyApplications))
	dm.warnings = append(dm.warnings, emptySectionWarnings(data)...)
	return dm
}

// emptySectionWarnings flags default fields that came out empty although the page has
// the matching section, which points to a parse failure rather than missing data.
func emptySectionWarnings(data parser.PatentData) []Warning {
	checks := []struct {
		field, unit string
		empty       bool
	}{
		{"abstract", "text", data.Abstract == ""},
		{"claims", "claims", len(data.Claims) == 0},
		{"description", "text", data.Description == ""},
		{"backward_citations", "citations", len(data.BackwardCitations)+len(data.BackwardCitationsFamily) == 0},
		{"forward_citations", "citations", len(data.ForwardCitations)+len(data.ForwardCitationsFamily) == 0},
		{"non_patent_citations", "citations", len(data.NonPatentCitations) == 0},
	}
	var warnings []Warning
	for _, c := range checks {
		if c.empty && data.SectionsPresent[c.field] {
			warnings = append(warnings, sectionPresentWarning(c.field, c.field, c.unit))
		}
	}
	return warnings
}

func sectionPresentWarning(field, section, unit string) Warning {
	return Warning{
		Field:   field,
		Code:    "SECTION_PRESENT_BUT_EMPTY",
		Message: fmt.Sprintf("%s: %s section present in the page but 0 %s parsed", field, section, unit),
	}
}

func nilIfEmpty(s string) interface{} {
	if s == "" {
		return nil
	}
	return s
}

func strSliceOrNil(s []string) interface{} {
	if len(s) == 0 {
		return []string{}
	}
	return s
}

func citationsOrNil(s []parser.Citation) interface{} {
	if s == nil {
		return []parser.Citation{}
	}
	return s
}

func nonPatentOrNil(s []parser.NonPatentCitation) interface{} {
	if s == nil {
		return []parser.NonPatentCitation{}
	}
	return s
}

func similarOrNil(s []parser.SimilarDocument) interface{} {
	if s == nil {
		return []parser.SimilarDocument{}
	}
	return s
}

func familyOrNil(s []parser.FamilyApplication) interface{} {
	if s == nil {
		return []parser.FamilyApplication{}
	}
	return s
}

// AddStructuredFields appends the opt-in fields (StructuredFieldNames) to dm.
// Called only when the user explicitly requests these fields via --field / --fields.
// Automatically attaches data quality warnings to dm when detectable issues exist.
func AddStructuredFields(dm *DataMap, data parser.PatentData) {
	if len(data.ClaimsStructured) > 0 {
		dm.set("claims_structured", data.ClaimsStructured)
		for _, w := range claimsStructuredWarnings(data.ClaimsStructured) {
			dm.warnings = append(dm.warnings, w)
		}
	} else {
		dm.set("claims_structured", []parser.StructuredClaim{})
		if data.SectionsPresent["claims"] {
			dm.warnings = append(dm.warnings, sectionPresentWarning("claims_structured", "claims", "claims"))
		}
	}
	if len(data.DescriptionStructured) > 0 {
		dm.set("description_structured", data.DescriptionStructured)
	} else {
		dm.set("description_structured", []parser.StructuredDescription{})
		if data.SectionsPresent["description"] {
			dm.warnings = append(dm.warnings, sectionPresentWarning("description_structured", "description", "paragraphs"))
		}
	}
	if data.DescriptionSections != nil {
		dm.set("description_sections", *data.DescriptionSections)
	} else {
		dm.set("description_sections", parser.DescriptionSections{})
	}
	if len(data.Events) > 0 {
		dm.set("events", data.Events)
	} else {
		dm.set("events", []parser.Event{})
	}
	dm.set("parent_applications", relatedOrEmpty(data.ParentApplications))
	dm.set("child_applications", relatedOrEmpty(data.ChildApplications))
	dm.set("priority_claims", relatedOrEmpty(data.PriorityClaims))
	if len(data.CPCStructured) > 0 {
		dm.set("cpc_structured", data.CPCStructured)
	} else {
		dm.set("cpc_structured", []parser.CPCClassification{})
	}
}

func relatedOrEmpty(s []parser.RelatedApplication) []parser.RelatedApplication {
	if s == nil {
		return []parser.RelatedApplication{}
	}
	return s
}

// DescriptionFormats lists the accepted values for the description output format.
var DescriptionFormats = []string{"flat", "paragraphs", "numbered"}

// ApplyDescriptionFormat rewrites dm's description field from the parsed paragraphs:
//   - flat: unchanged single-line text (default)
//   - paragraphs: one paragraph per line
//   - numbered: one "[0012] text" line per paragraph, using the source ¶ numbers; when the
//     source has none (e.g. translated pages) paragraphs are labelled [P001], [P002], …
//     and a DESCRIPTION_NO_SOURCE_NUMBERS warning is attached
//
// In paragraphs and numbered, each heading printed in the source (e.g. "BACKGROUND OF
// THE INVENTION") becomes a "## heading" line before its first paragraph.
//
// When no paragraphs could be parsed the flat text is kept and a
// DESCRIPTION_NOT_SEGMENTED warning is attached.
func ApplyDescriptionFormat(dm *DataMap, data parser.PatentData, format string) error {
	if err := ValidateDescriptionFormat(format); err != nil {
		return err
	}
	if format == "" || format == "flat" {
		return nil
	}
	if len(data.DescriptionStructured) == 0 {
		if data.Description != "" {
			dm.warnings = append(dm.warnings, Warning{
				Field:   "description",
				Code:    "DESCRIPTION_NOT_SEGMENTED",
				Message: "no description paragraphs could be parsed; description is returned as flat text",
			})
		}
		return nil
	}

	var lines []string
	for i, p := range data.DescriptionStructured {
		for _, h := range data.DescriptionHeadings[i] {
			lines = append(lines, "## "+h)
		}
		switch {
		case format == "paragraphs":
			lines = append(lines, p.Text)
		case data.DescriptionSourceNumbered:
			lines = append(lines, "["+zeroPad(p.Number, 4)+"] "+p.Text)
		default:
			lines = append(lines, fmt.Sprintf("[P%03d] %s", i+1, p.Text))
		}
	}
	if format == "numbered" && !data.DescriptionSourceNumbered {
		dm.warnings = append(dm.warnings, Warning{
			Field:   "description",
			Code:    "DESCRIPTION_NO_SOURCE_NUMBERS",
			Message: "source has no paragraph numbers; paragraphs are labelled sequentially as [P001], [P002], …",
		})
	}
	dm.set("description", strings.Join(lines, "\n"))
	return nil
}

// ValidateDescriptionFormat reports whether format is one of DescriptionFormats
// (the empty string means flat).
func ValidateDescriptionFormat(format string) error {
	if format == "" {
		return nil
	}
	for _, f := range DescriptionFormats {
		if format == f {
			return nil
		}
	}
	return fmt.Errorf("invalid description format %q: use %s", format, strings.Join(DescriptionFormats, ", "))
}

func zeroPad(n string, width int) string {
	if len(n) >= width {
		return n
	}
	return strings.Repeat("0", width-len(n)) + n
}

// claimsStructuredWarnings returns data quality warnings for a set of structured claims.
// Detects: translated-page parse (no type info) and suspiciously short claim texts.
func claimsStructuredWarnings(claims []parser.StructuredClaim) []Warning {
	if len(claims) == 0 {
		return nil
	}
	var warnings []Warning

	hasType := false
	for _, c := range claims {
		if c.Type != "" {
			hasType = true
			break
		}
	}
	if !hasType {
		warnings = append(warnings, Warning{
			Field:   "claims_structured",
			Code:    "TRANSLATED_PAGE_NO_TYPE_INFO",
			Message: "Claim type and dependency data unavailable; the source has no claim-reference markup (machine-translated page or OCR text)",
		})
	}

	var shortNums []string
	for _, c := range claims {
		if len(strings.TrimSpace(c.Text)) < 20 {
			shortNums = append(shortNums, c.Number)
		}
	}
	if len(shortNums) > 0 {
		warnings = append(warnings, Warning{
			Field:   "claims_structured",
			Code:    "SUSPICIOUSLY_SHORT_CLAIM_TEXT",
			Message: fmt.Sprintf("Claim(s) %s have text ≤ 20 chars; likely translation artifacts — verify against source", strings.Join(shortNums, ", ")),
		})
	}

	return warnings
}

// Warnings returns the data quality warnings attached to this DataMap.
func (dm *DataMap) Warnings() []Warning {
	return dm.warnings
}

// SelectFields returns a new DataMap with only the requested fields.
// Warnings are carried over for the selected fields only.
func SelectFields(dm *DataMap, fields []string) *DataMap {
	if len(fields) == 0 {
		return dm
	}
	out := newDataMap()
	for _, f := range fields {
		if v, ok := dm.get(f); ok {
			out.set(f, v)
		}
	}
	for _, w := range dm.warnings {
		if _, ok := out.values[w.Field]; ok {
			out.warnings = append(out.warnings, w)
		}
	}
	return out
}

// Render converts a DataMap to the requested format string.
// For json format, minify controls indentation.
// For tsv format, noHeader omits the header row (useful for loop/pipeline appending).
func Render(dm *DataMap, fmt_ string, minify bool, noHeader bool) string {
	switch fmt_ {
	case "json":
		return renderJSON(dm, minify)
	case "text":
		return renderText(dm)
	case "tsv":
		return renderTSV(dm, noHeader)
	}
	return ""
}

// renderJSON wraps the DataMap in a {ok, results, _warnings?} envelope.
func renderJSON(dm *DataMap, minify bool) string {
	type envelope struct {
		OK       bool            `json:"ok"`
		Results  json.RawMessage `json:"results"`
		Warnings []Warning       `json:"_warnings,omitempty"`
	}
	inner, _ := dm.MarshalJSON()
	env := envelope{OK: true, Results: json.RawMessage(inner), Warnings: dm.warnings}
	var b []byte
	if minify {
		b, _ = json.Marshal(env)
	} else {
		b, _ = json.MarshalIndent(env, "", "  ")
	}
	return string(b)
}

func renderText(dm *DataMap) string {
	maxLabel := 20
	for _, k := range dm.keys {
		if l := len(labelFor(k)); l > maxLabel {
			maxLabel = l
		}
	}

	var lines []string
	// print in FIELD_ORDER first, then any extra keys
	inOrder := make(map[string]bool)
	for _, k := range FieldOrder {
		if _, ok := dm.get(k); ok {
			inOrder[k] = true
			label := labelFor(k)
			v, _ := dm.get(k)
			lines = append(lines, fmt.Sprintf("%-*s : %s", maxLabel, label, serializeValue(v, k)))
		}
	}
	for _, k := range dm.keys {
		if !inOrder[k] {
			label := labelFor(k)
			v, _ := dm.get(k)
			lines = append(lines, fmt.Sprintf("%-*s : %s", maxLabel, label, serializeValue(v, k)))
		}
	}
	return strings.Join(lines, "\n")
}

func renderTSV(dm *DataMap, noHeader bool) string {
	var keys []string
	inOrder := make(map[string]bool)
	for _, k := range FieldOrder {
		if _, ok := dm.get(k); ok {
			keys = append(keys, k)
			inOrder[k] = true
		}
	}
	for _, k := range dm.keys {
		if !inOrder[k] {
			keys = append(keys, k)
		}
	}
	var header, row []string
	for _, k := range keys {
		header = append(header, k)
		v, _ := dm.get(k)
		row = append(row, serializeValue(v, k))
	}
	if noHeader {
		return strings.Join(row, "\t")
	}
	return strings.Join(header, "\t") + "\n" + strings.Join(row, "\t")
}

func labelFor(k string) string {
	if l, ok := labels[k]; ok {
		return l
	}
	return k
}

var citationFields = map[string]bool{
	"backward_citations": true, "backward_citations_family": true,
	"forward_citations": true, "forward_citations_family": true,
}
var nonPatentFields = map[string]bool{"non_patent_citations": true}
var similarFields = map[string]bool{"similar_documents": true}
var familyFields = map[string]bool{"family_applications": true}

func serializeValue(v interface{}, fieldKey string) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val
	case []string:
		return strings.Join(val, "; ")
	case []interface{}:
		var parts []string
		for _, item := range val {
			if m, ok := item.(map[string]interface{}); ok {
				parts = append(parts, serializeMap(m, fieldKey))
			} else {
				parts = append(parts, fmt.Sprintf("%v", item))
			}
		}
		return strings.Join(parts, "; ")
	case []parser.Citation:
		var parts []string
		for _, c := range val {
			parts = append(parts, serializeCitation(c))
		}
		return strings.Join(parts, "; ")
	case []parser.NonPatentCitation:
		var parts []string
		for _, c := range val {
			parts = append(parts, serializeNonPatent(c))
		}
		return strings.Join(parts, "; ")
	case []parser.SimilarDocument:
		var parts []string
		for _, c := range val {
			parts = append(parts, serializeSimilar(c))
		}
		return strings.Join(parts, "; ")
	case []parser.FamilyApplication:
		var parts []string
		for _, c := range val {
			parts = append(parts, serializeFamilyApp(c))
		}
		return strings.Join(parts, "; ")
	case []parser.StructuredClaim:
		var parts []string
		for _, c := range val {
			parts = append(parts, c.Number+". "+c.Text)
		}
		return strings.Join(parts, "; ")
	case []parser.StructuredDescription:
		var parts []string
		for _, p := range val {
			parts = append(parts, "["+p.Number+"] "+p.Text)
		}
		return strings.Join(parts, "; ")
	case parser.DescriptionSections:
		return serializeDescriptionSections(val)
	case []parser.RelatedApplication:
		var parts []string
		for _, a := range val {
			parts = append(parts, serializeRelatedApp(a))
		}
		return strings.Join(parts, "; ")
	case []parser.CPCClassification:
		var parts []string
		for _, c := range val {
			parts = append(parts, serializeCPC(c))
		}
		return strings.Join(parts, "; ")
	case []parser.Event:
		var parts []string
		for _, e := range val {
			parts = append(parts, strings.TrimSpace(e.Date+" "+e.Type+": "+e.Title))
		}
		return strings.Join(parts, "; ")
	}
	return fmt.Sprintf("%v", v)
}

func serializeMap(m map[string]interface{}, fieldKey string) string {
	if citationFields[fieldKey] {
		pub, _ := m["publication_number"].(string)
		marker := ""
		if b, _ := m["cited_by_examiner"].(bool); b {
			marker += "*"
		}
		if b, _ := m["cited_by_third_party"].(bool); b {
			marker += "†"
		}
		if marker != "" {
			pub += marker
		}
		parts := []string{pub}
		priority, _ := m["priority_date"].(string)
		pubDate, _ := m["publication_date"].(string)
		if priority != "" || pubDate != "" {
			parts = append(parts, "("+priority+" / "+pubDate+")")
		}
		if a, _ := m["assignee"].(string); a != "" {
			parts = append(parts, a)
		}
		if t, _ := m["title"].(string); t != "" {
			parts = append(parts, t)
		}
		return strings.Join(parts, " | ")
	}
	b, _ := json.Marshal(m)
	return string(b)
}

func serializeDescriptionSections(ds parser.DescriptionSections) string {
	type namedSection struct {
		tag   string
		paras []parser.StructuredDescription
	}
	sections := []namedSection{
		{"cross-reference", ds.CrossReference},
		{"technical-field", ds.TechnicalField},
		{"background-art", ds.BackgroundArt},
		{"summary-of-invention", ds.SummaryOfInvention},
		{"description-of-drawings", ds.DescriptionOfDrawings},
		{"description-of-embodiments", ds.DescriptionOfEmbodiments},
		{"reference-signs-list", ds.ReferenceSignsList},
		{"other", ds.Other},
	}
	var parts []string
	for _, sec := range sections {
		if len(sec.paras) == 0 {
			continue
		}
		var paraParts []string
		for _, p := range sec.paras {
			paraParts = append(paraParts, "["+p.Number+"] "+p.Text)
		}
		parts = append(parts, sec.tag+": "+strings.Join(paraParts, " "))
	}
	return strings.Join(parts, " | ")
}

// serializeCPC renders "G06Q10/107 [leaf]: Computer-aided management …";
// markers are leaf and first.
func serializeCPC(c parser.CPCClassification) string {
	var marks []string
	if c.Leaf {
		marks = append(marks, "leaf")
	}
	if c.First {
		marks = append(marks, "first")
	}
	s := c.Code
	if len(marks) > 0 {
		s += " [" + strings.Join(marks, ", ") + "]"
	}
	if c.Description != "" {
		s += ": " + c.Description
	}
	return s
}

func serializeCitation(c parser.Citation) string {
	pub := c.PublicationNumber
	marker := ""
	if c.CitedByExaminer {
		marker += "*"
	}
	if c.CitedByThirdParty {
		marker += "†"
	}
	if marker != "" {
		pub += marker
	}
	parts := []string{pub}
	if c.PriorityDate != "" || c.PublicationDate != "" {
		parts = append(parts, "("+c.PriorityDate+" / "+c.PublicationDate+")")
	}
	if c.Assignee != "" {
		parts = append(parts, c.Assignee)
	}
	if c.Title != "" {
		parts = append(parts, c.Title)
	}
	return strings.Join(parts, " | ")
}

func serializeNonPatent(c parser.NonPatentCitation) string {
	marker := ""
	if c.CitedByExaminer {
		marker += "*"
	}
	if c.CitedByThirdParty {
		marker += "†"
	}
	if marker != "" {
		return "[" + marker + "] " + c.Title
	}
	return c.Title
}

func serializeSimilar(c parser.SimilarDocument) string {
	pub := c.PublicationNumber
	if pub == "" {
		pub = c.ScholarID
	}
	parts := []string{pub}
	if c.PublicationDate != "" {
		parts = append(parts, "("+c.PublicationDate+")")
	}
	if c.Title != "" {
		parts = append(parts, c.Title)
	}
	return strings.Join(parts, " | ")
}

func serializeFamilyApp(a parser.FamilyApplication) string {
	var parts []string
	if a.PatentNumber != "" {
		parts = append(parts, a.PatentNumber)
	}
	if a.CountryCode != "" {
		parts = append(parts, a.CountryCode)
	}
	if a.ApplicationNumber != "" {
		parts = append(parts, a.ApplicationNumber)
	}
	if a.FilingDate != "" {
		parts = append(parts, a.FilingDate)
	}
	status := strings.TrimSpace(strings.TrimRight(a.LegalStatusCat+"/"+a.LegalStatus, "/"))
	if status != "/" && status != "" {
		parts = append(parts, status)
	}
	return strings.Join(parts, " | ")
}

// serializeRelatedApp renders "US12/774,700 (Continuation) US8510395B2 2010-05-05".
func serializeRelatedApp(a parser.RelatedApplication) string {
	parts := []string{a.ApplicationNumber}
	if a.RelationType != "" {
		parts = append(parts, "("+a.RelationType+")")
	}
	if a.PublicationNumber != "" {
		parts = append(parts, a.PublicationNumber)
	}
	if a.FilingDate != "" {
		parts = append(parts, a.FilingDate)
	}
	return strings.Join(parts, " ")
}

// FieldToString converts a single field value to its string representation.
func FieldToString(v interface{}) string {
	if v == nil {
		return ""
	}
	switch val := v.(type) {
	case string:
		return val + "\n"
	case []string:
		return strings.Join(val, "\n") + "\n"
	case []parser.Citation:
		b, _ := json.MarshalIndent(val, "", "  ")
		return string(b) + "\n"
	case []parser.NonPatentCitation:
		b, _ := json.MarshalIndent(val, "", "  ")
		return string(b) + "\n"
	case []parser.SimilarDocument:
		b, _ := json.MarshalIndent(val, "", "  ")
		return string(b) + "\n"
	case []parser.FamilyApplication:
		b, _ := json.MarshalIndent(val, "", "  ")
		return string(b) + "\n"
	default:
		b, _ := json.MarshalIndent(val, "", "  ")
		return string(b) + "\n"
	}
}

// PrintField prints a single field value (--field option).
func PrintField(v interface{}) {
	fmt.Print(FieldToString(v))
}

var fmtExt = map[string]string{
	"json": ".json",
	"text": ".txt",
	"tsv":  ".tsv",
}

// SaveToDir writes rendered output to outputDir/<patentNumber><ext>.
// IsKnownField reports whether name is a default or opt-in output field.
func IsKnownField(name string) bool {
	for _, f := range FieldOrder {
		if f == name {
			return true
		}
	}
	for _, f := range StructuredFieldNames {
		if f == name {
			return true
		}
	}
	return false
}

// OutputPath returns the file SaveToDir writes for patentNumber in format fmt_.
func OutputPath(outputDir, fmt_, patentNumber string) string {
	ext := fmtExt[fmt_]
	if ext == "" {
		ext = ".json"
	}
	return filepath.Join(outputDir, patentNumber+ext)
}

// MissingFields returns the fields in required whose value in dm is absent or empty
// (nil, "", or an empty list).
func MissingFields(dm *DataMap, required []string) []string {
	var missing []string
	for _, f := range required {
		v, ok := dm.get(f)
		if !ok || isEmptyValue(v) {
			missing = append(missing, f)
		}
	}
	return missing
}

func isEmptyValue(v interface{}) bool {
	if v == nil {
		return true
	}
	rv := reflect.ValueOf(v)
	switch rv.Kind() {
	case reflect.String, reflect.Slice, reflect.Map:
		return rv.Len() == 0
	case reflect.Ptr, reflect.Interface:
		return rv.IsNil()
	case reflect.Struct:
		return rv.IsZero()
	}
	return false
}

func SaveToDir(dm *DataMap, fmt_, outputDir, patentNumber string) (string, error) {
	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return "", err
	}
	path := OutputPath(outputDir, fmt_, patentNumber)

	content := Render(dm, fmt_, false, false)

	// Use UTF-8 BOM for text/tsv (Excel/Notepad compatibility)
	var data []byte
	if fmt_ == "text" || fmt_ == "tsv" {
		data = append([]byte{0xEF, 0xBB, 0xBF}, []byte(content)...)
	} else {
		data = []byte(content)
	}

	if err := os.WriteFile(path, data, 0644); err != nil {
		return "", err
	}
	return path, nil
}

// PrintErrorJSON writes a structured JSON error envelope to stderr.
func PrintErrorJSON(errType, message string) {
	PrintErrorJSONStatus(errType, message, "")
}

// PrintErrorJSONStatus is PrintErrorJSON with a top-level "status" field
// (omitted when empty), used by search to tell "blocked" from "error".
func PrintErrorJSONStatus(errType, message, status string) {
	type errInfo struct {
		Type    string `json:"type"`
		Message string `json:"message"`
	}
	type envelope struct {
		OK     bool    `json:"ok"`
		Status string  `json:"status,omitempty"`
		Error  errInfo `json:"error"`
	}
	b, _ := json.MarshalIndent(envelope{
		OK:     false,
		Status: status,
		Error:  errInfo{Type: errType, Message: message},
	}, "", "  ")
	fmt.Fprintln(os.Stderr, string(b))
}
