package parser

import (
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/PuerkitoBio/goquery"
)

// Citation represents a patent citation entry.
type Citation struct {
	PublicationNumber string `json:"publication_number"`
	PriorityDate      string `json:"priority_date,omitempty"`
	PublicationDate   string `json:"publication_date,omitempty"`
	Assignee          string `json:"assignee,omitempty"`
	Title             string `json:"title,omitempty"`
	CitedByExaminer   bool   `json:"cited_by_examiner"`
	CitedByThirdParty bool   `json:"cited_by_third_party"`
}

// NonPatentCitation represents a non-patent literature citation.
type NonPatentCitation struct {
	Title             string `json:"title"`
	CitedByExaminer   bool   `json:"cited_by_examiner"`
	CitedByThirdParty bool   `json:"cited_by_third_party"`
}

// SimilarDocument represents a similar document entry. Rank is the 1-based
// position in the page's "Similar Documents" table, which Google orders by
// similarity (it gives no score). IsPatent is false for Google Scholar entries.
type SimilarDocument struct {
	Rank              int    `json:"rank"`
	IsPatent          bool   `json:"is_patent"`
	PublicationNumber string `json:"publication_number,omitempty"`
	PublicationDate   string `json:"publication_date,omitempty"`
	Title             string `json:"title,omitempty"`
	ScholarID         string `json:"scholar_id,omitempty"`
	Authors           string `json:"authors,omitempty"`
}

// FamilyApplication represents a family application entry.
// ApplicationNumberNormalized uses the same form as PatentData.ApplicationNumber
// ("US12/127,343" → "US12127343", "EP16720012.0A" → "EP167200120"), so it can be
// compared with other patents' application_number.
type FamilyApplication struct {
	FilingDate                  string `json:"filing_date,omitempty"`
	CountryCode                 string `json:"country_code,omitempty"`
	ApplicationNumber           string `json:"application_number,omitempty"`
	ApplicationNumberNormalized string `json:"application_number_normalized,omitempty"`
	PatentNumber                string `json:"patent_number,omitempty"`
	LegalStatusCat              string `json:"legal_status_cat,omitempty"`
	LegalStatus                 string `json:"legal_status,omitempty"`
}

// RelatedApplication is one row of the application-level tables in
// section[itemprop=application]: "Related Parent Applications" (parentApps),
// "Related Child Applications" (childApps) and "Applications Claiming Priority"
// (appsClaimingPriority). Values are the Google Patents table as printed, not
// corrected. RelationType ("Continuation", "Continuation-In-Part", "Division",
// "Division-Into", "A-371-Of-International") is set for parent/child rows only;
// PublicationNumber and Title are empty for applications without a publication
// (e.g. provisionals). ApplicationNumberNormalized uses the application_number form.
type RelatedApplication struct {
	ApplicationNumber           string `json:"application_number"`
	ApplicationNumberNormalized string `json:"application_number_normalized,omitempty"`
	RelationType                string `json:"relation_type,omitempty"`
	PublicationNumber           string `json:"publication_number,omitempty"`
	PriorityDate                string `json:"priority_date,omitempty"`
	FilingDate                  string `json:"filing_date,omitempty"`
	Title                       string `json:"title,omitempty"`
}

// Event is one entry of the Google Patents timeline (itemprop="events"): priority
// claims, filing, publications, grant, reassignments, legal status, expiration.
// Date is empty for undated entries such as the current legal status; Current marks
// that entry. PublicationNumber is set for events tied to a publication.
type Event struct {
	Date              string `json:"date,omitempty"`
	Type              string `json:"type"`
	Title             string `json:"title"`
	PublicationNumber string `json:"publication_number,omitempty"`
	Current           bool   `json:"current,omitempty"`
}

// StructuredClaim holds a single parsed claim with its number and text.
// Type is "independent" or "dependent" when detectable from HTML claim-ref tags (US/EP);
// omitted for translated pages where markup is unavailable.
type StructuredClaim struct {
	Number    string   `json:"number"`
	Type      string   `json:"type,omitempty"`
	DependsOn []string `json:"depends_on,omitempty"`
	Text      string   `json:"text"`
}

// StructuredDescription holds a single description paragraph with its number, id, and text.
type StructuredDescription struct {
	Number string `json:"number"`
	ID     string `json:"id,omitempty"`
	Text   string `json:"text"`
}

// DescriptionSections groups description paragraphs by specification section. KR pages
// use the KIPO section tags (<technical-field>, <background-art>, ...); other pages are
// split at their <heading> elements. CrossReference and Other only occur for the latter:
// Other holds the paragraphs before the first recognised heading. Fields for sections
// absent from the source page are omitted.
type DescriptionSections struct {
	CrossReference           []StructuredDescription `json:"cross-reference,omitempty"`
	TechnicalField           []StructuredDescription `json:"technical-field,omitempty"`
	BackgroundArt            []StructuredDescription `json:"background-art,omitempty"`
	SummaryOfInvention       []StructuredDescription `json:"summary-of-invention,omitempty"`
	DescriptionOfDrawings    []StructuredDescription `json:"description-of-drawings,omitempty"`
	DescriptionOfEmbodiments []StructuredDescription `json:"description-of-embodiments,omitempty"`
	ReferenceSignsList       []StructuredDescription `json:"reference-signs-list,omitempty"`
	Other                    []StructuredDescription `json:"other,omitempty"`
}

// CPCClassification is one CPC code of the page's classification list with the
// description Google prints next to it (the code's own scheme title, empty for
// some old codes). Leaf marks the codes assigned to the patent (the last code
// of a hierarchy chain; the other complete codes are their parent groups);
// First marks Google's FirstCode (the first-listed CPC).
type CPCClassification struct {
	Code        string `json:"code"`
	Description string `json:"description"`
	Leaf        bool   `json:"leaf,omitempty"`
	First       bool   `json:"first,omitempty"`
}

// PatentData holds all parsed fields for a patent.
type PatentData struct {
	PublicationNumber       string                  `json:"publication_number"`
	NumberWithoutKind       string                  `json:"number_without_kind"`
	ApplicationNumber       string                  `json:"application_number"`
	KindCode                string                  `json:"kind_code"`
	Country                 string                  `json:"country"`
	Title                   string                  `json:"title"`
	Abstract                string                  `json:"abstract"`
	Inventors               []string                `json:"inventors"`
	Assignee                string                  `json:"assignee"`
	PriorityDate            string                  `json:"priority_date"`
	FilingDate              string                  `json:"filing_date"`
	PublicationDate         string                  `json:"publication_date"`
	CPCCodes                []string                `json:"cpc_codes"`
	CPCStructured           []CPCClassification     `json:"cpc_structured,omitempty"`
	Claims                  []string                `json:"claims"`
	Description             string                  `json:"description"`
	PDFURL                  string                  `json:"pdf_url"`
	PatentURL               string                  `json:"patent_url"`
	BackwardCitations       []Citation              `json:"backward_citations"`
	BackwardCitationsFamily []Citation              `json:"backward_citations_family"`
	NonPatentCitations      []NonPatentCitation     `json:"non_patent_citations"`
	ForwardCitations        []Citation              `json:"forward_citations"`
	ForwardCitationsFamily  []Citation              `json:"forward_citations_family"`
	SimilarDocuments        []SimilarDocument       `json:"similar_documents"`
	FamilyID                string                  `json:"family_id"`
	FamilyApplications      []FamilyApplication     `json:"family_applications"`
	ClaimsStructured        []StructuredClaim       `json:"claims_structured,omitempty"`
	DescriptionStructured   []StructuredDescription `json:"description_structured,omitempty"`
	DescriptionSections     *DescriptionSections    `json:"description_sections,omitempty"`
	Events                  []Event                 `json:"events,omitempty"`
	ParentApplications      []RelatedApplication    `json:"parent_applications,omitempty"`
	ChildApplications       []RelatedApplication    `json:"child_applications,omitempty"`
	PriorityClaims          []RelatedApplication    `json:"priority_claims,omitempty"`
	// DescriptionSourceNumbered reports whether DescriptionStructured numbers come from
	// the source document's paragraph numbers (true) or are sequential fallbacks (false).
	DescriptionSourceNumbered bool `json:"-"`
	// SectionsPresent records which page sections exist in the HTML, keyed by output
	// field name (abstract, claims, description, backward_citations,
	// forward_citations, non_patent_citations). An empty field whose section is present
	// points to a parse failure rather than missing data.
	SectionsPresent map[string]bool `json:"-"`
	// DescriptionHeadings maps an index into DescriptionStructured to the <heading> texts
	// (e.g. "BACKGROUND OF THE INVENTION") printed right before that paragraph.
	DescriptionHeadings map[int][]string `json:"-"`
	// FamilyPublications lists the "Also Published As" publication numbers
	// (tr[itemprop=docdbFamily]): other publications of the same family, all kinds.
	FamilyPublications []string `json:"-"`
}

var (
	canonicalRE = regexp.MustCompile(
		`(?i)<link\s[^>]*rel="canonical"\s[^>]*href="https://patents\.google\.com/patent/([^/]+)/`)
	metaAppRE = regexp.MustCompile(
		`(?i)<meta\s[^>]*name="citation_patent_application_number"\s[^>]*content="([^"]+)"`)
	pubNumRE     = regexp.MustCompile(`^([A-Z]{2})(\d+)([A-Z]\d?)?$`)
	claimSpaceRE = regexp.MustCompile(`(\d+)\s+\.\s+`)
	multiSpaceRE = regexp.MustCompile(`\s{2,}`)
	cpcFullRE    = regexp.MustCompile(`^[A-H]\d{2}[A-Z]\d+/\d+`)

	figRE      = regexp.MustCompile(`\b(FIGS?|TABLES?)\.\s*(\d+)\s+([A-Z])\b`)
	refNumRE   = regexp.MustCompile(`(\d+)\s+([A-Z]{1,2})(?:[^a-z])`)
	spaceComRE = regexp.MustCompile(`(\w)\s+([,;])`)

	// paraMarkerRE matches a paragraph-number marker: "[0012]" (US pre-grant publications
	// embed it in a hidden span) or a leading "【０００１】" (JP publications).
	paraMarkerRE    = regexp.MustCompile(`^\s*\[\d{4,5}\]\s*$`)
	leadingJPParaRE = regexp.MustCompile(`^【[0-9０-９]{4,5}】`)
	whitespaceRE    = regexp.MustCompile(`\s+`)
	allDigitsRE     = regexp.MustCompile(`^\d+$`)
)

// descParagraphSel matches native description paragraphs. EP/KR/US grants use
// div.description-paragraph; US pre-grant publications (A1) use div.description-line.
const descParagraphSel = "div.description-paragraph, div.description-line"

// descriptionSectionSel matches the description section but not the
// <span itemprop="description"> lines of timeline events.
const descriptionSectionSel = "[itemprop='description']:not(span)"

var smartQuoteReplacer = strings.NewReplacer(
	"‘", "'", "’", "'",
	"‚", "'", "‛", "'",
	"“", "'", "”", "'",
	"„", "'", "‟", "'",
	"′", "'", "″", "'",
	"–", "-", "—", "-",
	"…", "...",
)

// ParseAll parses all fields from Google Patents HTML.
func ParseAll(html string) PatentData {
	doc, _ := goquery.NewDocumentFromReader(strings.NewReader(html))

	pubNumber, numberWithoutKind, kindCode := parsePubNumber(html)
	appNumber := parseAppNumber(html)

	country := ""
	if len(pubNumber) >= 2 && isAlpha(pubNumber[:2]) {
		country = pubNumber[:2]
	}

	inventors := parseInventors(doc)
	contributors := parseDCContributors(doc)

	pdfURL := ""
	if tag := doc.Find("a[itemprop='pdfLink']").First(); tag.Length() > 0 {
		pdfURL, _ = tag.Attr("href")
		pdfURL = strings.TrimSpace(pdfURL)
	}

	patentURL := ""
	if pubNumber != "" {
		patentURL = "https://patents.google.com/patent/" + pubNumber
	}

	descs, descNumbered, descHeadings := parseDescriptionStructured(doc)

	return PatentData{
		PublicationNumber:       pubNumber,
		NumberWithoutKind:       numberWithoutKind,
		ApplicationNumber:       appNumber,
		KindCode:                kindCode,
		Country:                 country,
		Title:                   parseTitle(doc),
		Abstract:                parseAbstract(doc),
		Inventors:               inventors,
		Assignee:                parseAssignee(inventors, contributors),
		PriorityDate:            parsePriorityDate(doc),
		FilingDate:              dcDate(doc, "dateSubmitted"),
		PublicationDate:         parsePublicationDate(doc),
		CPCCodes:                parseCPCCodes(doc),
		CPCStructured:           parseCPCStructured(doc),
		Claims:                  parseClaims(doc),
		Description:             parseDescription(doc),
		PDFURL:                  pdfURL,
		PatentURL:               patentURL,
		BackwardCitations:       parseCitationRows(doc, "backwardReferencesOrig"),
		BackwardCitationsFamily: parseCitationRows(doc, "backwardReferencesFamily"),
		NonPatentCitations:      parseNonPatentCitations(doc),
		ForwardCitations:        parseCitationRows(doc, "forwardReferencesOrig"),
		ForwardCitationsFamily:  parseCitationRows(doc, "forwardReferencesFamily"),
		SimilarDocuments:        parseSimilarDocuments(doc),
		FamilyID:                parseFamilyID(doc),
		FamilyApplications:      parseFamilyApplications(doc),
		ClaimsStructured:        parseClaimsStructured(doc),
		DescriptionStructured:   descs,
		DescriptionSections:     parseDescriptionSections(doc, country, descs, descHeadings),
		Events:                  parseEvents(doc),
		ParentApplications:      parseRelatedApplications(doc, "parentApps"),
		ChildApplications:       parseRelatedApplications(doc, "childApps"),
		PriorityClaims:          parsePriorityClaims(doc, appNumber),

		DescriptionSourceNumbered: descNumbered,
		SectionsPresent:           parseSectionsPresent(doc),
		DescriptionHeadings:       descHeadings,
		FamilyPublications:        parseFamilyPublications(doc),
	}
}

// citationHeadingRE matches a section heading with its item count, e.g.
// "Patent Citations (12)".
var citationHeadingRE = regexp.MustCompile(`^(.+?)\s*\((\d+)\)$`)

// parseSectionsPresent reports which sections the page has. Text sections count when
// their <section itemprop> exists; citation tables count when their heading announces
// at least one entry ("Cited By (3)").
func parseSectionsPresent(doc *goquery.Document) map[string]bool {
	present := make(map[string]bool)
	for field, sel := range map[string]string{
		"abstract":    "[itemprop='abstract']",
		"claims":      "[itemprop='claims']",
		"description": descriptionSectionSel,
	} {
		if doc.Find(sel).Length() > 0 {
			present[field] = true
		}
	}
	headings := map[string]string{
		"Patent Citations":     "backward_citations",
		"Cited By":             "forward_citations",
		"Non-Patent Citations": "non_patent_citations",
	}
	doc.Find("h2").Each(func(_ int, h *goquery.Selection) {
		m := citationHeadingRE.FindStringSubmatch(strings.TrimSpace(h.Text()))
		if m == nil || m[2] == "0" {
			return
		}
		if field, ok := headings[m[1]]; ok {
			present[field] = true
		}
	})
	return present
}

func isAlpha(s string) bool {
	for _, c := range s {
		if c < 'A' || c > 'Z' {
			return false
		}
	}
	return true
}

// ── Number parsing ────────────────────────────────────────────────────────────

func parsePubNumber(html string) (pubNumber, numberWithoutKind, kindCode string) {
	m := canonicalRE.FindStringSubmatch(html)
	if m == nil {
		return
	}
	raw := strings.ToUpper(m[1])
	km := pubNumRE.FindStringSubmatch(raw)
	if km == nil {
		return
	}
	country, digits, kind := km[1], km[2], km[3]
	pubNumber = country + digits + kind
	numberWithoutKind = country + digits
	kindCode = kind
	return
}

func parseAppNumber(html string) string {
	m := metaAppRE.FindStringSubmatch(html)
	if m == nil {
		return ""
	}
	parts := strings.SplitN(m[1], ":", 2)
	if len(parts) != 2 {
		return ""
	}
	return normalizeAppNumber(parts[0], parts[1])
}

var nonDigitRE = regexp.MustCompile(`[^0-9]`)

// normalizeAppNumber builds the application_number form: country code plus the digits
// of the rest ("US", "12/127,343" → "US12127343"); PCT numbers keep "PCT/US2010/034433".
func normalizeAppNumber(country, rest string) string {
	country = strings.ToUpper(strings.TrimSpace(country))
	rest = strings.TrimSpace(rest)
	if country == "PC" && strings.ToUpper(rest[:min(2, len(rest))]) == "T/" {
		return "PCT/" + rest[2:]
	}
	digits := nonDigitRE.ReplaceAllString(rest, "")
	if country == "" || digits == "" {
		return ""
	}
	return country + digits
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ── Bibliographic fields ──────────────────────────────────────────────────────

func metaContent(doc *goquery.Document, name string) string {
	val, _ := doc.Find("meta[name='" + name + "']").First().Attr("content")
	return strings.TrimSpace(val)
}

func parseTitle(doc *goquery.Document) string {
	for _, name := range []string{"DC.title", "citation_title"} {
		if val := metaContent(doc, name); val != "" {
			return val
		}
	}
	if t := doc.Find("title").First(); t.Length() > 0 {
		text := strings.TrimSpace(t.Text())
		if idx := strings.Index(text, " - Google Patents"); idx >= 0 {
			return strings.TrimSpace(text[:idx])
		}
		return text
	}
	return ""
}

func parseAbstract(doc *goquery.Document) string {
	if section := doc.Find("[itemprop='abstract']").First(); section.Length() > 0 {
		target := section
		if inner := section.Find(".abstract").First(); inner.Length() > 0 {
			target = inner
		}
		// Translated (/en) pages: use meta, which holds the English text. On the 20
		// cached KR/CN translated pages it equals the DOM abstract with
		// span.google-src-text removed (2026-09), so there is no gain in switching.
		if target.Find("span.notranslate").Length() > 0 {
			if meta := strings.TrimSpace(metaContent(doc, "description")); meta != "" {
				return meta
			}
		}
		text := strings.TrimSpace(target.Text())
		if text != "" {
			return text
		}
	}
	if tag := doc.Find(".abstract").First(); tag.Length() > 0 {
		text := strings.TrimSpace(tag.Text())
		if text != "" {
			return text
		}
	}
	return strings.TrimSpace(metaContent(doc, "description"))
}

func parseInventors(doc *goquery.Document) []string {
	var result []string
	doc.Find("meta[name='citation_author']").Each(func(_ int, s *goquery.Selection) {
		if val, ok := s.Attr("content"); ok && strings.TrimSpace(val) != "" {
			result = append(result, strings.TrimSpace(val))
		}
	})
	if len(result) > 0 {
		return result
	}
	doc.Find("[itemprop='inventor']").Each(func(_ int, s *goquery.Selection) {
		if text := strings.TrimSpace(s.Text()); text != "" {
			result = append(result, text)
		}
	})
	return result
}

func parseDCContributors(doc *goquery.Document) []string {
	var result []string
	doc.Find("meta[name='DC.contributor']").Each(func(_ int, s *goquery.Selection) {
		if val, ok := s.Attr("content"); ok && strings.TrimSpace(val) != "" {
			result = append(result, strings.TrimSpace(val))
		}
	})
	return result
}

func parseAssignee(inventors, contributors []string) string {
	inventorSet := make(map[string]bool, len(inventors))
	for _, inv := range inventors {
		inventorSet[inv] = true
	}
	for _, name := range contributors {
		if !inventorSet[name] {
			return name
		}
	}
	return ""
}

// ── Classification ────────────────────────────────────────────────────────────

func parseCPCCodes(doc *goquery.Document) []string {
	seen := make(map[string]bool)
	var result []string
	doc.Find("li[itemprop='classifications']").Each(func(_ int, li *goquery.Selection) {
		if li.Find("meta[itemprop='IsCPC'][content='true']").Length() == 0 {
			return
		}
		code := strings.TrimSpace(li.Find("[itemprop='Code']").First().Text())
		if cpcFullRE.MatchString(code) && !seen[code] {
			seen[code] = true
			result = append(result, code)
		}
	})
	return result
}

// parseCPCStructured returns the complete CPC codes of parseCPCCodes, in the same
// order, with their descriptions. A code repeated in several hierarchy chains
// (as a leaf in one, a parent in another) is merged: Leaf and First are true if
// any of its entries has them.
func parseCPCStructured(doc *goquery.Document) []CPCClassification {
	index := make(map[string]int)
	var result []CPCClassification
	doc.Find("li[itemprop='classifications']").Each(func(_ int, li *goquery.Selection) {
		if li.Find("meta[itemprop='IsCPC'][content='true']").Length() == 0 {
			return
		}
		code := strings.TrimSpace(li.Find("[itemprop='Code']").First().Text())
		if !cpcFullRE.MatchString(code) {
			return
		}
		leaf := li.Find("meta[itemprop='Leaf'][content='true']").Length() > 0
		first := li.Find("meta[itemprop='FirstCode'][content='true']").Length() > 0
		if i, ok := index[code]; ok {
			result[i].Leaf = result[i].Leaf || leaf
			result[i].First = result[i].First || first
			if result[i].Description == "" {
				result[i].Description = cpcDescription(li)
			}
			return
		}
		index[code] = len(result)
		result = append(result, CPCClassification{
			Code:        code,
			Description: cpcDescription(li),
			Leaf:        leaf,
			First:       first,
		})
	})
	return result
}

func cpcDescription(li *goquery.Selection) string {
	return strings.TrimSpace(multiSpaceRE.ReplaceAllString(li.Find("[itemprop='Description']").First().Text(), " "))
}

// ── Claims / Description ──────────────────────────────────────────────────────

func parseClaims(doc *goquery.Document) []string {
	var container *goquery.Selection

	if div := doc.Find("div.claims").First(); div.Length() > 0 {
		container = div
	} else if section := doc.Find("[itemprop='claims']").First(); section.Length() > 0 {
		if ol := section.Find("ol.claims").First(); ol.Length() > 0 {
			container = ol
		}
	}
	if container == nil {
		// Translated (/en) pages use <claim num="N"> custom elements.
		return parseClaimsTranslated(doc)
	}

	var result []string
	container.Children().Each(func(_ int, child *goquery.Selection) {
		classes, _ := child.Attr("class")
		if !strings.Contains(classes, "claim") {
			return
		}
		text := strings.TrimSpace(child.Text())
		text = claimSpaceRE.ReplaceAllString(text, "$1. ")
		text = multiSpaceRE.ReplaceAllString(text, " ")
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}
		if !regexp.MustCompile(`^\d+\.`).MatchString(text) {
			if inner := child.Find(".claim[num]").First(); inner.Length() > 0 {
				num, _ := inner.Attr("num")
				text = strings.TrimLeft(num, "0")
				if text == "" {
					text = "0"
				}
				text = text + ". " + strings.TrimSpace(child.Text())
			}
		}
		result = append(result, text)
	})
	if len(result) == 0 {
		// WIPO OCR pages (WO publications) put bare <claim num="N"> elements with no
		// class directly inside div.claims.
		return parseClaimsTranslated(doc)
	}
	return result
}

// parseClaimsTranslated handles <claim num="N"> custom elements in /en translated pages
// and WIPO OCR pages.
// Structure: <span class="notranslate"><span class="google-src-text">원문</span>English</span>
// Removing google-src-text leaves only the English translation inside notranslate.
func parseClaimsTranslated(doc *goquery.Document) []string {
	var result []string
	doc.Find("claim").Each(func(_ int, s *goquery.Selection) {
		cloned := s.Clone()
		cloned.Find("span.google-src-text").Remove()
		text := strings.TrimSpace(cloned.Text())
		text = multiSpaceRE.ReplaceAllString(text, " ")
		if text != "" {
			result = append(result, text)
		}
	})
	return result
}

func parseClaimsStructured(doc *goquery.Document) []StructuredClaim {
	var container *goquery.Selection
	if div := doc.Find("div.claims").First(); div.Length() > 0 {
		container = div
	} else if section := doc.Find("[itemprop='claims']").First(); section.Length() > 0 {
		if ol := section.Find("ol.claims").First(); ol.Length() > 0 {
			container = ol
		}
	}
	if container == nil {
		return parseClaimsStructuredTranslated(doc)
	}

	var result []StructuredClaim
	container.Children().Each(func(_ int, child *goquery.Selection) {
		classes, _ := child.Attr("class")
		if !strings.Contains(classes, "claim") {
			return
		}
		// US patent HTML wraps each claim: outer <div class="claim"> (no num)
		// contains inner <div id="CLM-XXXXX" num="XXXXX" class="claim">.
		// Prefer the num attribute from the inner element when the outer lacks it.
		num, _ := child.Attr("num")
		target := child
		if num == "" {
			if inner := child.Find("[num]").First(); inner.Length() > 0 {
				num, _ = inner.Attr("num")
				target = inner
			}
		}
		num = strings.TrimLeft(num, "0")
		if num == "" {
			num = "0"
		}
		text := strings.TrimSpace(child.Text())
		text = claimSpaceRE.ReplaceAllString(text, "$1. ")
		text = multiSpaceRE.ReplaceAllString(text, " ")
		text = strings.TrimSpace(text)
		if text == "" {
			return
		}

		// Detect independent/dependent via <claim-ref idref="CLM-XXXXX"> tags.
		// Only present in patent-office HTML (US/EP); absent in translated pages.
		claimType := "independent"
		var dependsOn []string
		seen := make(map[string]bool)
		target.Find("claim-ref[idref]").Each(func(_ int, ref *goquery.Selection) {
			idref, _ := ref.Attr("idref")
			n := strings.TrimLeft(strings.TrimPrefix(strings.ToUpper(idref), "CLM-"), "0")
			if n == "" {
				n = "0"
			}
			if !seen[n] {
				seen[n] = true
				dependsOn = append(dependsOn, n)
			}
		})
		if len(dependsOn) > 0 {
			claimType = "dependent"
		}

		sc := StructuredClaim{Number: num, Type: claimType, Text: text}
		if len(dependsOn) > 0 {
			sc.DependsOn = dependsOn
		}
		result = append(result, sc)
	})
	if len(result) == 0 {
		return parseClaimsStructuredTranslated(doc)
	}
	return result
}

func parseClaimsStructuredTranslated(doc *goquery.Document) []StructuredClaim {
	var result []StructuredClaim
	doc.Find("claim").Each(func(_ int, s *goquery.Selection) {
		num, _ := s.Attr("num")
		num = strings.TrimLeft(num, "0")
		if num == "" {
			num = "0"
		}
		cloned := s.Clone()
		cloned.Find("span.google-src-text").Remove()
		text := strings.TrimSpace(cloned.Text())
		text = multiSpaceRE.ReplaceAllString(text, " ")
		if text != "" {
			result = append(result, StructuredClaim{Number: num, Text: text})
		}
	})
	return result
}

// parseDescriptionStructured returns the description paragraphs, whether their
// numbers are printed ¶ numbers from the source document, and the <heading> texts that
// precede paragraphs (keyed by paragraph index). The numbers are not printed ones for
// sequentially numbered pages and for US grants, whose num attributes are internal ids
// like "p-0002" (grants are cited by column:line).
func parseDescriptionStructured(doc *goquery.Document) ([]StructuredDescription, bool, map[int][]string) {
	result, headings, numbered := walkNativeDescription(doc.Selection)
	if !numbered {
		if translated, sourceNumbered := parseDescriptionStructuredTranslated(doc); len(translated) > 0 {
			return translated, sourceNumbered, nil
		}
		return result, false, headings
	}
	for _, p := range result {
		if !allDigitsRE.MatchString(p.Number) {
			return result, false, headings
		}
	}
	return result, true, headings
}

// walkNativeDescription collects the native description paragraphs under root in
// document order, together with the <heading> texts that precede each kept paragraph.
// When any paragraph carries a number, only numbered paragraphs are kept, following
// nativeDescriptionParagraphs; otherwise (old US grants such as US5933102A, AU grants
// that print "[12]" inside the text) every non-empty paragraph is kept and numbered
// sequentially. The bool reports which of the two applied.
func walkNativeDescription(root *goquery.Selection) ([]StructuredDescription, map[int][]string, bool) {
	type node struct {
		heading, num, id, text string
	}
	var nodes []node
	numbered := false
	root.Find("heading, " + descParagraphSel).Each(func(_ int, s *goquery.Selection) {
		if goquery.NodeName(s) == "heading" {
			if t := whitespaceRE.ReplaceAllString(strings.TrimSpace(s.Text()), " "); t != "" {
				nodes = append(nodes, node{heading: t})
			}
			return
		}
		id, _ := s.Attr("id")
		num, ok := s.Attr("num")
		if !ok && allDigitsRE.MatchString(id) {
			num = id
		}
		n := node{num: strings.TrimLeft(num, "0"), id: id, text: paragraphText(s)}
		if n.num != "" && n.text != "" {
			numbered = true
		}
		nodes = append(nodes, n)
	})

	var result []StructuredDescription
	headings := make(map[int][]string)
	var pending []string
	seen := make(map[string]bool)
	for _, n := range nodes {
		if n.heading != "" {
			pending = append(pending, n.heading)
			continue
		}
		if n.text == "" {
			continue
		}
		p := StructuredDescription{Number: strconv.Itoa(len(result) + 1), Text: n.text}
		if numbered {
			if n.num == "" || seen[n.num] {
				continue
			}
			seen[n.num] = true
			p = StructuredDescription{Number: n.num, ID: n.id, Text: n.text}
		}
		if len(pending) > 0 {
			headings[len(result)] = pending
			pending = nil
		}
		result = append(result, p)
	}
	if len(headings) == 0 {
		headings = nil
	}
	return result, headings, numbered
}

// nativeDescriptionParagraphs extracts numbered paragraphs under root. The number comes
// from the num attribute (the printed ¶ number — it can differ from the id, e.g.
// id="p-0013" num="0012"), falling back to an all-digit id (EP pages: id="0001" with no
// num). Paragraphs without a number, with empty text, or repeating an earlier number
// are skipped.
func nativeDescriptionParagraphs(root *goquery.Selection) []StructuredDescription {
	var result []StructuredDescription
	seen := make(map[string]bool)
	root.Find(descParagraphSel).Each(func(_ int, s *goquery.Selection) {
		id, _ := s.Attr("id")
		num, ok := s.Attr("num")
		if !ok && allDigitsRE.MatchString(id) {
			num = id
		}
		num = strings.TrimLeft(num, "0")
		if num == "" || seen[num] {
			return
		}
		text := paragraphText(s)
		if text == "" {
			return
		}
		seen[num] = true
		result = append(result, StructuredDescription{Number: num, ID: id, Text: text})
	})
	return result
}

// paragraphText returns a paragraph's text with all whitespace collapsed and the
// paragraph-number marker removed. US A1 pages embed "[0012]" in a hidden span that can
// sit anywhere in the paragraph (e.g. "FIGS. <span style="display: none">[0008]</span> 2A").
func paragraphText(s *goquery.Selection) string {
	if s.Find("span[style]").Length() > 0 {
		s = s.Clone()
		s.Find("span[style]").Each(func(_ int, span *goquery.Selection) {
			style, _ := span.Attr("style")
			if strings.Contains(strings.ReplaceAll(style, " ", ""), "display:none") &&
				paraMarkerRE.MatchString(span.Text()) {
				span.Remove()
			}
		})
	}
	text := whitespaceRE.ReplaceAllString(strings.TrimSpace(s.Text()), " ")
	return strings.TrimSpace(leadingJPParaRE.ReplaceAllString(text, ""))
}

// parseDescriptionStructuredTranslated handles <p> tags in /en translated pages, with the
// original-language text stripped. Paragraphs keep their source numbers when every one
// carries a numeric num attribute (KR pages); otherwise they are numbered sequentially.
// The bool result reports whether the source numbers were used.
func parseDescriptionStructuredTranslated(doc *goquery.Document) ([]StructuredDescription, bool) {
	section := doc.Find(descriptionSectionSel).First()
	if section.Length() == 0 {
		return nil, false
	}
	cloned := stripOriginalLanguage(section)
	var result []StructuredDescription
	sourceNumbered := true
	cloned.Find("p").Each(func(_ int, s *goquery.Selection) {
		text := whitespaceRE.ReplaceAllString(strings.TrimSpace(s.Text()), " ")
		if text == "" {
			return
		}
		num, _ := s.Attr("num")
		num = strings.TrimLeft(num, "0")
		if !allDigitsRE.MatchString(num) {
			sourceNumbered = false
		}
		result = append(result, StructuredDescription{Number: num, Text: text})
	})
	if !sourceNumbered {
		for i := range result {
			result[i].Number = strconv.Itoa(i + 1)
		}
	}
	return result, sourceNumbered && len(result) > 0
}

// parseDescriptionSections groups description paragraphs by specification section:
//   - KR pages: the KIPO section tags (taggedDescriptionSections).
//   - Pages with <heading> elements (US, EP): split at those headings. Section tags are
//     not trusted there, since US pages can wrap BACKGROUND and SUMMARY in a single
//     <summary-of-invention>.
//   - Otherwise the section tags when present (CN, JP), else heading-like paragraphs
//     (machine-translated CN pages, WO OCR text).
func parseDescriptionSections(doc *goquery.Document, country string, paras []StructuredDescription, headings map[int][]string) *DescriptionSections {
	if country == "KR" {
		return taggedDescriptionSections(doc)
	}
	if len(headings) > 0 {
		if sections := headingDescriptionSections(paras, headings); sections != nil {
			return sections
		}
	}
	if sections := taggedDescriptionSections(doc); sections != nil {
		return sections
	}
	if len(headings) == 0 {
		return headingDescriptionSections(paras, nil)
	}
	return nil
}

// headingNormRE strips enumerators ("1.", "II.", "A)") from the start of a heading.
var headingNormRE = regexp.MustCompile(`^(?:[0-9]+|[IVX]+|[A-Z])[.)]\s+`)

// headingSections maps normalised heading text to a section key; the first match wins,
// so "DETAILED DESCRIPTION OF THE DRAWINGS" is the embodiments section, not drawings.
var headingSections = []struct {
	key string
	re  *regexp.Regexp
}{
	{"cross-reference", regexp.MustCompile(`^(CROSS[- ]?REFERENCES?|RELATED APPLICATIONS?|REFERENCE TO RELATED|CLAIM OF PRIORITY|PRIORITY( CLAIMS?| INFORMATION)?$|INCORPORATION BY REFERENCE)`)},
	{"reference-signs-list", regexp.MustCompile(`^(REFERENCE (SIGNS|NUMERALS|CHARACTERS|NUMBERS)|LIST OF (REFERENCE|NUMERICAL REFERENCE)|(DESCRIPTION|EXPLANATION) OF (THE )?(REFERENCE|SYMBOLS))`)},
	{"description-of-embodiments", regexp.MustCompile(`^(DETAILED DESCRIPTION|DESCRIPTION OF (THE )?([A-Z-]+ )*EMBODIMENTS?|(BEST )?MODES? (FOR|OF) (CARRYING OUT|THE INVENTION|INVENTION)|EMBODIMENTS?( OF THE INVENTION)?$|SPECIFIC (EMBODIMENTS?|IMPLEMENTATIONS?|IMPLEMENTATION (MODES?|WAYS?))$|DETAILED WAYS$)`)},
	{"description-of-drawings", regexp.MustCompile(`^(BRIEF )?(DESCRIPTION|EXPLANATION) OF (THE )?(ACCOMPANYING )?(DRAWINGS?|FIGURES?)`)},
	{"technical-field", regexp.MustCompile(`^(TECHNICAL FIELD|TECHNOLOGICAL FIELD|FIELD( OF [A-Z ]+)?$)`)},
	{"background-art", regexp.MustCompile(`^(BACKGROUND|(DESCRIPTION|DISCUSSION) OF (THE )?(RELATED|PRIOR|CONVENTIONAL|BACKGROUND)|(RELATED|PRIOR|CONVENTIONAL) ART|STATE OF THE ART)`)},
	{"summary-of-invention", regexp.MustCompile(`^(SUMMARY|BRIEF SUMMARY|DISCLOSURE( OF (THE )?INVENTION)?$|TECHNICAL PROBLEMS?|SOLUTIONS? TO (THE )?PROBLEMS?|TECHNICAL SOLUTIONS?|ADVANTAGEOUS EFFECTS?|OBJECTS? (AND SUMMARY )?OF THE INVENTION|PROBLEMS? TO BE SOLVED|MEANS FOR SOLVING)`)},
}

// classifyHeading returns the section key for a heading, or "" for headings that do not
// start a section (subheadings such as "EXAMPLE 1" or "Email"). A bare "DESCRIPTION"
// starts the embodiments only after an earlier section (EP pages print it after BRIEF
// DESCRIPTION OF THE DRAWINGS); at the top of a page it is just a title.
func classifyHeading(heading string, started bool) string {
	h := strings.ToUpper(whitespaceRE.ReplaceAllString(strings.TrimSpace(heading), " "))
	h = strings.TrimSpace(strings.Trim(h, "[]【】:.;"))
	h = headingNormRE.ReplaceAllString(h, "")
	if h == "DESCRIPTION" {
		if started {
			return "description-of-embodiments"
		}
		return ""
	}
	for _, s := range headingSections {
		if s.re.MatchString(h) {
			return s.key
		}
	}
	return ""
}

// isHeadingParagraph reports whether a paragraph is short enough, and not a sentence,
// to be a heading printed as an ordinary paragraph — "BACKGROUND OF THE INVENTION" on
// pages without <heading> elements, "Background technique" on machine-translated CN
// pages. Only paragraphs that classifyHeading also recognises start a section.
func isHeadingParagraph(text string) bool {
	return len(text) <= 100 && !strings.HasSuffix(text, ".")
}

// headingDescriptionSections assigns each paragraph to the section opened by the latest
// recognised heading. With headings (from <heading> elements) only those count;
// without, heading paragraphs do, and are themselves left out. Returns nil when no
// heading is recognised.
func headingDescriptionSections(paras []StructuredDescription, headings map[int][]string) *DescriptionSections {
	sections := &DescriptionSections{}
	current := ""
	for i, p := range paras {
		for _, h := range headings[i] {
			if key := classifyHeading(h, current != ""); key != "" {
				current = key
			}
		}
		if headings == nil && isHeadingParagraph(p.Text) {
			if key := classifyHeading(p.Text, current != ""); key != "" {
				current = key
				continue
			}
		}
		switch current {
		case "cross-reference":
			sections.CrossReference = append(sections.CrossReference, p)
		case "technical-field":
			sections.TechnicalField = append(sections.TechnicalField, p)
		case "background-art":
			sections.BackgroundArt = append(sections.BackgroundArt, p)
		case "summary-of-invention":
			sections.SummaryOfInvention = append(sections.SummaryOfInvention, p)
		case "description-of-drawings":
			sections.DescriptionOfDrawings = append(sections.DescriptionOfDrawings, p)
		case "description-of-embodiments":
			sections.DescriptionOfEmbodiments = append(sections.DescriptionOfEmbodiments, p)
		case "reference-signs-list":
			sections.ReferenceSignsList = append(sections.ReferenceSignsList, p)
		default:
			sections.Other = append(sections.Other, p)
		}
	}
	if current == "" {
		return nil
	}
	return sections
}

// taggedDescriptionSections groups description paragraphs by KR-style specification
// section tag (<technical-field>, <background-art>, <summary-of-invention>,
// <description-of-drawings>, <description-of-embodiments>, <reference-signs-list>).
// Google Patents preserves these original KIPO XML tags verbatim in both native (/ko)
// and machine-translated (/en) pages. Returns nil when none of the tags are present.
func taggedDescriptionSections(doc *goquery.Document) *DescriptionSections {
	sections := &DescriptionSections{
		TechnicalField:           extractDescriptionSectionParagraphs(doc, "technical-field"),
		BackgroundArt:            extractDescriptionSectionParagraphs(doc, "background-art"),
		SummaryOfInvention:       extractDescriptionSectionParagraphs(doc, "summary-of-invention"),
		DescriptionOfDrawings:    extractDescriptionSectionParagraphs(doc, "description-of-drawings"),
		DescriptionOfEmbodiments: extractDescriptionSectionParagraphs(doc, "description-of-embodiments"),
		ReferenceSignsList:       extractDescriptionSectionParagraphs(doc, "reference-signs-list"),
	}
	if len(sections.TechnicalField) == 0 && len(sections.BackgroundArt) == 0 &&
		len(sections.SummaryOfInvention) == 0 && len(sections.DescriptionOfDrawings) == 0 &&
		len(sections.DescriptionOfEmbodiments) == 0 && len(sections.ReferenceSignsList) == 0 {
		return nil
	}
	return sections
}

// extractDescriptionSectionParagraphs returns the description paragraphs nested inside
// a single KR-style section tag. Handles native pages (div.description-paragraph[num])
// and /en translated pages (p[num], with the original-language text stripped from
// span.notranslate).
func extractDescriptionSectionParagraphs(doc *goquery.Document, tag string) []StructuredDescription {
	section := doc.Find(tag).First()
	if section.Length() == 0 {
		return nil
	}

	if result := nativeDescriptionParagraphs(section); len(result) > 0 {
		return result
	}

	var result []StructuredDescription

	cloned := section.Clone()
	cloned.Find("span.google-src-text").Remove()
	cloned.Find("p[num]").Each(func(_ int, s *goquery.Selection) {
		num, _ := s.Attr("num")
		text := strings.TrimSpace(s.Text())
		text = multiSpaceRE.ReplaceAllString(text, " ")
		if text == "" {
			return
		}
		result = append(result, StructuredDescription{
			Number: strings.TrimLeft(num, "0"),
			Text:   text,
		})
	})
	return result
}

// stripOriginalLanguage returns sel, or a clone of it with the original-language text
// of a machine-translated page removed. Current Google Patents markup nests the
// original inside the translation: <span class="notranslate"><span
// class="google-src-text">原文</span>English</span>, so only google-src-text is removed.
// Pages without google-src-text keep the original in span.notranslate itself.
func stripOriginalLanguage(sel *goquery.Selection) *goquery.Selection {
	switch {
	case sel.Find("span.google-src-text").Length() > 0:
		sel = sel.Clone()
		sel.Find("span.google-src-text").Remove()
	case sel.Find("span.notranslate").Length() > 0:
		sel = sel.Clone()
		sel.Find("span.notranslate").Remove()
	}
	return sel
}

func parseDescription(doc *goquery.Document) string {
	var tag *goquery.Selection
	// Translated pages wrap the text in a class-less <description> element under
	// itemprop="content"; the enclosing section also holds the "Description" heading
	// and "Translated from …" label, which must not leak into the text.
	// :not(span) skips event rows, which also carry <span itemprop="description">
	// (e.g. "ASSIGNMENT OF ASSIGNORS INTEREST").
	for _, sel := range []string{".description", descriptionSectionSel + " [itemprop='content']", descriptionSectionSel} {
		if t := doc.Find(sel).First(); t.Length() > 0 {
			tag = t
			break
		}
	}
	if tag == nil {
		return ""
	}
	tag = stripOriginalLanguage(tag)
	text := strings.TrimSpace(tag.Text())
	text = regexp.MustCompile(`\s+`).ReplaceAllString(text, " ")
	text = figRE.ReplaceAllString(text, "$1. $2$3")
	text = refNumRE.ReplaceAllStringFunc(text, func(s string) string {
		m := refNumRE.FindStringSubmatch(s)
		if m != nil {
			return m[1] + m[2]
		}
		return s
	})
	text = spaceComRE.ReplaceAllString(text, "$1$2")
	text = smartQuoteReplacer.Replace(text)
	return text
}

// ── Dates ─────────────────────────────────────────────────────────────────────

func dcDate(doc *goquery.Document, scheme string) string {
	val := ""
	doc.Find("meta[name='DC.date']").Each(func(_ int, s *goquery.Selection) {
		if sc, _ := s.Attr("scheme"); sc == scheme {
			val, _ = s.Attr("content")
			val = strings.TrimSpace(val)
		}
	})
	return val
}

func parsePublicationDate(doc *goquery.Document) string {
	if val := dcDate(doc, "issue"); val != "" {
		return val
	}
	result := ""
	doc.Find("dd").Each(func(_ int, dd *goquery.Selection) {
		if result != "" {
			return
		}
		timeTag := dd.Find("time[itemprop='publicationDate']").First()
		if timeTag.Length() == 0 {
			return
		}
		dt, _ := timeTag.Attr("datetime")
		dt = strings.TrimSpace(dt)
		if dt != "" {
			result = dt
		} else {
			result = strings.TrimSpace(timeTag.Text())
		}
	})
	return result
}

// parsePriorityDate returns the priority date shown in the metadata block. Google
// already resolves it to the earliest date in the priority chain, including
// provisionals and continuation parents. Citation and family tables carry their own
// priorityDate cells, so only the <dd><time> of the header block is read.
func parsePriorityDate(doc *goquery.Document) string {
	t := doc.Find("dd > time[itemprop='priorityDate']").First()
	if t.Length() == 0 {
		return ""
	}
	if dt, _ := t.Attr("datetime"); strings.TrimSpace(dt) != "" {
		return strings.TrimSpace(dt)
	}
	return strings.TrimSpace(t.Text())
}

// parseEvents returns the timeline entries (dd[itemprop="events"]) in page order.
func parseEvents(doc *goquery.Document) []Event {
	var result []Event
	doc.Find("dd[itemprop='events']").Each(func(_ int, dd *goquery.Selection) {
		date, _ := dd.Find("time[itemprop='date']").First().Attr("datetime")
		e := Event{
			Date:    strings.TrimSpace(date),
			Type:    strings.TrimSpace(dd.Find("[itemprop='type']").First().Text()),
			Title:   whitespaceRE.ReplaceAllString(strings.TrimSpace(dd.Find("[itemprop='title']").First().Text()), " "),
			Current: dd.Find("[itemprop='current']").Length() > 0,
		}
		// documentId looks like "patent/US8130166B2/en".
		if id := strings.Split(strings.TrimSpace(dd.Find("[itemprop='documentId']").First().Text()), "/"); len(id) >= 2 && id[0] == "patent" {
			e.PublicationNumber = id[1]
		}
		if e.Type == "" && e.Title == "" {
			return
		}
		result = append(result, e)
	})
	return result
}

// ── Citations ─────────────────────────────────────────────────────────────────

func citationMarker(tr *goquery.Selection) (examiner, thirdParty bool) {
	examiner = tr.Find("[itemprop='examinerCited']").Length() > 0
	thirdParty = tr.Find("[itemprop='thirdPartyCited']").Length() > 0
	if !thirdParty {
		tr.Find("span").Each(func(_ int, span *goquery.Selection) {
			if strings.TrimSpace(span.Text()) == "†" {
				thirdParty = true
			}
		})
	}
	return
}

func parseCitationRows(doc *goquery.Document, itempropValue string) []Citation {
	var result []Citation
	doc.Find("tr[itemprop='" + itempropValue + "']").Each(func(_ int, tr *goquery.Selection) {
		pub := strings.TrimSpace(tr.Find("[itemprop='publicationNumber']").First().Text())
		priority := strings.TrimSpace(tr.Find("[itemprop='priorityDate']").First().Text())
		pubDate := strings.TrimSpace(tr.Find("[itemprop='publicationDate']").First().Text())
		assignee := strings.TrimSpace(tr.Find("[itemprop='assigneeOriginal']").First().Text())
		title := strings.TrimSpace(tr.Find("[itemprop='title']").First().Text())
		examiner, thirdParty := citationMarker(tr)

		c := Citation{
			PublicationNumber: pub,
			CitedByExaminer:   examiner,
			CitedByThirdParty: thirdParty,
		}
		if priority != "" {
			c.PriorityDate = priority
		}
		if pubDate != "" {
			c.PublicationDate = pubDate
		}
		if assignee != "" {
			c.Assignee = assignee
		}
		if title != "" {
			c.Title = title
		}
		result = append(result, c)
	})
	return result
}

func parseNonPatentCitations(doc *goquery.Document) []NonPatentCitation {
	var result []NonPatentCitation
	doc.Find("tr[itemprop='detailedNonPatentLiterature']").Each(func(_ int, tr *goquery.Selection) {
		title := strings.TrimSpace(tr.Find("[itemprop='title']").First().Text())
		title = strings.ReplaceAll(title, `"`, "")
		if title == "" {
			return
		}
		examiner, thirdParty := citationMarker(tr)
		result = append(result, NonPatentCitation{
			Title:             title,
			CitedByExaminer:   examiner,
			CitedByThirdParty: thirdParty,
		})
	})
	return result
}

func parseSimilarDocuments(doc *goquery.Document) []SimilarDocument {
	var result []SimilarDocument
	doc.Find("tr[itemprop='similarDocuments']").Each(func(_ int, tr *goquery.Selection) {
		pubDate := strings.TrimSpace(tr.Find("[itemprop='publicationDate']").First().Text())
		title := strings.TrimSpace(tr.Find("[itemprop='title']").First().Text())

		if pubTag := tr.Find("[itemprop='publicationNumber']").First(); pubTag.Length() > 0 {
			pub := strings.TrimSpace(pubTag.Text())
			d := SimilarDocument{Rank: len(result) + 1, IsPatent: true, PublicationNumber: pub}
			if pubDate != "" {
				d.PublicationDate = pubDate
			}
			if title != "" {
				d.Title = title
			}
			result = append(result, d)
		} else if scholarTag := tr.Find("[itemprop='scholarID']").First(); scholarTag.Length() > 0 {
			scholarID, _ := scholarTag.Attr("content")
			authors := strings.TrimSpace(tr.Find("[itemprop='scholarAuthors']").First().Text())
			d := SimilarDocument{Rank: len(result) + 1, ScholarID: scholarID}
			if authors != "" {
				d.Authors = authors
			}
			if pubDate != "" {
				d.PublicationDate = pubDate
			}
			if title != "" {
				d.Title = title
			}
			result = append(result, d)
		}
	})
	return result
}

func parseFamilyApplications(doc *goquery.Document) []FamilyApplication {
	var result []FamilyApplication
	doc.Find("li[itemprop='application']").Each(func(_ int, li *goquery.Selection) {
		a := FamilyApplication{}
		if t := strings.TrimSpace(li.Find("[itemprop='filingDate']").First().Text()); t != "" {
			a.FilingDate = t
		}
		if t := strings.TrimSpace(li.Find("[itemprop='countryCode']").First().Text()); t != "" {
			a.CountryCode = t
		}
		if t := strings.TrimSpace(li.Find("[itemprop='applicationNumber']").First().Text()); t != "" {
			a.ApplicationNumber = t
			if len(t) > 2 {
				a.ApplicationNumberNormalized = normalizeAppNumber(t[:2], t[2:])
			}
		}
		if t := strings.TrimSpace(li.Find("[itemprop='legalStatusCat']").First().Text()); t != "" {
			a.LegalStatusCat = t
		}
		if t := strings.TrimSpace(li.Find("[itemprop='legalStatus']").First().Text()); t != "" {
			a.LegalStatus = t
		}
		if link := li.Find("a[href]").First(); link.Length() > 0 {
			href, _ := link.Attr("href")
			parts := strings.Split(strings.Trim(href, "/"), "/")
			if len(parts) >= 2 {
				a.PatentNumber = parts[1]
			}
		}
		result = append(result, a)
	})
	return result
}

// parseRelatedApplications reads tr[itemprop=<itemprop>] rows of the target
// application's section (section[itemprop=application]; the family section has its
// own application tables). Cells are located by itemprop because column order differs
// between tables. Rows for the same application (same normalized number: EP4145843B1
// lists its parent as both Division-Into and Division; CN111947691A lists
// "KR10-2019-0056251" and "KR1020190056251A") are merged into the first row, whose
// empty fields are filled from the later ones.
func parseRelatedApplications(doc *goquery.Document, itemprop string) []RelatedApplication {
	var result []RelatedApplication
	index := map[string]int{}
	doc.Find("section[itemprop='application'] tr[itemprop='" + itemprop + "']").Each(func(_ int, tr *goquery.Selection) {
		cell := func(prop string) string {
			return whitespaceRE.ReplaceAllString(strings.TrimSpace(tr.Find("[itemprop='"+prop+"']").First().Text()), " ")
		}
		a := RelatedApplication{
			ApplicationNumber: cell("applicationNumber"),
			RelationType:      cell("relationType"),
			PublicationNumber: cell("representativePublication"),
			PriorityDate:      cell("priorityDate"),
			FilingDate:        cell("filingDate"),
			Title:             cell("title"),
		}
		if a.ApplicationNumber == "" {
			return
		}
		if len(a.ApplicationNumber) > 2 {
			a.ApplicationNumberNormalized = normalizeAppNumber(a.ApplicationNumber[:2], a.ApplicationNumber[2:])
		}
		key := a.ApplicationNumberNormalized
		if key == "" {
			key = a.ApplicationNumber
		}
		if i, ok := index[key]; ok {
			r := &result[i]
			for _, f := range [][2]*string{{&r.RelationType, &a.RelationType}, {&r.PublicationNumber, &a.PublicationNumber},
				{&r.PriorityDate, &a.PriorityDate}, {&r.FilingDate, &a.FilingDate}, {&r.Title, &a.Title}} {
				if *f[0] == "" {
					*f[0] = *f[1]
				}
			}
			return
		}
		index[key] = len(result)
		result = append(result, a)
	})
	return result
}

// parsePriorityClaims returns the "Applications Claiming Priority" rows — every
// application the target relies on for priority (provisionals, grandparents, …) —
// without the target itself (matched by normalized application number), ordered by
// filing date.
func parsePriorityClaims(doc *goquery.Document, appNumber string) []RelatedApplication {
	var result []RelatedApplication
	for _, a := range parseRelatedApplications(doc, "appsClaimingPriority") {
		if appNumber != "" && a.ApplicationNumberNormalized == appNumber {
			continue
		}
		result = append(result, a)
	}
	sort.SliceStable(result, func(i, j int) bool { return result[i].FilingDate < result[j].FilingDate })
	return result
}

// familyIDRE matches the family heading "ID=38442005" of section[itemprop=family].
var familyIDRE = regexp.MustCompile(`^ID=(\d+)$`)

// parseFamilyID returns the family ID Google Patents prints at the top of the Family
// section. Publications of the same family (other countries, continuations) share it.
func parseFamilyID(doc *goquery.Document) string {
	id := ""
	doc.Find("section[itemprop='family'] h2").EachWithBreak(func(_ int, h *goquery.Selection) bool {
		if m := familyIDRE.FindStringSubmatch(strings.TrimSpace(h.Text())); m != nil {
			id = m[1]
			return false
		}
		return true
	})
	return id
}

// parseFamilyPublications returns the "Also Published As" publication numbers.
func parseFamilyPublications(doc *goquery.Document) []string {
	var result []string
	doc.Find("tr[itemprop='docdbFamily'] [itemprop='publicationNumber']").Each(func(_ int, s *goquery.Selection) {
		if t := strings.TrimSpace(s.Text()); t != "" {
			result = append(result, t)
		}
	})
	return result
}

var imageURLRE = regexp.MustCompile(
	`https://patentimages\.storage\.googleapis\.com` +
		`/[a-f0-9]{2}/[a-f0-9]{2}/[a-f0-9]{2}/[a-f0-9]+` +
		`/([^/"]+\.png)`)

// ParseImageURLs extracts high-resolution figure image URLs from HTML.
// For filenames appearing more than once, the last URL (highest resolution) is used.
// Filenames appearing only once (thumbnails) are excluded.
func ParseImageURLs(html string) []string {
	type entry struct {
		urls []string
		idx  int
	}
	seen := make(map[string]*entry)
	var order []string

	for _, m := range imageURLRE.FindAllStringSubmatch(html, -1) {
		fullURL, filename := m[0], m[1]
		if e, ok := seen[filename]; ok {
			e.urls = append(e.urls, fullURL)
		} else {
			seen[filename] = &entry{urls: []string{fullURL}, idx: len(order)}
			order = append(order, filename)
		}
	}

	var result []string
	for _, filename := range order {
		e := seen[filename]
		if len(e.urls) < 2 {
			continue
		}
		result = append(result, e.urls[len(e.urls)-1])
	}
	return result
}
