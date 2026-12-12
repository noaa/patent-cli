---
name: google-patent-cli
description: gp-cli — Rules and constraints for using the Google Patents CLI as an AI agent tool
---

# gp-cli — AI Agent Usage Guide

`gp-cli` is a CLI tool that retrieves structured patent metadata from Google Patents.
This document describes the rules for AI coding agents to use this tool correctly.

---

## Core Usage Patterns

```sh
# Single lookup
gp-cli lookup US12514139B2
gp-cli lookup US12514139B2 --format text
gp-cli lookup US12514139B2 --fields title,assignee,claims
gp-cli lookup KR102345678B1 --language en --fields title,claims_structured

# Description for LLM input: one "[0012] text" line per paragraph (printed ¶ numbers)
gp-cli lookup US20090152362A1 --field description --description-format numbered

# Read a long description by excerpt: only the claims/paragraphs containing the terms
gp-cli lookup US8725880B2 --find "session*|connect*" --find "server" --context 1 --format text

# Batch lookup (--input-file)
gp-cli lookup --input-file patents.txt --format tsv --output-dir ./results
gp-cli lookup --input-file pool.txt --output-dir ./docs --skip-existing --require title,claims,description
```

---

## JSON Response Structure — Required Parsing Path

`gp-cli lookup` JSON output always uses an **envelope** structure.
Access `.results.claims_structured`, not `.claims_structured` directly.

```json
{
  "ok": true,
  "results": {
    "title": "...",
    "assignee": "...",
    "claims_structured": [ ... ],
    ...
  },
  "_warnings": [ ... ]   // data quality warnings; key omitted entirely when absent
}
```

```sh
# jq examples
gp-cli lookup US12514139B2 | jq '.results.title'
gp-cli lookup US12514139B2 --fields claims_structured | jq '.results.claims_structured[] | select(.type == "independent")'
```


For a single patent, `family_id` and `family_applications[].application_number_normalized`
(same form as `application_number`, e.g. `US12127343`) identify family members
without extra requests.

---

## Exit Code Handling

| Code | Meaning | Agent behavior |
|------|---------|----------------|
| 0 | Success | Continue normally |
| 1 | General error | Diagnose cause, retry or abort |
| 4 | NOT_FOUND | **Do not abort the script** — treat as a natural "no data" and move to the next item |
| 6 | Server error / bot-block | Stop; wait at least 5 minutes, then rerun the same command with `--skip-existing` |

Error JSON is always written to **stderr**. Stdout is always clean — safe to pipe.

```sh
# Pattern for handling exit 4 as a skip in manual loops
while IFS= read -r pn; do
  gp-cli lookup "$pn" --format tsv --no-header >> results.tsv 2>>errors.log || true
done < patents.txt
```

---

## Request Pacing and Bot-Block Handling

**Request pacing is automatic — there is no delay option.** Every Google Patents
page request (`lookup`, MCP `patent_lookup`)
waits a random 1500–2500 ms first, including the first request, so manual shell
loops are paced too. Do not pass `--delay` or `--timeout`; those flags do not exist
and fail with `unknown flag`. Only the user can change the interval, via
`delay_ms` in the config file.

```sh
# Recommended bulk collection: restartable and self-checking
gp-cli lookup --input-file pool.txt --output-dir ./docs \
  --skip-existing --require title,claims,description

# Manual loops are also paced automatically
while IFS= read -r pn; do
  gp-cli lookup "$pn" --output-dir ./out
done < patents.txt
```

- `--skip-existing` (requires `--output-dir`): skips patents whose output file already exists, so rerunning the same command resumes an interrupted run.
- `--require f1,f2`: a patent with any listed field empty fails with `MISSING_FIELDS` on stderr; nothing is written, failures are listed at the end, exit 1.

When a bot-block occurs (exit 6, `SERVER_ERROR`):
1. Bulk runs (`--input-file`) stop by themselves and list the unprocessed patents — do not keep sending requests
2. Wait at least 5 minutes
3. Rerun the same command with `--skip-existing` (lookup with `--output-dir`) to continue where it stopped

---

## `--description-format` (LLM input)

`lookup --description-format flat|paragraphs|numbered` (MCP: `description_format`)
controls how `description` is rendered:

| Value | Output |
|-------|--------|
| `flat` | Single-line text (default) |
| `paragraphs` | One paragraph per line |
| `numbered` | `[0012] text` per line, using the printed ¶ numbers — lets an LLM cite locations by the source paragraph number |

- Sources without printed ¶ numbers (US grants, JP translated pages) get `[P001]`, `[P002]`, … and a `DESCRIPTION_NO_SOURCE_NUMBERS` warning — these are not citable ¶ numbers.
- When no paragraphs parse, flat text is returned with `DESCRIPTION_NOT_SEGMENTED`.
- Not allowed with `--format tsv`.
- With `paragraphs`/`numbered`, source headings appear as `## HEADING` lines (e.g. `## BACKGROUND OF THE INVENTION`) before their first paragraph; paragraph lines are the ones not starting with `## `.

---

## `claims_structured` Constraints

### Support Matrix
| Condition | `type` / `depends_on` included |
|-----------|-------------------------------|
| US / EP native page | ✅ Included (`independent` / `dependent`, parent claim numbers) |
| `--language en` translated page | ❌ Text only — `type` and `depends_on` absent |
| KR / JP / CN etc. native (no translation) | ❌ Text only |

### Recommended Usage for Non-English Patents
```sh
# When using claims_structured with KR/JP/CN patents
gp-cli lookup KR102345678B1 --language en --fields claims_structured
```
- Querying a non-English patent without `--language en` will produce a `TRANSLATED_PAGE_NO_TYPE_INFO` warning.
- `type` and `depends_on` are always absent on translated pages — this is a limitation of Google Patents' source markup, not a tool bug.

### `_warnings` Codes
| Code | Meaning |
|------|---------|
| `TRANSLATED_PAGE_NO_TYPE_INFO` | Translated, non-English native, or WO OCR page — no dependency structure available |
| `SUSPICIOUSLY_SHORT_CLAIM_TEXT` | Claim text ≤ 20 chars — likely a translation artifact |
| `DESCRIPTION_NO_SOURCE_NUMBERS` | `numbered` description uses `[P001]`… because the source has no printed ¶ numbers |
| `DESCRIPTION_NOT_SEGMENTED` | `paragraphs`/`numbered` requested but no paragraphs parsed; flat text returned |
| `SECTION_PRESENT_BUT_EMPTY` | Any output field: the page has the section but 0 items parsed — a parse failure, not missing data. Report it instead of concluding the patent has no claims/citations |

---

## `--input-file` Format

```
# Comments are ignored
US9735861B2
EP3123456B1
KR102345678B1   # inline comments are NOT supported — entire line is treated as the patent number
JP6789012B2

CN109876543B
```

- Blank lines are ignored
- Lines starting with `#` are ignored
- Inline comments are not supported — the entire line is treated as a patent number

---

## Bulk Mode Output (TSV)

When collecting multiple patents into a TSV file:

```sh
# With --input-file: header is managed automatically (first row only)
gp-cli lookup --input-file patents.txt --format tsv --output-dir ./results
# Each patent saved separately: results/US9735861B2.tsv, ...

# Aggregating to stdout (header managed automatically)
gp-cli lookup --input-file patents.txt --format tsv > family_summary.tsv
```

---

## Common Fields

```sh
gp-cli fields   # list all available fields
```

Frequently used fields: `title`, `assignee`, `abstract`, `claims`, `priority_date`,
`filing_date`, `publication_date`, `backward_citations`, `forward_citations`,
`family_id`, `family_applications`, `patent_url`

`priority_date` is the earliest priority date shown by Google Patents — it already
includes continuation parents and provisionals. Use it, not `filing_date`, as the
prior-art cutoff.

There is no top-level `legal_status` or `pdf_url` field. The current legal status
is the `events` entry with `current: true` and also appears inside
`family_applications` entries.

Opt-in structured fields (must be requested explicitly):
- `claims_structured` — per-claim number, type, dependency, and text
- `description_structured` — structured text of description paragraphs
- `description_sections` — description paragraphs grouped by section (`cross-reference`, `technical-field`, `background-art`, `summary-of-invention`, `description-of-drawings`, `description-of-embodiments`, `reference-signs-list`, `other`); KR uses KIPO section tags, US/EP are split at printed headings
- `events` — timeline `[{date, type, title, publication_number?, current?}]` (filing, publications, grant, reassignment, legal status, adjusted expiration)
- `parent_applications` / `child_applications` — direct parent / child applications `[{application_number, application_number_normalized, relation_type, publication_number?, priority_date, filing_date, title?}]`; `relation_type` is `Continuation`, `Continuation-In-Part`, `Division`, `Division-Into` or `A-371-Of-International`
- `priority_claims` — the whole priority chain (provisionals, grandparents, PCT, foreign priority) in the same schema without `relation_type`, the patent itself excluded, ordered by filing date. Use it rather than `parent_applications` to link a continuation chain
- `cpc_structured` — `cpc_codes` with descriptions `[{code, description, leaf?, first?}]`; `leaf` = codes assigned to the patent (others are their parent groups), `first` = Google's first-listed CPC. Descriptions are the codes' own titles (may be empty for old codes)
