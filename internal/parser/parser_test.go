package parser

import (
	"strings"
	"testing"
)

// ── parseClaimsStructured ─────────────────────────────────────────────────────

// US-format HTML: outer div.claims → outer div.claim (no num) → inner div[num]
// with <claim-ref idref="CLM-XXXXX"> for dependency detection.
const usClaimsHTML = `<html><body>
<div class="claims">
  <div class="claim">
    <div id="CLM-00001" num="00001" class="claim independent-claim">
      <claim-text>1. A method comprising doing something useful and novel.</claim-text>
    </div>
  </div>
  <div class="claim">
    <div id="CLM-00002" num="00002" class="claim dependent-claim">
      <claim-text>2. The method of <claim-ref idref="CLM-00001">claim 1</claim-ref>, further comprising an additional step.</claim-text>
    </div>
  </div>
  <div class="claim">
    <div id="CLM-00003" num="00003" class="claim dependent-claim">
      <claim-text>3. The method of <claim-ref idref="CLM-00001">claim 1</claim-ref> and <claim-ref idref="CLM-00002">claim 2</claim-ref>, further comprising yet another step.</claim-text>
    </div>
  </div>
</div>
</body></html>`

func TestParseClaimsStructured_US(t *testing.T) {
	data := ParseAll(usClaimsHTML)
	claims := data.ClaimsStructured

	if len(claims) != 3 {
		t.Fatalf("got %d claims, want 3", len(claims))
	}

	// Claim 1: independent
	if claims[0].Number != "1" {
		t.Errorf("claims[0].Number = %q, want %q", claims[0].Number, "1")
	}
	if claims[0].Type != "independent" {
		t.Errorf("claims[0].Type = %q, want %q", claims[0].Type, "independent")
	}
	if len(claims[0].DependsOn) != 0 {
		t.Errorf("claims[0].DependsOn = %v, want empty", claims[0].DependsOn)
	}

	// Claim 2: dependent on claim 1
	if claims[1].Number != "2" {
		t.Errorf("claims[1].Number = %q, want %q", claims[1].Number, "2")
	}
	if claims[1].Type != "dependent" {
		t.Errorf("claims[1].Type = %q, want %q", claims[1].Type, "dependent")
	}
	if len(claims[1].DependsOn) != 1 || claims[1].DependsOn[0] != "1" {
		t.Errorf("claims[1].DependsOn = %v, want [1]", claims[1].DependsOn)
	}

	// Claim 3: dependent on claims 1 and 2
	if claims[2].Type != "dependent" {
		t.Errorf("claims[2].Type = %q, want dependent", claims[2].Type)
	}
	if len(claims[2].DependsOn) != 2 {
		t.Errorf("claims[2].DependsOn = %v, want [1 2]", claims[2].DependsOn)
	}
}

func TestParseClaimsStructured_LeadingZerosStripped(t *testing.T) {
	data := ParseAll(usClaimsHTML)
	for _, c := range data.ClaimsStructured {
		if strings.HasPrefix(c.Number, "0") {
			t.Errorf("claim number %q has leading zero", c.Number)
		}
	}
}

func TestParseClaimsStructured_TextNonEmpty(t *testing.T) {
	data := ParseAll(usClaimsHTML)
	for _, c := range data.ClaimsStructured {
		if strings.TrimSpace(c.Text) == "" {
			t.Errorf("claim %s has empty text", c.Number)
		}
	}
}

// ── parseClaimsStructuredTranslated ──────────────────────────────────────────

// Translated-page HTML: <claim num="N"> custom elements with notranslate/google-src-text spans.
const translatedClaimsHTML = `<html><body>
<claim num="1"><span class="notranslate"><span class="google-src-text">독립청구항 원문</span>A device comprising a first component.</span></claim>
<claim num="2"><span class="notranslate"><span class="google-src-text">종속청구항 원문</span>The device of claim 1, further comprising a second component.</span></claim>
<claim num="3">   </claim>
</body></html>`

func TestParseClaimsStructured_Translated(t *testing.T) {
	data := ParseAll(translatedClaimsHTML)
	claims := data.ClaimsStructured

	// Claim 3 has only whitespace — should be omitted.
	if len(claims) != 2 {
		t.Fatalf("got %d claims, want 2 (empty claim omitted)", len(claims))
	}
	if claims[0].Number != "1" {
		t.Errorf("claims[0].Number = %q, want 1", claims[0].Number)
	}
	if claims[0].Type != "" {
		t.Errorf("claims[0].Type = %q, want empty (translated page has no type info)", claims[0].Type)
	}
	if !strings.Contains(claims[0].Text, "first component") {
		t.Errorf("claims[0].Text should contain English text; got %q", claims[0].Text)
	}
	if strings.Contains(claims[0].Text, "원문") {
		t.Errorf("claims[0].Text should not contain original-language text; got %q", claims[0].Text)
	}
}

// ── parseClaimsTranslated (plain []string) ────────────────────────────────────

func TestParseClaimsTranslated_PlainText(t *testing.T) {
	data := ParseAll(translatedClaimsHTML)
	claims := data.Claims

	if len(claims) != 2 {
		t.Fatalf("got %d plain claims, want 2", len(claims))
	}
	if strings.Contains(claims[0], "원문") {
		t.Errorf("claim text should not contain original-language text; got %q", claims[0])
	}
	if !strings.Contains(claims[0], "first component") {
		t.Errorf("claim text should contain English translation; got %q", claims[0])
	}
}

// ── parseDescriptionStructured ────────────────────────────────────────────────

const nativeDescriptionHTML = `<html><body>
<div itemprop="description">
  <div class="description-paragraph" num="0001" id="p-0001">This invention relates to a novel device.</div>
  <div class="description-paragraph" num="0002" id="p-0002">The device includes a first component and a second component.</div>
  <div class="description-paragraph" num="0003" id="p-0003">   </div>
</div>
</body></html>`

func TestParseDescriptionStructured_Native(t *testing.T) {
	data := ParseAll(nativeDescriptionHTML)
	descs := data.DescriptionStructured

	// Paragraph 0003 is whitespace-only — should be omitted.
	if len(descs) != 2 {
		t.Fatalf("got %d description paragraphs, want 2", len(descs))
	}
	if descs[0].Number != "1" {
		t.Errorf("descs[0].Number = %q, want 1", descs[0].Number)
	}
	if descs[0].ID != "p-0001" {
		t.Errorf("descs[0].ID = %q, want p-0001", descs[0].ID)
	}
	if !strings.Contains(descs[0].Text, "novel device") {
		t.Errorf("descs[0].Text = %q, expected to contain 'novel device'", descs[0].Text)
	}
	if descs[1].Number != "2" {
		t.Errorf("descs[1].Number = %q, want 2", descs[1].Number)
	}
}

// US pre-grant publication (A1) markup: div.description-line, where the printed ¶ number
// is num (not id) and a hidden "[0012]" marker span can sit anywhere in the text.
const usA1DescriptionHTML = `<html><body>
<section itemprop="description">
<ul class="description">
  <heading id="h-0001">FIELD OF THE INVENTION</heading>
  <li> <para-num num="[0001]"> </para-num> <div id="p-0002" num="0001" class="description-line">The invention relates to a coupling
  device. <span style="display: none">[0001] </span> </div></li>
  <li> <para-num num="[0002]"> </para-num> <div id="p-0003" num="0002" class="description-line">FIGS. <span style="display: none">[0002] </span> <b>2</b>A-<b>2</b>B are diagrams;</div></li>
  <li> <div id="p-0004" num="0002" class="description-line">Duplicate number — ignored.</div></li>
</ul>
</section>
</body></html>`

func TestParseDescriptionStructured_USDescriptionLine(t *testing.T) {
	data := ParseAll(usA1DescriptionHTML)
	descs := data.DescriptionStructured
	if len(descs) != 2 {
		t.Fatalf("got %d description paragraphs, want 2: %+v", len(descs), descs)
	}
	if !data.DescriptionSourceNumbered {
		t.Error("DescriptionSourceNumbered = false, want true for num-attributed paragraphs")
	}
	// Number from num, not id.
	if descs[0].Number != "1" || descs[0].ID != "p-0002" {
		t.Errorf("descs[0] number/id = %q/%q, want 1/p-0002", descs[0].Number, descs[0].ID)
	}
	if descs[0].Text != "The invention relates to a coupling device." {
		t.Errorf("descs[0].Text = %q (marker or newline not removed)", descs[0].Text)
	}
	if descs[1].Text != "FIGS. 2A-2B are diagrams;" {
		t.Errorf("descs[1].Text = %q, want mid-paragraph marker removed", descs[1].Text)
	}
}

// EP pages: div.description-paragraph with a numeric id and no num attribute.
const epIDOnlyDescriptionHTML = `<html><body>
<div itemprop="description">
  <div id="0001" class="description-paragraph">The present invention relates to a method.</div>
  <div id="0002" class="description-paragraph">There are various occasions.</div>
</div>
</body></html>`

func TestParseDescriptionStructured_EPIDOnly(t *testing.T) {
	descs := ParseAll(epIDOnlyDescriptionHTML).DescriptionStructured
	if len(descs) != 2 {
		t.Fatalf("got %d description paragraphs, want 2", len(descs))
	}
	if descs[1].Number != "2" {
		t.Errorf("descs[1].Number = %q, want 2 (from id)", descs[1].Number)
	}
}

// US grants (B1/B2) carry internal ids like num="p-0002" rather than printed ¶ numbers.
func TestParseDescriptionStructured_USGrantNotSourceNumbered(t *testing.T) {
	data := ParseAll(`<html><body><div itemprop="description">
  <div num="p-0002" class="description-paragraph">This application claims the benefit.</div>
</div></body></html>`)
	if len(data.DescriptionStructured) != 1 || data.DescriptionStructured[0].Number != "p-0002" {
		t.Fatalf("got %+v, want one paragraph numbered p-0002", data.DescriptionStructured)
	}
	if data.DescriptionSourceNumbered {
		t.Error("DescriptionSourceNumbered = true, want false for p-XXXX grant ids")
	}
}

// JP publications prefix each paragraph with a full-width 【０００１】 marker.
const jpDescriptionHTML = `<html><body>
<div itemprop="description">
  <div num="0001" class="description-paragraph">【０００１】本発明は装置に関する。</div>
</div>
</body></html>`

func TestParseDescriptionStructured_JPMarkerStripped(t *testing.T) {
	descs := ParseAll(jpDescriptionHTML).DescriptionStructured
	if len(descs) != 1 || descs[0].Text != "本発明は装置に関する。" {
		t.Errorf("got %+v, want one paragraph with 【０００１】 stripped", descs)
	}
}

// ── parseDescriptionStructuredTranslated ─────────────────────────────────────

const translatedDescriptionHTML = `<html><body>
<div itemprop="description">
  <p>First paragraph in English. <span class="notranslate">첫 번째 단락 원문.</span></p>
  <p>   </p>
  <p>Second paragraph in English.</p>
</div>
</body></html>`

func TestParseDescriptionStructured_Translated(t *testing.T) {
	data := ParseAll(translatedDescriptionHTML)
	descs := data.DescriptionStructured

	// Empty paragraph stripped; two non-empty paragraphs remain.
	if len(descs) != 2 {
		t.Fatalf("got %d description paragraphs, want 2", len(descs))
	}
	// Sequential numbering starting at "1".
	if descs[0].Number != "1" {
		t.Errorf("descs[0].Number = %q, want 1", descs[0].Number)
	}
	if descs[1].Number != "2" {
		t.Errorf("descs[1].Number = %q, want 2", descs[1].Number)
	}
	// Original-language text stripped.
	if strings.Contains(descs[0].Text, "원문") {
		t.Errorf("descs[0].Text should not contain original-language text; got %q", descs[0].Text)
	}
	if !strings.Contains(descs[0].Text, "First paragraph") {
		t.Errorf("descs[0].Text should contain English text; got %q", descs[0].Text)
	}
	if data.DescriptionSourceNumbered {
		t.Error("DescriptionSourceNumbered = true, want false for sequentially numbered translated paragraphs")
	}
	// Translated paragraphs have no ID (sequential-only numbering).
	if descs[0].ID != "" {
		t.Errorf("descs[0].ID = %q, want empty for translated paragraphs", descs[0].ID)
	}
}

// Real /en translated markup: the English translation sits inside span.notranslate,
// after the original in span.google-src-text, under a class-less <description>.
const translatedNestedDescriptionHTML = `<html><body>
<section itemprop="description">
<h2>Description</h2>
<aside>Translated from <span itemprop="translatedLanguage">Japanese</span></aside>
<div itemprop="content" html><description lang="EN" load-source="google">
<technical-field>
  <p><span class="notranslate"> <span class="google-src-text">本発明は装置に関する。</span>
  The present invention relates to a device.</span></p>
  <p><span class="notranslate"> <span class="google-src-text">背景。</span>Background text.</span></p>
</technical-field>
</description></div>
</section>
</body></html>`

func TestParseDescription_TranslatedNested(t *testing.T) {
	data := ParseAll(translatedNestedDescriptionHTML)
	if data.Description != "The present invention relates to a device. Background text." {
		t.Errorf("Description = %q, want English text only (no heading, label, or original)", data.Description)
	}
	descs := data.DescriptionStructured
	if len(descs) != 2 || descs[0].Text != "The present invention relates to a device." {
		t.Errorf("DescriptionStructured = %+v, want 2 English paragraphs", descs)
	}
}

// KR /en translated pages keep the source ¶ number on each <p num="…">.
func TestParseDescriptionStructured_TranslatedKeepsSourceNumbers(t *testing.T) {
	data := ParseAll(`<html><body><section itemprop="description"><div itemprop="content">
<p num="0001"><span class="notranslate"><span class="google-src-text">원문1</span>First.</span></p>
<p num="0002"><span class="notranslate"><span class="google-src-text">원문2</span>Second.</span></p>
</div></section></body></html>`)
	descs := data.DescriptionStructured
	if len(descs) != 2 || descs[1].Number != "2" || descs[1].Text != "Second." {
		t.Fatalf("got %+v, want 2 paragraphs with source numbers", descs)
	}
	if !data.DescriptionSourceNumbered {
		t.Error("DescriptionSourceNumbered = false, want true when every <p> has a numeric num")
	}
}

// ── parseDescriptionSections ─────────────────────────────────────────────────

// KR-style native page: section tags wrap div.description-paragraph[num], as
// preserved verbatim by Google Patents from the original KIPO XML.
const krNativeSectionsHTML = `<html><body>
<div itemprop="description">
  <div class="description">
    <invention-title>발명의 명칭</invention-title>
    <technical-field>
      <div num="0001" class="description-paragraph">본 발명은 기술분야에 관한 것이다.</div>
    </technical-field>
    <background-art>
      <div num="0002" class="description-paragraph">배경기술 설명이다.</div>
      <div num="0003" class="description-paragraph">   </div>
    </background-art>
    <summary-of-invention>
      <div num="0004" class="description-paragraph">발명의 내용이다.</div>
    </summary-of-invention>
  </div>
</div>
</body></html>`

func TestParseDescriptionSections_Native(t *testing.T) {
	data := ParseAll(krNativeSectionsHTML)
	if data.DescriptionSections == nil {
		t.Fatal("DescriptionSections is nil, want populated")
	}
	sec := data.DescriptionSections

	if len(sec.TechnicalField) != 1 {
		t.Fatalf("TechnicalField len = %d, want 1", len(sec.TechnicalField))
	}
	if sec.TechnicalField[0].Number != "1" {
		t.Errorf("TechnicalField[0].Number = %q, want 1", sec.TechnicalField[0].Number)
	}

	// Whitespace-only paragraph 0003 stripped.
	if len(sec.BackgroundArt) != 1 {
		t.Fatalf("BackgroundArt len = %d, want 1", len(sec.BackgroundArt))
	}
	if sec.BackgroundArt[0].Number != "2" {
		t.Errorf("BackgroundArt[0].Number = %q, want 2", sec.BackgroundArt[0].Number)
	}

	if len(sec.SummaryOfInvention) != 1 {
		t.Fatalf("SummaryOfInvention len = %d, want 1", len(sec.SummaryOfInvention))
	}

	// Sections absent from source stay empty/omitted.
	if len(sec.DescriptionOfDrawings) != 0 {
		t.Errorf("DescriptionOfDrawings len = %d, want 0 (tag absent)", len(sec.DescriptionOfDrawings))
	}
	if len(sec.ReferenceSignsList) != 0 {
		t.Errorf("ReferenceSignsList len = %d, want 0 (tag absent)", len(sec.ReferenceSignsList))
	}
}

// KR-style /en translated page: section tags wrap p[num], with the original-language
// text nested inside span.notranslate > span.google-src-text (real Google Patents
// markup — removing google-src-text, not the outer notranslate, leaves the English
// translation intact).
const krTranslatedSectionsHTML = `<html><body>
<technical-field>
<p num="0001">
<span class="notranslate"> <span class="google-src-text">기술분야 원문</span>Technical field in English.</span>
</p>
</technical-field>
<background-art>
<p num="0002">
<span class="notranslate"> <span class="google-src-text">배경기술 원문</span>Background art in English.</span>
</p>
</background-art>
</body></html>`

func TestParseDescriptionSections_Translated(t *testing.T) {
	data := ParseAll(krTranslatedSectionsHTML)
	if data.DescriptionSections == nil {
		t.Fatal("DescriptionSections is nil, want populated")
	}
	sec := data.DescriptionSections

	if len(sec.TechnicalField) != 1 {
		t.Fatalf("TechnicalField len = %d, want 1", len(sec.TechnicalField))
	}
	if strings.Contains(sec.TechnicalField[0].Text, "원문") {
		t.Errorf("TechnicalField[0].Text should not contain original-language text; got %q", sec.TechnicalField[0].Text)
	}
	if !strings.Contains(sec.TechnicalField[0].Text, "Technical field in English") {
		t.Errorf("TechnicalField[0].Text should contain English text; got %q", sec.TechnicalField[0].Text)
	}

	if len(sec.BackgroundArt) != 1 {
		t.Fatalf("BackgroundArt len = %d, want 1", len(sec.BackgroundArt))
	}
	if !strings.Contains(sec.BackgroundArt[0].Text, "Background art in English") {
		t.Errorf("BackgroundArt[0].Text = %q, want to contain English text", sec.BackgroundArt[0].Text)
	}
}

func TestParseDescriptionSections_AbsentWithoutHeadingsOrTags(t *testing.T) {
	data := ParseAll(nativeDescriptionHTML)
	if data.DescriptionSections != nil {
		t.Errorf("DescriptionSections = %+v, want nil when the page has no headings or section tags", data.DescriptionSections)
	}
}

// ── translated abstract fallback ──────────────────────────────────────────────

const translatedAbstractHTML = `<html><head>
<meta name="description" content="A device for performing novel operations.">
</head><body>
<section itemprop="abstract">
  <div class="abstract">
    <span class="notranslate">원래 초록 내용</span>
  </div>
</section>
</body></html>`

func TestParseAbstract_Translated_FallsBackToMeta(t *testing.T) {
	data := ParseAll(translatedAbstractHTML)

	if data.Abstract == "" {
		t.Fatal("abstract should not be empty for translated page")
	}
	if strings.Contains(data.Abstract, "원래") {
		t.Errorf("abstract should not contain original-language text; got %q", data.Abstract)
	}
	if !strings.Contains(data.Abstract, "novel operations") {
		t.Errorf("abstract should contain meta description text; got %q", data.Abstract)
	}
}

// ── empty HTML edge cases ─────────────────────────────────────────────────────

func TestParseClaimsStructured_EmptyHTML(t *testing.T) {
	data := ParseAll("<html><body></body></html>")
	if data.ClaimsStructured == nil {
		// nil is fine — consistent with no claims found
		return
	}
	if len(data.ClaimsStructured) != 0 {
		t.Errorf("expected 0 structured claims for empty HTML, got %d", len(data.ClaimsStructured))
	}
}

func TestParseDescriptionStructured_EmptyHTML(t *testing.T) {
	data := ParseAll("<html><body></body></html>")
	if len(data.DescriptionStructured) != 0 {
		t.Errorf("expected 0 description paragraphs for empty HTML, got %d", len(data.DescriptionStructured))
	}
}

// ── priority_date / events ────────────────────────────────────────────────────

// The metadata block's priority date must win over the priorityDate cells of the
// citation and family tables that follow it.
const priorityEventsHTML = `<html><body>
<dl>
  <dt>Priority date</dt>
  <dd><time itemprop="priorityDate" datetime="2005-12-09">2005-12-09</time></dd>
  <dd itemprop="events" itemscope repeat>
    <time itemprop="date" datetime="2005-12-09">2005-12-09</time>
    <span itemprop="title">Priority to US74898805P</span>
    <span itemprop="type">priority</span>
  </dd>
  <dd itemprop="events" itemscope repeat>
    <time itemprop="date" datetime="2017-02-28">2017-02-28</time>
    <span itemprop="title">Publication of US9584453B2</span>
    <span itemprop="type">publication</span>
    <span itemprop="documentId">patent/US9584453B2/en</span>
  </dd>
  <dd itemprop="events" itemscope repeat>
    <time itemprop="date">Status</time>
    <span itemprop="title">Active</span>
    <span itemprop="type">legal-status</span>
    <span itemprop="current" content="true" bool>Current</span>
  </dd>
</dl>
<table><tr itemprop="backwardReferencesOrig">
  <td><span itemprop="publicationNumber">US6000000A</span></td>
  <td itemprop="priorityDate">1990-01-01</td>
</tr></table>
</body></html>`

func TestParsePriorityDate(t *testing.T) {
	data := ParseAll(priorityEventsHTML)
	if data.PriorityDate != "2005-12-09" {
		t.Errorf("PriorityDate = %q, want 2005-12-09", data.PriorityDate)
	}
	if got := data.BackwardCitations[0].PriorityDate; got != "1990-01-01" {
		t.Errorf("citation PriorityDate = %q, want 1990-01-01", got)
	}
}

func TestParseEvents(t *testing.T) {
	want := []Event{
		{Date: "2005-12-09", Type: "priority", Title: "Priority to US74898805P"},
		{Date: "2017-02-28", Type: "publication", Title: "Publication of US9584453B2", PublicationNumber: "US9584453B2"},
		{Type: "legal-status", Title: "Active", Current: true},
	}
	got := ParseAll(priorityEventsHTML).Events
	if len(got) != len(want) {
		t.Fatalf("got %d events, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("event %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}

func TestParsePriorityDate_Absent(t *testing.T) {
	data := ParseAll(`<html><body><table><tr itemprop="backwardReferencesOrig"><td itemprop="priorityDate">1990-01-01</td></tr></table></body></html>`)
	if data.PriorityDate != "" {
		t.Errorf("PriorityDate = %q, want empty", data.PriorityDate)
	}
}

// ── empty-field causes (R9) ───────────────────────────────────────────────────

// WIPO OCR pages put bare <claim num> elements (no class) directly in div.claims.
func TestParseClaims_WOOCR(t *testing.T) {
	data := ParseAll(`<html><body><section itemprop="claims"><div itemprop="content">
<div lang="EN" load-source="WIPO-OCR" class="claims ocr">
  <claim id="clm-0001" num="1"><div class="claim-text">1. A method comprising a step.</div></claim>
  <claim id="clm-0002" num="2"><div class="claim-text">2. The method of claim 1, further comprising another step.</div></claim>
</div></div></section></body></html>`)
	if len(data.Claims) != 2 || data.Claims[0] != "1. A method comprising a step." {
		t.Errorf("Claims = %q, want 2 claims", data.Claims)
	}
	if len(data.ClaimsStructured) != 2 || data.ClaimsStructured[1].Number != "2" {
		t.Errorf("ClaimsStructured = %+v, want 2 numbered claims", data.ClaimsStructured)
	}
}

// Paragraphs with neither num nor id are numbered sequentially.
func TestParseDescriptionStructured_Unnumbered(t *testing.T) {
	data := ParseAll(`<html><body><section itemprop="description"><div itemprop="content">
<div class="description"><heading>FIELD OF THE INVENTION</heading>
<div class="description-paragraph">First.</div>
<div class="description-paragraph">Second.</div>
</div></div></section></body></html>`)
	d := data.DescriptionStructured
	if len(d) != 2 || d[0].Number != "1" || d[1].Text != "Second." {
		t.Errorf("DescriptionStructured = %+v, want 2 sequential paragraphs", d)
	}
	if data.DescriptionSourceNumbered {
		t.Error("DescriptionSourceNumbered = true, want false")
	}
}

// Event rows carry <span itemprop="description">; they are not the description.
func TestParseDescription_IgnoresEventSpans(t *testing.T) {
	data := ParseAll(`<html><body><dl><dd itemprop="events">
<span itemprop="type">reassignment</span><span itemprop="title">Assigned</span>
<span itemprop="description" repeat>ASSIGNMENT OF ASSIGNORS INTEREST</span>
</dd></dl></body></html>`)
	if data.Description != "" {
		t.Errorf("Description = %q, want empty", data.Description)
	}
	if data.SectionsPresent["description"] {
		t.Error(`SectionsPresent["description"] = true for an event span`)
	}
}

func TestParseSectionsPresent(t *testing.T) {
	data := ParseAll(`<html><body>
<section itemprop="abstract"></section>
<section itemprop="claims"></section>
<h2>Patent Citations (3)</h2>
<h2>Cited By (0)</h2>
<h2>Non-Patent Citations (1)</h2>
</body></html>`)
	want := map[string]bool{"abstract": true, "claims": true, "backward_citations": true, "non_patent_citations": true}
	if len(data.SectionsPresent) != len(want) {
		t.Errorf("SectionsPresent = %v, want %v", data.SectionsPresent, want)
	}
	for k := range want {
		if !data.SectionsPresent[k] {
			t.Errorf("SectionsPresent[%q] = false", k)
		}
	}
}

// ── description_sections from headings (US/EP) ────────────────────────────────

// US pages can wrap BACKGROUND and SUMMARY in one <summary-of-invention> tag
// (US20020048169A1), so the headings decide the section, not the tags.
const usHeadingSectionsHTML = `<html><head>
<link rel="canonical" href="https://patents.google.com/patent/US20020048169A1/en">
</head><body><section itemprop="description"><div itemprop="content">
<div class="description"><ul>
<div class="description-paragraph" num="0001">This application claims the benefit of Ser. No. 1.</div>
<heading>CROSS-REFERENCE TO RELATED APPLICATIONS</heading>
<div class="description-paragraph" num="0002">Related application text.</div>
<summary-of-invention>
<heading>BACKGROUND OF THE INVENTION</heading>
<heading>1. Field</heading>
<div class="description-paragraph" num="0003">The disclosure relates to lamps.</div>
<heading>2. Description of Related of Art</heading>
<div class="description-paragraph" num="0004">Lamps are known.</div>
<heading>SUMMARY OF THE INVENTION</heading>
<div class="description-paragraph" num="0005">A lamp is provided.</div>
</summary-of-invention>
<description-of-drawings>
<heading>BRIEF DESCRIPTION OF DRAWINGS</heading>
<div class="description-paragraph" num="0006">FIG. 1 shows a lamp.</div>
</description-of-drawings>
<heading>DETAILED DESCRIPTION OF THE DRAWINGS</heading>
<div class="description-paragraph" num="0007">The lamp 10 has a bulb 12.</div>
<heading>Example 1</heading>
<div class="description-paragraph" num="0008">In example 1 the bulb is red.</div>
<heading>LIST OF NUMERICAL REFERENCES</heading>
<div class="description-paragraph" num="0009">10 lamp</div>
</ul></div></div></section></body></html>`

func sectionNumbers(paras []StructuredDescription) string {
	var nums []string
	for _, p := range paras {
		nums = append(nums, p.Number)
	}
	return strings.Join(nums, ",")
}

func TestParseDescriptionSections_USHeadings(t *testing.T) {
	data := ParseAll(usHeadingSectionsHTML)
	sec := data.DescriptionSections
	if sec == nil {
		t.Fatal("DescriptionSections = nil")
	}
	for _, c := range []struct {
		name, got, want string
	}{
		{"other", sectionNumbers(sec.Other), "1"},
		{"cross-reference", sectionNumbers(sec.CrossReference), "2"},
		{"technical-field", sectionNumbers(sec.TechnicalField), "3"},
		{"background-art", sectionNumbers(sec.BackgroundArt), "4"},
		{"summary-of-invention", sectionNumbers(sec.SummaryOfInvention), "5"},
		{"description-of-drawings", sectionNumbers(sec.DescriptionOfDrawings), "6"},
		{"description-of-embodiments", sectionNumbers(sec.DescriptionOfEmbodiments), "7,8"},
		{"reference-signs-list", sectionNumbers(sec.ReferenceSignsList), "9"},
	} {
		if c.got != c.want {
			t.Errorf("%s = [%s], want [%s]", c.name, c.got, c.want)
		}
	}
	if h := data.DescriptionHeadings[2]; strings.Join(h, "|") != "BACKGROUND OF THE INVENTION|1. Field" {
		t.Errorf("DescriptionHeadings[2] = %q", h)
	}
}

// EP pages print a bare DESCRIPTION heading before the detailed description; at the top
// of a page it is only a title.
func TestParseDescriptionSections_EPBareDescription(t *testing.T) {
	data := ParseAll(`<html><body><section itemprop="description"><div itemprop="content">
<heading>DESCRIPTION</heading>
<div class="description-paragraph" id="0001">Intro.</div>
<heading>BACKGROUND</heading>
<div class="description-paragraph" id="0002">Known art.</div>
<heading>BRIEF DESCRIPTION OF THE DRAWINGS</heading>
<div class="description-paragraph" id="0003">FIG. 1 is a view.</div>
<heading>DESCRIPTION</heading>
<div class="description-paragraph" id="0004">The device.</div>
</div></section></body></html>`)
	sec := data.DescriptionSections
	if sec == nil || sectionNumbers(sec.Other) != "1" || sectionNumbers(sec.BackgroundArt) != "2" ||
		sectionNumbers(sec.DescriptionOfEmbodiments) != "4" {
		t.Errorf("DescriptionSections = %+v", sec)
	}
}

// Machine-translated CN pages print headings as short paragraphs in any case.
func TestParseDescriptionSections_HeadingParagraphs(t *testing.T) {
	data := ParseAll(`<html><body><section itemprop="description"><div itemprop="content">
<div class="description-paragraph" num="0001">technical field</div>
<div class="description-paragraph" num="0002">The invention relates to screens.</div>
<div class="description-paragraph" num="0003">Background technique</div>
<div class="description-paragraph" num="0004">Screens are known.</div>
<div class="description-paragraph" num="0005">Detailed ways</div>
<div class="description-paragraph" num="0006">The screen 1.</div>
</div></section></body></html>`)
	sec := data.DescriptionSections
	if sec == nil || sectionNumbers(sec.TechnicalField) != "2" || sectionNumbers(sec.BackgroundArt) != "4" ||
		sectionNumbers(sec.DescriptionOfEmbodiments) != "6" || len(sec.Other) != 0 {
		t.Errorf("DescriptionSections = %+v", sec)
	}
}

func TestClassifyHeading(t *testing.T) {
	for heading, want := range map[string]string{
		"CROSS-REFERENCE TO RELATED APPLICATION(S)":        "cross-reference",
		"[TECHNICAL FIELD]":                                "technical-field",
		"FIELD OF THE INVENTION":                           "technical-field",
		"2. DESCRIPTION OF THE RELATED ART":                "background-art",
		"STATE OF THE ART":                                 "background-art",
		"Description of the Conventional Art":              "background-art",
		"SOLUTION TO PROBLEM":                              "summary-of-invention",
		"BRIEF DESCRIPTION OF THE DRAWING":                 "description-of-drawings",
		"DESCRIPTION OF THE FIGURES":                       "description-of-drawings",
		"DETAILED DESCRIPTION OF THE DRAWINGS":             "description-of-embodiments",
		"DESCRIPTION OF SPECIFIC EMBODIMENTS":              "description-of-embodiments",
		"MODE FOR THE INVENTION":                           "description-of-embodiments",
		"REFERENCE SIGNS LIST":                             "reference-signs-list",
		"EXAMPLE 1":                                        "",
		"CONCLUSION":                                       "",
		"Field effect transistors are used in this device": "",
	} {
		if got := classifyHeading(heading, true); got != want {
			t.Errorf("classifyHeading(%q) = %q, want %q", heading, got, want)
		}
	}
}

// ── family (R5) ───────────────────────────────────────────────────────────────

func TestParseFamily(t *testing.T) {
	data := ParseAll(`<html><body>
<section itemprop="family" itemscope><h1>Family</h1><h2>ID=38442005</h2>
<h2>Family Applications (2)</h2></section>
<ul><li itemprop="application"><span itemprop="applicationNumber">US12/127,343</span></li>
<li itemprop="application"><span itemprop="applicationNumber">EP16720012.0A</span></li>
<li itemprop="application"><span itemprop="applicationNumber">PCT/US2010/034433</span></li></ul>
<table><tr itemprop="docdbFamily"><td><a href="/patent/US20130298046A1/en"><span itemprop="publicationNumber">US20130298046A1</span></a></td></tr></table>
</body></html>`)
	if data.FamilyID != "38442005" {
		t.Errorf("FamilyID = %q, want 38442005", data.FamilyID)
	}
	var got []string
	for _, a := range data.FamilyApplications {
		got = append(got, a.ApplicationNumberNormalized)
	}
	if want := "US12127343,EP167200120,PCT/US2010/034433"; strings.Join(got, ",") != want {
		t.Errorf("normalized = %v, want %s", got, want)
	}
	if len(data.FamilyPublications) != 1 || data.FamilyPublications[0] != "US20130298046A1" {
		t.Errorf("FamilyPublications = %v", data.FamilyPublications)
	}
}

// Application-level tables (US9584453B2 layout). The family section's own application
// rows must not be picked up.
const relatedAppsHTML = `<html><head>
<meta name="citation_patent_application_number" content="US:13/941,354">
</head><body>
<section itemprop="application" itemscope>
<table>
<tr itemprop="appsClaimingPriority"><td><span itemprop="applicationNumber">US11/637,316</span>
  <a href="/patent/US20070168529A1/en"><span itemprop="representativePublication">US20070168529A1</span></a></td>
  <td itemprop="priorityDate">2005-12-09</td><td itemprop="filingDate">2006-12-11</td><td itemprop="title">Contact list display
  system and method</td></tr>
<tr itemprop="appsClaimingPriority"><td><span itemprop="applicationNumber">US74898805P</span></td>
  <td itemprop="priorityDate">2005-12-09</td><td itemprop="filingDate">2005-12-09</td><td itemprop="title"></td></tr>
<tr itemprop="appsClaimingPriority"><td><span itemprop="applicationNumber">US13/941,354</span>
  <a href="/patent/US9584453B2/en"><span itemprop="representativePublication">US9584453B2</span></a></td>
  <td itemprop="priorityDate">2005-12-09</td><td itemprop="filingDate">2013-07-12</td><td itemprop="title">Contact list</td></tr>
<tr itemprop="appsClaimingPriority"><td><span itemprop="applicationNumber">US12/774,700</span>
  <a href="/patent/US8510395B2/en"><span itemprop="representativePublication">US8510395B2</span></a></td>
  <td itemprop="priorityDate">2005-12-09</td><td itemprop="filingDate">2010-05-05</td><td itemprop="title">Contact list display system and method</td></tr>
</table>
<table>
<tr itemprop="parentApps"><td><span itemprop="applicationNumber">US12/774,700</span>
  <span itemprop="relationType">Continuation</span>
  <a href="/patent/US8510395B2/en"><span itemprop="representativePublication">US8510395B2</span></a></td>
  <td itemprop="priorityDate">2005-12-09</td><td itemprop="filingDate">2010-05-05</td><td itemprop="title">Contact list display system and method</td></tr>
<tr itemprop="parentApps"><td><span itemprop="applicationNumber">US12/774,700</span>
  <span itemprop="relationType">Continuation-In-Part</span></td></tr>
</table>
<table>
<tr itemprop="childApps"><td><span itemprop="applicationNumber">US15/369,112</span>
  <span itemprop="relationType">Continuation</span></td>
  <td itemprop="priorityDate">2005-12-09</td><td itemprop="filingDate">2016-12-05</td><td itemprop="title">Contact list aggregation and display</td></tr>
</table>
</section>
<section itemprop="family" itemscope>
<table><tr itemprop="parentApps"><td><span itemprop="applicationNumber">US99/999,999</span></td></tr>
<tr itemprop="appsClaimingPriority"><td><span itemprop="applicationNumber">US98/999,999</span></td></tr></table>
</section>
</body></html>`

func TestParseRelatedApplications(t *testing.T) {
	data := ParseAll(relatedAppsHTML)

	// The repeated parent row is merged into the first; the family section is ignored.
	wantParent := []RelatedApplication{{
		ApplicationNumber: "US12/774,700", ApplicationNumberNormalized: "US12774700", RelationType: "Continuation",
		PublicationNumber: "US8510395B2", PriorityDate: "2005-12-09", FilingDate: "2010-05-05",
		Title: "Contact list display system and method",
	}}
	if len(data.ParentApplications) != 1 || data.ParentApplications[0] != wantParent[0] {
		t.Errorf("ParentApplications = %+v, want %+v", data.ParentApplications, wantParent)
	}

	// No publication: publication_number stays empty.
	if len(data.ChildApplications) != 1 || data.ChildApplications[0].PublicationNumber != "" ||
		data.ChildApplications[0].ApplicationNumberNormalized != "US15369112" || data.ChildApplications[0].RelationType != "Continuation" {
		t.Errorf("ChildApplications = %+v", data.ChildApplications)
	}

	// Priority chain: the target itself is dropped, rows ordered by filing date.
	var got []string
	for _, a := range data.PriorityClaims {
		got = append(got, a.ApplicationNumber)
		if a.RelationType != "" {
			t.Errorf("priority claim %s has relation_type %q", a.ApplicationNumber, a.RelationType)
		}
	}
	if want := "US74898805P,US11/637,316,US12/774,700"; strings.Join(got, ",") != want {
		t.Errorf("PriorityClaims = %v, want %s", got, want)
	}
	if pc := data.PriorityClaims[1]; pc.Title != "Contact list display system and method" || pc.PublicationNumber != "US20070168529A1" {
		t.Errorf("PriorityClaims[1] = %+v", pc)
	}
}

// Rows for the same application in two notations are merged, filling empty fields.
func TestParseRelatedApplications_MergeSameNormalized(t *testing.T) {
	data := ParseAll(`<html><body><section itemprop="application"><table>
<tr itemprop="appsClaimingPriority"><td><span itemprop="applicationNumber">KR10-2019-0056251</span></td><td itemprop="filingDate">2019-05-14</td></tr>
<tr itemprop="appsClaimingPriority"><td><span itemprop="applicationNumber">KR1020190056251A</span>
  <span itemprop="representativePublication">KR102252572B1</span></td><td itemprop="filingDate">2019-05-14</td></tr>
</table></section></body></html>`)
	if len(data.PriorityClaims) != 1 || data.PriorityClaims[0].ApplicationNumber != "KR10-2019-0056251" ||
		data.PriorityClaims[0].PublicationNumber != "KR102252572B1" {
		t.Errorf("PriorityClaims = %+v", data.PriorityClaims)
	}
}

func TestParseSimilarDocuments_RankAndIsPatent(t *testing.T) {
	data := ParseAll(`<html><body><table><tbody>
<tr itemprop="similarDocuments"><td><meta itemprop="isPatent" content="true"><a href="/patent/US11012393B2/en"><span itemprop="publicationNumber">US11012393B2</span></a></td>
<td><time itemprop="publicationDate" datetime="2021-05-18">2021-05-18</time></td><td itemprop="title">Contact list</td></tr>
<tr itemprop="similarDocuments"><td><meta itemprop="isPatent" content="false"><meta itemprop="scholarID" content="1842181745252889458"><span itemprop="scholarAuthors">Zuo C</span></td>
<td><time itemprop="publicationDate">2017</time></td><td itemprop="title">Phase microscopy</td></tr>
</tbody></table></body></html>`)
	got := data.SimilarDocuments
	if len(got) != 2 {
		t.Fatalf("got %d similar documents", len(got))
	}
	if got[0].Rank != 1 || !got[0].IsPatent || got[0].PublicationNumber != "US11012393B2" {
		t.Errorf("patent entry = %+v", got[0])
	}
	if got[1].Rank != 2 || got[1].IsPatent || got[1].ScholarID != "1842181745252889458" {
		t.Errorf("scholar entry = %+v", got[1])
	}
}

// ── parseCPCStructured ────────────────────────────────────────────────────────

// Classification markup as on US9584453B2: each chain runs section → leaf, and a
// code can be a leaf in one chain and a parent in another (G06Q10/10).
const cpcHTML = `<html><body><ul>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">H04L51/16</span>&mdash;<span itemprop="Description"></span>
  <meta itemprop="Leaf" content="true"><meta itemprop="FirstCode" content="true"><meta itemprop="IsCPC" content="true">
</li>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">G</span>&mdash;<span itemprop="Description">PHYSICS</span> <meta itemprop="IsCPC" content="true">
</li>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">G06Q</span>&mdash;<span itemprop="Description">INFORMATION AND COMMUNICATION TECHNOLOGY [ICT]</span> <meta itemprop="IsCPC" content="true">
</li>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">G06Q10/00</span>&mdash;<span itemprop="Description">Administration; Management</span> <meta itemprop="IsCPC" content="true">
</li>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">G06Q10/10</span>&mdash;<span itemprop="Description">Office automation;
      Time management</span> <meta itemprop="Leaf" content="true"><meta itemprop="IsCPC" content="true">
</li>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">G06Q10/00</span>&mdash;<span itemprop="Description">Administration; Management</span> <meta itemprop="IsCPC" content="true">
</li>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">G06Q10/10</span>&mdash;<span itemprop="Description">Office automation; Time management</span> <meta itemprop="IsCPC" content="true">
</li>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">G06Q10/107</span>&mdash;<span itemprop="Description">Computer-aided management of electronic mailing [e-mailing]</span>
  <meta itemprop="Leaf" content="true"><meta itemprop="IsCPC" content="true">
</li>
<li itemprop="classifications" itemscope repeat>
  <span itemprop="Code">G06F17/30</span>&mdash;<span itemprop="Description">IPC only</span> <meta itemprop="Leaf" content="true">
</li>
</ul></body></html>`

func TestParseCPCStructured(t *testing.T) {
	data := ParseAll(cpcHTML)
	want := []CPCClassification{
		{Code: "H04L51/16", Description: "", Leaf: true, First: true},
		{Code: "G06Q10/00", Description: "Administration; Management"},
		{Code: "G06Q10/10", Description: "Office automation; Time management", Leaf: true},
		{Code: "G06Q10/107", Description: "Computer-aided management of electronic mailing [e-mailing]", Leaf: true},
	}
	got := data.CPCStructured
	if len(got) != len(want) {
		t.Fatalf("got %d entries, want %d: %+v", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("entry %d = %+v, want %+v", i, got[i], want[i])
		}
	}
	// Same codes, same order as cpc_codes.
	if strings.Join(data.CPCCodes, ",") != "H04L51/16,G06Q10/00,G06Q10/10,G06Q10/107" {
		t.Errorf("cpc_codes = %v", data.CPCCodes)
	}
}
