---
name: patent-fields
description: "List field names available from patent_lookup and gp-cli lookup. Use before filtering with fields or --fields, and to explain which patent data the CLI can return."
metadata:
  author: area99
  version: 0.1.0
---

# Patent Fields

List all available field names in `patent_lookup` and `gp-cli lookup` results.

## When to use

- User asks "what fields are available?"
- Before calling `patent_lookup` with a `fields` filter
- Before running `gp-cli lookup --fields ...` or `gp-cli lookup --field ...`
- When the user asks whether a specific data point is returned as a top-level field

## How to use

Call the `patent_fields` tool from the `patent-cli` MCP server (no parameters required).

Equivalent CLI command:

```sh
gp-cli fields
```

Returns two categories:
- **Standard fields**: title, assignee, abstract, claims, filing_date, etc.
- **Opt-in structured fields**: `claims_structured`, `description_structured`, `description_sections`, `events`, `parent_applications`, `child_applications`, `priority_claims`, `cpc_structured` (must be requested explicitly via the `fields` parameter of `patent_lookup`)

## Field caveats

- `priority_date` is a standard field: the earliest priority date Google Patents shows (it already reaches back through continuation parents and provisionals).
- There is no top-level `legal_status` or `pdf_url` field.
- Current legal status is the `events` entry with `current: true` (opt-in), and also appears inside `family_applications` entries.
- Use `patent_url` for the Google Patents page URL.
- `cpc_structured` (opt-in) is `cpc_codes` with the description Google prints for each code, plus `leaf` (codes assigned to the patent) and `first` (first-listed CPC).
