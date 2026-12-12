---
name: patent-lookup
description: "Fetch Google Patents metadata by patent number with patent_lookup, and use gp-cli commands for bulk runs, excerpts, language translation, configuration, and updates."
metadata:
  author: area99
  version: 0.1.0
context: fork
agent: general-purpose
---

# Patent Lookup

Fetch patent metadata using the patent-cli MCP server. For operations that the
MCP server does not expose, run the `gp-cli` command directly.

## When to use

- User provides a patent number (US, EP, KR, JP, CN, GB, DE, WO, etc.)
- User asks for patent metadata or text: title, abstract, claims, assignee, filing date, publication date, citations, family applications, CPC codes, description, or patent URL
- User asks to process a file of patent numbers in bulk
- User asks to configure proxy, CA bundle, or request delay settings

## MCP tools

Call the `patent_lookup` tool from the `patent-cli` MCP server.

Parameters:
- `patent_id` (required): patent number, e.g. `US12514139B2`
- `language` (optional): `"en"` for machine translation of non-English patents
- `fields` (optional): comma-separated field names — omit for all fields, or specify only what's needed to minimize payload
- `description_format` (optional): `flat` (default), `paragraphs`, or `numbered` — see "Description format" below

Only these MCP tools are exposed:
- `patent_lookup`: fetch metadata and text fields
- `patent_fields`: list available field names

Use the CLI commands below for saved files, bulk runs and excerpts.

## Response structure

```json
{
  "ok": true,
  "results": { "title": "...", "assignee": "...", "claims": [...], ... },
  "_warnings": [...]
}
```

Access `.results.title`, not `.title` directly.

`_warnings` (omitted when empty) flags data quality issues for the returned
fields. `SECTION_PRESENT_BUT_EMPTY` means the page has the section but nothing
was parsed — a parse failure, not proof that the patent lacks claims or
citations.

## CLI commands

Use `gp-cli lookup` when the user needs shell output, saved files, TSV, a single
plain-text field, or bulk processing:

```sh
gp-cli lookup US12514139B2
gp-cli lookup US12514139B2 --format text
gp-cli lookup US12514139B2 --field title
gp-cli lookup US12514139B2 --fields title,assignee,filing_date
gp-cli lookup KR102355140B1 --language en
gp-cli lookup US12514139B2 --fields claims_structured,description_structured
gp-cli lookup US12514139B2 --output-dir ./output
gp-cli lookup US20090152362A1 --field description --description-format numbered
gp-cli lookup --input-file patents.txt --format tsv --output-dir ./results
gp-cli lookup --input-file pool.txt --output-dir ./docs --skip-existing --require title,claims,description
```

Use support commands when needed:

```sh
gp-cli fields
gp-cli configure
gp-cli update --check
gp-cli update
```

## CLI output and parsing

`gp-cli lookup` JSON output uses the same envelope structure as MCP output.
Read `.results.<field>`, not top-level fields.

```sh
gp-cli lookup US12514139B2 | jq '.results.title'
gp-cli lookup US12514139B2 --fields claims_structured | jq '.results.claims_structured[] | select(.type == "independent")'
```

Useful flags:
- `--format json|text|tsv`: JSON is the default; TSV is useful for spreadsheets.
- `--field FIELD`: return one field.
- `--fields A,B,C`: return a subset of fields.
- `--output-dir DIR`: save output files instead of printing to stdout.
- `--quiet`: suppress progress messages.
- `--minify`: compact JSON output.
- `--language en`: use Google machine translation for non-English patents.
- `--no-header`: omit TSV header when appending rows manually.
- `--description-format flat|paragraphs|numbered`: layout of `description` (not with `--format tsv`).
- `--skip-existing`: with `--output-dir`, skip patents whose output file already exists (resume a stopped run).
- `--require A,B`: fail a patent whose listed fields are empty (`MISSING_FIELDS`, nothing written, exit 1).

There is no `--delay` or `--timeout` flag; passing either fails with `unknown flag`.

## Description format

`--description-format numbered` (MCP `description_format: "numbered"`) is the
best layout for LLM input: one `[0012] text` line per paragraph, using the
printed ¶ numbers, so citations can point to the source paragraph.

- Sources without printed ¶ numbers (US grants, JP translated pages) are labelled
  `[P001]`, `[P002]`, … with a `DESCRIPTION_NO_SOURCE_NUMBERS` warning; these are
  not citable ¶ numbers.
- If no paragraphs parse, flat text is returned with `DESCRIPTION_NOT_SEGMENTED`.
- `paragraphs` gives one paragraph per line without numbers.
- In both, source headings appear as `## HEADING` lines (e.g. `## BACKGROUND OF THE INVENTION`) before their first paragraph.

`description_sections` (opt-in) groups the same paragraphs by section:
`cross-reference`, `technical-field`, `background-art`, `summary-of-invention`,
`description-of-drawings`, `description-of-embodiments`, `reference-signs-list`,
`other`. KR uses the KIPO section tags; US/EP are split at their printed headings.
Use it to drop background or related-application text from a long description.

## Output fields

Common metadata fields include `publication_number`, `application_number`,
`kind_code`, `country`, `title`, `abstract`, `inventors`, `assignee`,
`priority_date`, `filing_date`, `publication_date`, `cpc_codes`, `claims`,
`description`, `patent_url`, citation fields, `similar_documents`, `family_id`,
and `family_applications`.

`family_id` is shared by all publications of a family (other countries,
continuations). `family_applications[].application_number_normalized` uses the
same form as `application_number` (e.g. `US12127343`) for comparing application
numbers across patents.

`priority_date` is the earliest priority date Google Patents shows for the
patent; it already reaches back through continuation parents and provisionals,
so use it (not `filing_date`) as the prior-art cutoff.

`claims_structured`, `description_structured`, `description_sections`,
`events`, `parent_applications`, `child_applications`, `priority_claims`, and
`cpc_structured` are opt-in fields. Request them explicitly through `fields` in MCP or
`--fields` / `--field` in the CLI. `events` is the timeline
(`[{date, type, title, publication_number?, current?}]`): filing, publications,
grant, reassignments, legal status (`current: true` marks the current status),
and adjusted expiration.

`parent_applications` / `child_applications` list the direct parent / child
applications (`[{application_number, application_number_normalized,
relation_type, publication_number?, priority_date, filing_date, title?}]`;
`relation_type` is `Continuation`, `Continuation-In-Part`, `Division`,
`Division-Into`, or `A-371-Of-International`). `priority_claims` is the whole
priority chain (provisionals, grandparents, PCT, foreign priority) in the same
schema without `relation_type`, the patent itself excluded, ordered by filing
date — use it to link a continuation chain. Values are the Google Patents tables
as printed, not corrected.

`cpc_structured` is `cpc_codes` with descriptions (`[{code, description, leaf?,
first?}]`): `leaf` marks the codes assigned to the patent (the others are their
parent groups), `first` Google's first-listed CPC. A description is the code's
own title (subgroup titles lean on their parents; old codes may have none).

There is no top-level `legal_status` or `pdf_url` output field. Current legal
status is the `events` entry with `current: true`, and also appears inside
`family_applications` entries.

## Exit code handling

- `0`: success.
- `1`: general error; inspect stderr JSON and decide whether to retry.
- `4`: `NOT_FOUND`; treat as a natural "no data" result in bulk jobs and continue.
- `6`: server error or bot-block; stop, wait at least 5 minutes, then rerun with `--skip-existing`.

Error JSON is written to stderr. Stdout is clean and safe to pipe.

## Bot-block warning

Request pacing is automatic: every Google Patents page request (CLI commands
and the MCP `patent_lookup` tool) first waits a random 1500–2500 ms, including
the first one. After a Google block gp-cli refuses further
requests for 120 minutes (exit 6, message starts `gp-cli request budget:`); do not
retry, tell the user when it can run again. There is no option to set; do not add your own sleeps or pass
`--delay`. Only the user can change the interval via `delay_ms` in the config
file.

For many patents, prefer one bulk CLI run over many MCP calls:

```sh
gp-cli lookup --input-file pool.txt --output-dir ./docs \
  --skip-existing --require title,claims,description
```

If a bot-block occurs (exit 6), bulk runs stop by themselves and list the
unprocessed patents. Wait at least 5 minutes, then rerun the same command with
`--skip-existing` to continue where it stopped.

## Bulk input rules

For `--input-file`, blank lines and lines starting with `#` are ignored. Inline
comments are not supported; the whole non-comment line is treated as the patent
number.
