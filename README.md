# gp-cli — Google Patents CLI

`gp-cli` is a fast Google Patents CLI built for patent review, claim analysis,
and AI coding-agent workflows.

What it does:

- Fetches structured patent metadata, claims, descriptions, citations, and family applications
- Processes patent-number lists in bulk with request delays for safer automation
- Prints only the claims and description paragraphs that contain given terms (`--find`)
- Exposes MCP tools for Claude Code, Codex CLI, Gemini CLI, and other agent runtimes

Designed for terminal use first: clean JSON/TSV/text output, script-friendly
exit codes, and no headless browser dependency.

> 한국어 문서: [README.ko.md](README.ko.md)

---

## Installation

### macOS

Open Terminal and run:

```sh
curl -fsSL https://raw.githubusercontent.com/noaa/patent-cli/main/install.sh | sh
```

Open a **new terminal window** after installation to use the `gp-cli` command.

---

### Windows

**Option A — PowerShell** (Start menu → search "PowerShell"):

```powershell
irm https://raw.githubusercontent.com/noaa/patent-cli/main/install.ps1 | iex
```

**Option B — Command Prompt (CMD)** (Start menu → search "cmd"):

```cmd
curl -fsSL https://raw.githubusercontent.com/noaa/patent-cli/main/install.bat -o "%TEMP%\gp-cli-install.bat" && "%TEMP%\gp-cli-install.bat"
```

> Requires Windows 10 build 1803 or later (curl and tar are built in).

Open a **new terminal window** after installation to use the `gp-cli` command.

---

### Manual Installation

If the automatic installer doesn't work, download the binary directly from the [Releases page](https://github.com/noaa/patent-cli/releases):

| OS | File |
|----|------|
| macOS (M1/M2/M3) | `gp-cli-darwin-arm64.tar.gz` |
| macOS (Intel) | `gp-cli-darwin-amd64.tar.gz` |
| Windows | `gp-cli-windows-amd64.exe.zip` |
| Linux | `gp-cli-linux-amd64.tar.gz` |

Extract the archive and place `gp-cli` (or `gp-cli.exe`) anywhere in your `PATH`.

---

### Build from Source

Requires [Go 1.21+](https://go.dev/dl/).

```sh
git clone https://github.com/noaa/patent-cli.git
cd patent-cli
go build -o gp-cli ./cmd/gp-cli/
```

Move the binary to a directory in your `PATH`:

```sh
# macOS / Linux
mv gp-cli ~/.local/bin/

# Windows (PowerShell)
Move-Item gp-cli.exe $env:LOCALAPPDATA\gp-cli\gp-cli.exe
```

---

## Claude Code Plugin

> **Why patent-cli?** Pure HTTP fetch — no headless browser overhead.
> Single MCP call returns results directly; no separate query step needed.
> Significantly faster than browser-based patent plugins.

### Installation

```sh
# 1. Install the gp-cli binary (if not already installed)
curl -fsSL https://github.com/noaa/patent-cli/releases/latest/download/install.sh | sh

# 2. Add the marketplace (required before plugin install)
claude plugin marketplace add noaa/patent-cli

# 3. Install the Claude Code plugin
claude plugin install patent-cli
```

### Available skills and MCP tools

| Skill | MCP Tool | Description |
|-------|----------|-------------|
| `/patent-lookup` | `patent_lookup` | Fetch patent details by number |
| `/patent-fields` | `patent_fields` | List all available fields |

---

## Codex Plugin

```sh
# 1. Install the gp-cli binary (if not already installed)
curl -fsSL https://github.com/noaa/patent-cli/releases/latest/download/install.sh | sh

# 2. Clone this repository
git clone https://github.com/noaa/patent-cli.git
cd patent-cli

# 3. Register the local Codex marketplace
codex plugin marketplace add ./codex-marketplace

# 4. Install the plugin from that marketplace
codex plugin add patent-cli@patent-cli-local

# 5. Verify installation
codex plugin list
```

Same skills and MCP tools as the Claude Code plugin. Codex app and CLI share the same bundle — installing via CLI makes the plugin available in the desktop app automatically.

For local development, edit files under `codex-plugin/`, then reinstall:

```sh
codex plugin add patent-cli@patent-cli-local
```

Start a new Codex thread after reinstalling so the updated skills and MCP configuration are loaded.

---

## Antigravity Plugin

```sh
# 1. Install the gp-cli binary (if not already installed)
curl -fsSL https://github.com/noaa/patent-cli/releases/latest/download/install.sh | sh

# 2. Add MCP server to ~/.config/antigravity/settings.json
# Add the following under "mcpServers":
#   "patent-cli": { "command": "gp-cli", "args": ["mcp"], "transport": "stdio" }

# 3. Copy skills to local skills directory
cp -r antigravity-plugin/skills/* ~/.config/antigravity/skills/
```

---

## Claude Desktop Extension

Drag-and-drop installation via `.mcpb` bundle — no binary pre-install required; the platform binary is bundled inside.

```sh
# Download the .mcpb for your platform from GitHub Releases, then:
# Claude Desktop → Settings → Extensions → drag patent-cli-<platform>.mcpb onto the window
```

Or install via deep link (replace `<version>` and `<platform>`):
```
claude://install-extension?url=https://github.com/noaa/patent-cli/releases/download/<version>/patent-cli-<platform>.mcpb
```

Available `.mcpb` assets per release:

| File | Platform |
|------|----------|
| `patent-cli-darwin-arm64.mcpb` | macOS Apple Silicon |
| `patent-cli-darwin-amd64.mcpb` | macOS Intel |
| `patent-cli-windows-amd64.mcpb` | Windows x64 |

---

## Usage

### Look Up Patent Metadata

```sh
# JSON output (default)
gp-cli lookup US12514139B2

# Human-readable text
gp-cli lookup US12514139B2 --format text

# Select specific fields
gp-cli lookup US12514139B2 --fields title,assignee,filing_date

# Single field value (plain text)
gp-cli lookup US12514139B2 --field title

# Compact JSON (no indentation)
gp-cli lookup US12514139B2 --minify

# Suppress progress messages (useful in scripts)
gp-cli lookup US12514139B2 --quiet

# Fetch machine-translated English version of a non-English patent
gp-cli lookup KR102355140B1 --language en

# Structured claims and description (opt-in fields)
gp-cli lookup US12514139B2 --fields claims_structured,description_structured

# Description as one "[0012] text" line per paragraph, using the printed ¶ numbers
gp-cli lookup US20090152362A1 --field description --description-format numbered

# Save result to a file (suppresses stdout)
gp-cli lookup US12514139B2 --output-dir ./output

# Save a single field to a file
gp-cli lookup US12514139B2 --field claims --output-dir ./output
```

### Request Pacing and Bulk Runs

Every Google Patents page request (`lookup` and the MCP `patent_lookup` tool) waits a random **1500–2500 ms before
each request**, including the first one, so shell loops that call `gp-cli` once per
patent are paced too. There is no command-line flag for this; to change it, set
`delay_ms` in the config file (see [Configuration](#configuration-proxy--ca-certificate)
or run `gp-cli configure`):

```toml
[request]
delay_ms = "3000-8000"   # random 3–8 s; a bare number (delay_ms = 2000) is a fixed wait; 0 disables
```

In a bulk run (`--input-file`), a bot-block response stops the run immediately and
lists the unprocessed patents (exit code 6) instead of continuing to send requests.
For `lookup`, two more flags make bulk collection restartable and self-checking:

```sh
gp-cli lookup --input-file pool.txt --output-dir ./docs \
  --skip-existing --require title,claims,description
```

- `--skip-existing` skips patents whose output file already exists in `--output-dir`, so
  rerunning the same command resumes an interrupted run.
- `--require FIELDS` treats a patent whose listed fields are empty as failed: nothing is
  written, a `MISSING_FIELDS` error goes to stderr, the failed patents are listed at the
  end, and the exit code is 1.

### Request Log

Every request to Google Patents is appended as one JSON line to
`requests.jsonl` next to the config file (macOS
`~/Library/Application Support/patent-cli/requests.jsonl`, Linux
`~/.config/patent-cli/requests.jsonl`). Each line has the local time (`ts`, ms), the
command, the full URL, the wait before the request, the status, latency, and, for a
block (403/429/503 or a "Sorry..." page), all response headers and the first 2 KB of
the body. Use it to see how many
requests preceded a block. Set `GP_CLI_REQUEST_LOG=<path>` to write elsewhere, or
`GP_CLI_REQUEST_LOG=off` to disable.

### Request Budget

gp-cli reads the request log before every Google request (across all gp-cli
processes, so shell loops and agents are covered) and does not send it when Google
blocked a request (403/429/503 or a "Sorry..." page) less than **120 min** ago and
nothing has succeeded since. The command then stops with exit code 6
(`"status": "blocked"`, message starting with `gp-cli request budget:` and the time the
next request is allowed); nothing is sent to Google. Change the cooldown in the config
file (`block_cooldown_min`; `0` disables it), or set `GP_CLI_BUDGET=off` for one run.
With `GP_CLI_REQUEST_LOG=off` there is no budget.

### Reading by Excerpt (`lookup --find`)

`gp-cli lookup N --find PATTERN` prints only the abstract, claims and description paragraphs containing the terms, with claim and paragraph numbers, instead of the whole page: one concept per `--find`, alternatives joined with `|`, a trailing `*` for prefixes; `--context N` adds neighbouring paragraphs, `--find-all` prints only the parts matching every pattern, `--find-in` limits the parts. A pattern that matches nothing is reported as `no match` with the numbers of claims and paragraphs searched. At most 25 matching parts are printed (`--max-matches N`, 0 = all); the per-pattern lists still name every match.

```sh
gp-cli lookup US7211986B1 --find "seal*|waterproof|moisture" --find "coil*" --context 1 --format text
```

### List Available Fields

```sh
gp-cli fields
```

---

## Output Formats

| Option | Description |
|--------|-------------|
| `--format json` | JSON (default) — `lookup` uses `{"ok": true, "results": {...}}` |
| `--format text` | Label + value text |
| `--format tsv` | Tab-separated (paste into Excel) |
| `--output-dir DIR` | Save output to a file; suppresses stdout |
| `--no-header` | Omit TSV header row (useful when appending rows in a loop) |
| `--minify` | Compact JSON output (no indentation) |
| `--description-format flat` | `description` as single-line text (default) |
| `--description-format paragraphs` | `description` with one paragraph per line |
| `--description-format numbered` | `description` as `[0012] text` lines using the source ¶ numbers; sources without printed numbers (US grants, JP translated pages) get `[P001]`, `[P002]`, … plus a `DESCRIPTION_NO_SOURCE_NUMBERS` warning. Not available with `--format tsv`. |

With `paragraphs` and `numbered`, each heading printed in the source becomes a `## HEADING` line before its first paragraph (e.g. `## BACKGROUND OF THE INVENTION`), so paragraph lines are those that do not start with `## `.

## Global Flags

| Flag | Description |
|------|-------------|
| `--quiet`, `-q` | Suppress progress messages on stderr |
| `--minify` | Compact JSON output (no indentation) |
| `--verbose`, `-v` | Print debug logs to stderr |
| `--language LANG` | Fetch via Google machine translation (e.g. `en`). Useful for non-English patents. |

---

## Error Handling

Errors are written to **stderr** as structured JSON and the process exits with a typed exit code.

```json
{
  "ok": false,
  "error": {
    "type": "NOT_FOUND",
    "message": "patent not found: US99999999X1"
  }
}
```

| Exit code | Meaning |
|-----------|---------|
| `0` | Success |
| `1` | General error |
| `4` | Patent not found |
| `6` | Server error (bot-block, 5xx) |

Because errors go to stderr, stdout is always clean data — safe to redirect to a file or pipe to `jq` without contamination.

```sh
# Safe: only TSV data reaches the file; errors appear in the terminal
while IFS= read -r num; do
  gp-cli lookup "$num" --format tsv --quiet
done < list.txt > results.tsv
```

---

## Scripting & Pipelines

### Batch TSV with a single header row

```sh
first=1
while IFS= read -r num; do
  if [ $first -eq 1 ]; then
    gp-cli lookup "$num" --fields publication_number,title,assignee --format tsv --quiet
    first=0
  else
    gp-cli lookup "$num" --fields publication_number,title,assignee --format tsv --quiet --no-header
  fi
done < patent_list.txt > summary.tsv
```

### Extract citation patent numbers with `jq`

```sh
gp-cli lookup US8725880B2 --field backward_citations --quiet \
  | jq -r '.[].publication_number'
```

### Filter independent claims

```sh
gp-cli lookup US12514139B2 --fields claims_structured --quiet \
  | jq '[.results.claims_structured[] | select(.type == "independent")]'
```

### Get claim 1 and all claims that directly depend on it

```sh
gp-cli lookup US12514139B2 --fields claims_structured --quiet \
  | jq '[.results.claims_structured[] | select(.number == "1" or (.depends_on // [] | any(. == "1")))]'
```

## Opt-in Structured Fields

Eight fields are excluded from default output and must be requested explicitly:

| Field | Schema |
|-------|--------|
| `claims_structured` | `{"number": "1", "type": "independent"\|"dependent", "depends_on": ["N"], "text": "…"}` |
| `description_structured` | `{"number": "12", "id": "…", "text": "…"}` — `number` is the printed ¶ number (`num` attribute, not `id`); US grants carry internal ids like `p-0002` |
| `description_sections` | `{"cross-reference": [...], "technical-field": [...], "background-art": [...], "summary-of-invention": [...], "description-of-drawings": [...], "description-of-embodiments": [...], "reference-signs-list": [...], "other": [...]}` |
| `events` | `[{"date": "2017-02-28", "type": "publication", "title": "Publication of US9584453B2", "publication_number": "US9584453B2"}, {"type": "legal-status", "title": "Active", "current": true}, …]` — the Google Patents timeline: filing, publications, grant, reassignments, legal status, adjusted expiration |
| `parent_applications` | `[{"application_number": "US12/774,700", "application_number_normalized": "US12774700", "relation_type": "Continuation", "publication_number": "US8510395B2", "priority_date": "2005-12-09", "filing_date": "2010-05-05", "title": "…"}]` — direct parents only ("Related Parent Applications") |
| `child_applications` | same schema — direct children ("Related Child Applications") |
| `priority_claims` | same schema without `relation_type` — every application the patent claims priority from ("Applications Claiming Priority": provisionals, grandparents, PCT, foreign priority), the patent itself excluded, ordered by filing date |
| `cpc_structured` | `[{"code": "G06Q10/107", "description": "Computer-aided management of electronic mailing [e-mailing]", "leaf": true, "first": true}, …]` — the codes of `cpc_codes` (same order) with the description Google prints next to each; `leaf` marks the codes assigned to the patent (the others are their parent groups), `first` Google's first-listed CPC. No extra request: it comes from the same page |

`type` and `depends_on` are populated for US/EP patents (detected from HTML `<claim-ref>` tags). They are omitted for translated pages and non-US/EP patents where this markup is absent.

`description_sections` groups `description_structured`-style paragraphs (`{number, id?, text}`) by specification section, using KIPO-style section names as JSON keys:

- **KR** patents (native `/ko` or `--language en`): the original KIPO XML section tags.
- **US, EP** and other pages with printed headings: split at the headings — `CROSS-REFERENCE TO RELATED APPLICATIONS` → `cross-reference`, `FIELD OF THE INVENTION` → `technical-field`, `BACKGROUND` / `DESCRIPTION OF RELATED ART` → `background-art`, `SUMMARY` → `summary-of-invention`, `BRIEF DESCRIPTION OF THE DRAWINGS` → `description-of-drawings`, `DETAILED DESCRIPTION` / `DESCRIPTION OF EMBODIMENTS` → `description-of-embodiments`, `REFERENCE SIGNS LIST` → `reference-signs-list`. Subheadings (e.g. `EXAMPLE 1`) stay in the current section; paragraphs before the first recognised heading go to `other`.
- Pages without headings (e.g. EP1056049A2) use section tags when present, else `{}`.

Sections absent from the source are omitted.

`family_id` (a default field) is the family ID Google Patents prints at the top of the page's Family section (`ID=38442005`); publications of the same family — other countries and continuations — share it. Each `family_applications` entry also carries `application_number_normalized`, in the same form as the top-level `application_number` (`US12/127,343` → `US12127343`, `EP16720012.0A` → `EP167200120`), so application numbers can be compared across patents.

`parent_applications`, `child_applications` and `priority_claims` are the Google Patents application tables as printed, not corrected (e.g. US8397264B2 lists a 2016 application as a CIP "parent"). `relation_type` is one of `Continuation`, `Continuation-In-Part`, `Division`, `Division-Into`, `A-371-Of-International`. `parent_applications` holds the direct parent only — for the whole continuation chain (e.g. US9584453B2: provisional US74898805P → US11/637,316 → US12/774,700) use `priority_claims`. Rows for the same application (same `application_number_normalized`) are merged into the first row, whose empty fields are filled from the others. `publication_number` and `title` are omitted for applications without a publication (provisionals).

`cpc_structured` descriptions are each code's own scheme title, as on the page; a subgroup title such as "using interferometric methods" leans on its parents, and some old codes have an empty description.

`priority_date` (a default field) is the priority date Google Patents shows for the patent. It is already the earliest date in the priority chain, including continuation parents and provisional applications (e.g. US9584453B2, filed 2013-07-12, has `priority_date` 2005-12-09), so it can be used directly as a prior-art cutoff.

```sh
gp-cli lookup US12514139B2 --fields claims_structured
gp-cli lookup US12514139B2 --fields claims_structured,description_structured
gp-cli lookup KR101436225B1 --fields description_sections
gp-cli lookup US9584453B2 --fields priority_date,events
gp-cli lookup US9584453B2 --fields parent_applications,child_applications,priority_claims
gp-cli lookup US9584453B2 --fields cpc_structured
gp-cli fields   # lists all available fields including opt-in ones
```

### Data quality warnings (`_warnings`)

The JSON envelope may include a `_warnings` array alongside `ok` and `results`. It reports data quality issues for the fields in the output: claim structure problems when `claims_structured` is requested, description layout problems when `--description-format` is `paragraphs`/`numbered`, and — for any field — `SECTION_PRESENT_BUT_EMPTY` when a field came out empty although the page has that section (a parse failure, not missing data). Warnings about fields not selected with `--fields` are dropped. The array is omitted entirely when no issues are detected.

```json
{
  "ok": true,
  "results": { "claims_structured": [...] },
  "_warnings": [
    {
      "field": "claims_structured",
      "code": "TRANSLATED_PAGE_NO_TYPE_INFO",
      "message": "Claim type and dependency data unavailable; the source has no claim-reference markup (machine-translated page or OCR text)"
    },
    {
      "field": "claims_structured",
      "code": "SUSPICIOUSLY_SHORT_CLAIM_TEXT",
      "message": "Claim(s) 1 have text ≤ 20 chars; likely translation artifacts — verify against source"
    }
  ]
}
```

| Warning code | Meaning |
|---|---|
| `TRANSLATED_PAGE_NO_TYPE_INFO` | No claim has `type`: the page is machine-translated or OCR text (WO) without claim-reference markup — `depends_on` also absent |
| `SUSPICIOUSLY_SHORT_CLAIM_TEXT` | One or more claim texts are ≤ 20 chars; likely a translation artifact |
| `DESCRIPTION_NO_SOURCE_NUMBERS` | `numbered` description: the source has no printed ¶ numbers, so paragraphs are labelled `[P001]`, `[P002]`, … |
| `DESCRIPTION_NOT_SEGMENTED` | `paragraphs`/`numbered` description: no paragraphs could be parsed; flat text returned instead |
| `SECTION_PRESENT_BUT_EMPTY` | The field is empty but the page has its section (`abstract`, `claims`, `description`, citation tables whose heading counts ≥ 1, and `claims_structured`/`description_structured`) — a parse failure rather than missing data; e.g. `claims: claims section present in the page but 0 claims parsed` |

---

## Configuration (Proxy / CA Certificate)

For corporate networks with a proxy:

```sh
gp-cli configure
```

Config file location: macOS `~/Library/Application Support/patent-cli/config.toml`, Linux `~/.config/patent-cli/config.toml`

```toml
[proxy]
https = "http://proxy.corp:8080"
http  = "http://proxy.corp:8080"

[ssl]
ca_bundle = "/path/to/ca.pem"

[request]
delay_ms = "3000-8000"  # wait before each page request: N or "MIN-MAX" ms, 0 disables; default random 1500–2500
block_cooldown_min = 120  # no request for this many minutes after a Google block; 0 disables
```

---

## Version & Update

```sh
gp-cli --version
gp-cli update           # check and update automatically
gp-cli update --check   # only print version info
```

`gp-cli update` inherits the proxy and CA certificate settings from `gp-cli configure`, so it works correctly on corporate networks without any extra steps.

---

## Uninstall

### macOS / Linux

```sh
curl -fsSL https://raw.githubusercontent.com/noaa/patent-cli/main/uninstall.sh | sh
```

Removes the binary (`~/.local/bin/gp-cli`) and config directory. Prints a reminder to remove the `PATH` entry from `~/.zshrc` or `~/.bashrc`.

### Windows

**PowerShell:**

```powershell
irm https://raw.githubusercontent.com/noaa/patent-cli/main/uninstall.ps1 | iex
```

**Command Prompt (CMD):**

```cmd
curl -fsSL https://raw.githubusercontent.com/noaa/patent-cli/main/uninstall.bat -o "%TEMP%\gp-cli-uninstall.bat" && "%TEMP%\gp-cli-uninstall.bat"
```

Both Windows scripts remove the binary (`%LOCALAPPDATA%\gp-cli\gp-cli.exe`), config directory (`%APPDATA%\patent-cli`), and the `PATH` registry entry automatically.

---

## Development

```sh
# Build
go build ./...
go build -o gp-cli ./cmd/gp-cli/

# Unit tests (no network)
go test ./internal/fetcher/ ./internal/formatter/ ./internal/parser/ -v

# Integration tests (hits live Google Patents — ~15 s)
go test -tags integration ./tests/integration/ -v -timeout 300s

# MCP server (stdio — input prompt means ready)
gp-cli mcp
```

Unit tests cover: patent number normalization, bot-block detection, JSON/text/TSV rendering, structured field warnings, and HTML parsing of US/translated claims and description paragraphs.

Integration tests build the binary and run it against real patents — one per country (US/EP/KR/JP/CN/GB/DE/AU/BR/MX/TW/WO), plus NOT\_FOUND, `--minify`, `--fields`, `--language`, and `claims_structured` / `description_structured` cases.
