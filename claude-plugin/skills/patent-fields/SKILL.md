---
name: patent-fields
description: "List all available field names for patent_lookup. Use when the user asks what fields or data are available, or before filtering with specific fields."
metadata:
  author: area99
  version: 0.1.0
context: fork
agent: general-purpose
---

# Patent Fields

List all available field names in patent_lookup results.

## When to use

- User asks "what fields are available?"
- Before calling `patent_lookup` with a `fields` filter

## How to use

Call the `patent_fields` tool from the `patent-cli` MCP server (no parameters required).

Returns two categories:
- **Standard fields**: title, assignee, abstract, claims, filing_date, etc.
- **Opt-in structured fields**: `claims_structured`, `description_structured`, `description_sections`, `events`, `parent_applications`, `child_applications`, `priority_claims`, `cpc_structured` (must be requested explicitly via the `fields` parameter of `patent_lookup`)

If MCP tools are unavailable but the `gp-cli` binary is available, use:

```sh
gp-cli fields
```

## Common field groups

Frequently used metadata fields:
- `publication_number`, `application_number`, `kind_code`, `country`
- `title`, `abstract`, `inventors`, `assignee`
- `priority_date`, `filing_date`, `publication_date`
- `cpc_codes`, `claims`, `description`, `patent_url`
- `backward_citations`, `forward_citations`, `similar_documents`
- `family_applications`

Opt-in fields:
- `claims_structured`: per-claim number, type, dependency, and text when Google Patents source markup supports it.
- `description_structured`: structured description paragraphs.
- `cpc_structured`: `cpc_codes` with the description Google prints for each code, plus `leaf` (codes assigned to the patent) and `first` (first-listed CPC).

`priority_date` is a standard field: the earliest priority date Google Patents
shows (it already reaches back through continuation parents and provisionals).
There is no top-level `legal_status` or `pdf_url` field. Current legal status
is the `events` entry with `current: true` (opt-in), and also appears inside
`family_applications` entries.
