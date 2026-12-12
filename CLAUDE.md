# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Build & Run

```sh
go build ./...                          # compile all packages
go build -o gp-cli ./cmd/gp-cli/       # build the binary
go run ./cmd/gp-cli/ lookup US12514139B2
go vet ./...
```

## Testing

```sh
# Unit tests (no network)
go test ./cmd/... ./internal/...

# Integration tests (hits live Google Patents — ~11s)
go test -tags integration ./tests/integration/ -v -timeout 300s
```

Unit tests cover `NormalizeForURL`, the parser (inline HTML fixtures), formatter output (`Render`, `SelectFields`, warnings, description formats), `lookup --find` excerpts, the request log and budget, and the MCP tool list and `patent_lookup` input schema.
Integration tests build the binary and run it against real patents — one per country (US/EP/KR/JP/CN/GB/DE/AU/BR/MX/TW/WO) from the US8725880B2 family, plus NOT_FOUND/minify/field-filter cases and the MCP server.

The release binary is built by GitHub Actions (`.github/workflows/release.yml`) on `v*` tag pushes; it cross-compiles for darwin/arm64, darwin/amd64, linux/amd64, and windows/amd64.

## Architecture

All user-facing logic lives in `cmd/gp-cli/main.go` as Cobra subcommands: lookup, fields, configure, update, mcp. The public CLI only looks up a patent by number. The internal packages each have a single responsibility:

| Package | Role |
|---------|------|
| `internal/fetcher` | HTTP client (`FetchHTML`). Normalizes patent numbers for the Google Patents URL format (US 6-digit sequences are zero-padded to 7 digits). Supports proxy and custom CA via `Options` (configured proxy first, else `HTTPS_PROXY`/`HTTP_PROXY`). `Options.Language` appends `/<lang>` to the URL for Google machine translation. Detects bot-block pages (HTTP 200 with "Sorry..." title or "unusual traffic" body, or HTTP 429/503) and returns `BotBlockedError`; a request-budget refusal also comes back as `BotBlockedError` (`Reason` holds the message), so bulk runs stop on it. |
| `internal/parser` | Parses raw HTML → `PatentData`. Uses `goquery` for DOM traversal and regex for `<meta>` / canonical URL extraction. `ParseImageURLs` deduplicates thumbnail vs. high-res by taking the last occurrence of each filename. Handles translated (`/en`) pages via `stripOriginalLanguage`: removes `span.google-src-text` (current markup nests the English translation inside `span.notranslate`, so the outer span must be kept), falling back to removing `span.notranslate` on pages without `google-src-text`. Description paragraphs are `div.description-paragraph` (EP/KR/JP/US grants) or `div.description-line` (US pre-grant publications); the number comes from `num` (the printed ¶ number, which can differ from `id`), falling back to an all-digit `id` (EP), duplicates skipped, and hidden `[0012]` / leading `【０００１】` markers stripped. Paragraphs with neither `num` nor `id` (old US grants, AU) are numbered sequentially. `DescriptionSourceNumbered` records whether the numbers are printed ¶ numbers (false for US grants' `p-0002` ids and sequentially numbered pages). Claims fall back to bare `<claim num>` elements when `div.claims` has no `.claim` children (WIPO OCR pages, e.g. WO2011126505A1). The description selectors exclude `span[itemprop=description]`, which timeline events also use. Populates `ClaimsStructured` (`[]StructuredClaim`) and `DescriptionStructured` (`[]StructuredDescription`) on every parse, but these are only surfaced in output when explicitly requested. `StructuredClaim` carries `type` ("independent"/"dependent") and `depends_on` (parent claim numbers) derived from `<claim-ref idref="CLM-XXXXX">` tags in US/EP patent-office HTML; omitted for translated pages where this markup is absent. |
| `internal/formatter` | Converts `PatentData` → `DataMap` (ordered map) → rendered output (`json`/`text`/`tsv`). `text` and `tsv` files are written with a UTF-8 BOM for Excel/Notepad compatibility. `DataMap` has a custom `MarshalJSON` to preserve insertion order. `StructuredFieldNames` lists opt-in fields (`claims_structured`, `description_structured`, `description_sections`, `events`, `parent_applications`, `child_applications`, `priority_claims`, `cpc_structured`) excluded from default output; `AddStructuredFields` appends them on demand and automatically runs `claimsStructuredWarnings` to populate `DataMap.warnings`. JSON output wraps these as `_warnings` at the envelope level (omitted when empty). |
| `internal/config` | Minimal hand-rolled TOML parser/writer. Path via `os.UserConfigDir()`: macOS `~/Library/Application Support/patent-cli/config.toml`, Linux `~/.config/patent-cli/config.toml`. Sections: `[proxy]`, `[ssl]`, `[request]`. |
| `internal/throttle` | Request pacing: `Range{Min,Max}` ms, `ParseRange("N"\|"MIN-MAX")`, `Wait` sleeps a uniformly random duration. `Default` = 1500–2500 ms; `Configured()` applies config `delay_ms`. No state across processes — the wait happens before every request, so per-call shell loops are paced too. |
| `internal/reqlog` | Request log for studying Google blocks. `Wrap` is the `http.RoundTripper` installed by `fetcher.NewClient`; it appends one JSON line per request (`ts` local time with ms, `run_id`, `seq`, `cmd`, `kind` homepage/patent_page/asset/other, full `url`, `ua`, cookies sent, `wait_ms` from `NoteWait` — called by `throttle.Wait` and the 429 retry wait — status, latency, bytes, `blocked`, selected headers; all headers and a 2 KB body snippet for 403/429/503 or a "Sorry..." page). HTML bodies are buffered and handed back to the caller. A `run` line (argv, version, proxy env) starts each process. Path `os.UserConfigDir()/patent-cli/requests.jsonl`; `GP_CLI_REQUEST_LOG` overrides (`off` disables); off under `go test` unless the variable is set. `budget.go` is the request budget: `Check(kind)` runs in the transport before each Google request (`patentimages` assets excluded) and returns a `*BudgetError` (logged as `refused`, nothing sent) when the tail of the log shows a block within `block_cooldown_min` (default 120) with no success since. `GP_CLI_BUDGET=off` disables. |
| `internal/excerpt` | `lookup --find`: `Parse` (one group per `--find`, `|` alternatives, trailing `*` prefix, ASCII-end word boundaries checked outside the regexp, none for Hangul), `Find` over abstract, claims (`ClaimsStructured` or `Claims`), description paragraphs (labels like `--description-format numbered`; context paragraphs; `All`), `RenderText`. |
| `internal/updater` | Self-update: queries GitHub Releases API, downloads the platform-appropriate asset (tar.gz or zip), extracts the binary, and atomically replaces the running executable. Windows handles the rename-while-running constraint by moving the current exe to `.old` first. |

### Request flow

```
main.go subcommand
  └─ throttle.Configured()      ← config delay_ms ("N" or "MIN-MAX" ms, "0" disables) else throttle.Default (1500–2500 ms)
  └─ waitBeforeRequest()        ← random wait before EVERY page request, including the first
       └─ fetcher.FetchHTML()   ← GET patents.google.com/patent/<normalized>
            └─ parser.ParseAll()
                 └─ formatter.ToDataMap() → Render()
```

`buildOpts` applies config proxy / CA bundle; the HTTP timeout is a fixed constant (`pageTimeout` 15s) — there is no `--timeout` flag, and deliberately no `--delay` flag either: the delay is internal (config-only) so callers such as LLM agents never have to pick one. `internal/throttle` holds the wait logic; the CLI and the MCP server both call `throttle.Wait(throttle.Configured())` before each page request.

## Config file

Path: `os.UserConfigDir()/patent-cli/config.toml` (macOS: `~/Library/Application Support/patent-cli/config.toml`, Linux: `~/.config/patent-cli/config.toml`)

All fields optional, defaults to no proxy and the built-in random 1500–2500 ms delay (`RequestConfig.Delay` holds the raw string):

```toml
[proxy]
https = "http://proxy.corp:8080"
http  = "http://proxy.corp:8080"

[ssl]
ca_bundle = "/path/to/ca.pem"

[request]
delay_ms = "3000-8000"   # wait before each page request: N or "MIN-MAX" ms; 0 = disabled; unset = random 1500–2500
block_cooldown_min = 120  # request budget: no Google request this long after a block; 0 disables
```

## Release & install scripts

Three install scripts are uploaded as release assets alongside the binaries:

| Script | Platform |
|--------|----------|
| `install.sh` | macOS / Linux |
| `install.ps1` | Windows PowerShell |
| `install.bat` | Windows CMD (requires Windows 10 build 1803+) |

All scripts install to a user-local directory (`~/.local/bin` on Unix, `%LOCALAPPDATA%\gp-cli` on Windows) and add it to the user's `PATH` without requiring admin rights.

## Key conventions

- **Patent number normalization**: done in `fetcher.NormalizeForURL`; strip non-alphanumeric, uppercase, then zero-pad US 6-digit sequences. All other formats pass through unchanged.
- **Error output**: structured `{"ok": false, "error": {"type": "…", "message": "…"}}` JSON goes to **stderr**. Exit codes: 0=ok, 1=general, 4=not-found, 6=server-error. Progress messages go to stderr and are suppressed by `--quiet`. Bot-block detection returns `SERVER_ERROR` (exit 6).
- **`--language` flag** (`lookup` command): appends `/<lang>` to the Google Patents URL to fetch machine-translated pages (e.g. `--language en`). Parser automatically strips original-language spans from translated pages.
- **Opt-in structured fields**: `claims_structured`, `description_structured`, `description_sections`, `events`, `parent_applications`, `child_applications`, `priority_claims`, and `cpc_structured` are not included in default output. They are populated and returned only when explicitly requested via `--field claims_structured` or `--fields claims_structured`. Listed separately in `gp-cli fields` output under "Opt-in structured fields". `claims_structured` schema: `{number, type?, depends_on?, text}` — `type`/`depends_on` present for US/EP patents only. `description_sections` groups `description_structured`-style paragraphs by section — `cross-reference`, `technical-field`, `background-art`, `summary-of-invention`, `description-of-drawings`, `description-of-embodiments`, `reference-signs-list`, `other` (kebab-case KIPO names kept for backward compatibility). Source precedence in `parseDescriptionSections`: KR → KIPO section tags (`taggedDescriptionSections`, native and `/en`); pages with `<heading>` elements → split at headings (`headingDescriptionSections` + `classifyHeading`; section tags are NOT trusted there — US20020048169A1 wraps BACKGROUND and SUMMARY in one `<summary-of-invention>`); else section tags (CN/JP); else heading-like short paragraphs (translated CN, WO OCR). Unrecognised subheadings stay in the current section; paragraphs before the first recognised heading go to `other`. Keys for absent sections are omitted; `{}` when nothing applies (EP1056049A2). Checked against the ptab project's `paras.py` heading split: same background/detailed-description boundaries on 134 cached US/EP pages and 10 fulltext-cache patents, except where `paras.py` misses mixed-case headings.
- **Family fields**: `family_id` (default field) is the `ID=…` heading of `section[itemprop=family]` — shared across countries and continuations (checked on 21 multi-page families in the cache). `family_applications[].application_number_normalized` goes through `normalizeAppNumber`, the same function as the top-level `application_number`, so a patent's own number always matches one entry. `PatentData.FamilyPublications` (`json:"-"`) holds the "Also Published As" (`tr[itemprop=docdbFamily]`) publication numbers — all kinds, unlike `family_applications`, which has one publication per application.
- **`cpc_structured`** (opt-in, `[]CPCClassification{code, description, leaf?, first?}`): `parseCPCStructured` reads the same `li[itemprop=classifications]` (IsCPC, complete codes via `cpcFullRE`) as `parseCPCCodes`, so codes and order match `cpc_codes`. The page lists one chain per assigned code (section → … → leaf), so a code repeats; repeats are merged with `leaf`/`first` OR-ed (US9584453B2: `G06Q10/10` is a leaf in one chain and a parent in another). `description` is Google's `itemprop=Description` (the code's own title; empty for some old codes such as `H04L51/16`). Section/class/subclass rows are not included.
- **`priority_date` / `events`**: `priority_date` (default field) is read only from the metadata block's `dd > time[itemprop=priorityDate]` — citation and family tables have their own `priorityDate` cells. Google already resolves it to the earliest date in the chain (continuations, provisionals), so there is no separate `earliest_priority_date`. `events` (opt-in) is the `dd[itemprop=events]` timeline: `{date?, type, title, publication_number?, current?}`; the undated current legal-status entry has `current: true`.
- **`parent_applications` / `child_applications` / `priority_claims`** (opt-in, `[]RelatedApplication`): `parseRelatedApplications` reads `tr[itemprop=parentApps|childApps|appsClaimingPriority]` inside `section[itemprop=application]` only (the family section has its own application tables), locating cells by `itemprop` since column order differs between tables. Schema `{application_number, application_number_normalized, relation_type?, publication_number?, priority_date?, filing_date?, title?}`; `relation_type` only on parent/child rows. `parentApps` holds the direct parent only — the grandparent/provisional chain is only in `appsClaimingPriority` (US9584453B2). Rows with the same normalized number are merged into the first row, filling its empty fields (EP4145843B1 lists its parent as both `Division-Into` and `Division` → keeps `Division-Into`; CN111947691A lists `KR10-2019-0056251` and `KR1020190056251A`). `priority_claims` drops the target's own row (matched by `application_number`; many pages don't list it) and is sorted by filing date. Values are Google's tables uncorrected (US8397264B2 shows a 2016 CIP "parent").
- **`_warnings` field**: present in JSON envelope alongside `ok` and `results` when data quality issues are detected for the output fields (`SelectFields` keeps only warnings whose `field` is selected). `SECTION_PRESENT_BUT_EMPTY` (from `ToDataMap`/`AddStructuredFields`, using `PatentData.SectionsPresent`): the field is empty but the page has its section — `abstract`/`claims`/`description` sections, or citation tables whose `<h2>… (N)` heading has N ≥ 1. Claim codes: `TRANSLATED_PAGE_NO_TYPE_INFO` (no claim has `type` — translated page or WO OCR text), `SUSPICIOUSLY_SHORT_CLAIM_TEXT` (claim text ≤ 20 chars). Description codes (from `--description-format`): `DESCRIPTION_NO_SOURCE_NUMBERS`, `DESCRIPTION_NOT_SEGMENTED`. Omitted entirely (`omitempty`) when no issues found. Not emitted in `text`/`tsv` output.
- **`--output-dir` flag** (`lookup` command): saves result to file and suppresses stdout. `--field` with `--output-dir` saves the field value as a `.txt` file.
- **`--description-format` flag** (`lookup` command; `description_format` in the MCP `patent_lookup` tool): `flat` (default, unchanged single-line text), `paragraphs` (one per line), `numbered` (`[0012] text` per line from `description_structured`; `[P001]`… plus a `DESCRIPTION_NO_SOURCE_NUMBERS` warning when `DescriptionSourceNumbered` is false). In `paragraphs`/`numbered`, each source heading (`PatentData.DescriptionHeadings`, keyed by paragraph index) is emitted as a `## HEADING` line before its paragraph. Falls back to flat with `DESCRIPTION_NOT_SEGMENTED` when no paragraphs parse. Rejected with `--format tsv` (multi-line values break rows). Implemented in `formatter.ApplyDescriptionFormat`.
- **Bulk safety** (`lookup --input-file`): a `BotBlockedError` stops the run via `stopBulkOnBotBlock` (lists unprocessed patents, exit 6). `lookup --skip-existing` (needs `--output-dir`) skips patents whose `formatter.OutputPath` file exists; `lookup --require f1,f2` fails a patent whose fields are empty (`formatter.MissingFields`): `MISSING_FIELDS` on stderr, nothing written, failures listed at the end, exit 1.
- **`--no-header` flag** (`lookup` command): omits the TSV header row; useful when appending rows from a loop: first call without `--no-header`, subsequent calls with `--no-header`.
- **GitHub repo constant**: hardcoded as `"noaa/patent-cli"` in `install.*` scripts and `internal/updater/updater.go`. Update all four locations when the repo is renamed.
- **Version variable**: `var version = "0.3.1"` in `cmd/gp-cli/main.go`. The release workflow injects it at build time via `-ldflags "-X main.version=${{ github.ref_name }}"`. Must be `var` (not `const`) for ldflags to work.
