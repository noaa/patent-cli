# gp-cli — Google Patents CLI

`gp-cli`는 특허 검토, 청구항 분석, AI 코딩 에이전트 워크플로우를 위한
빠른 Google Patents CLI입니다.

주요 기능:

- 특허 메타데이터, 청구항, 설명, 인용, 패밀리 출원 정보를 구조화해 조회
- 특허번호 목록 일괄 처리 (요청 간격 자동 적용, 봇 차단 시 즉시 중단)
- 주어진 단어가 들어 있는 청구항·명세서 문단만 출력(`--find`)
- Claude Code, Codex CLI, Gemini CLI 등 에이전트 런타임용 MCP 도구 제공

터미널 사용에 맞춰 설계되었습니다. JSON/TSV/text 출력이 깔끔하게 분리되고,
스크립트 친화적인 exit code를 제공하며, headless browser가 필요 없습니다.

> English documentation: [README.md](README.md)

---

## 설치

### macOS

터미널(Terminal)을 열고 아래 명령어를 복사·붙여넣기 하세요:

```sh
curl -fsSL https://raw.githubusercontent.com/noaa/patent-cli/main/install.sh | sh
```

설치 후 터미널을 **새로 열면** `gp-cli` 명령을 바로 사용할 수 있습니다.

---

### Windows

**방법 A — PowerShell** (시작 메뉴 → "PowerShell" 검색):

```powershell
irm https://raw.githubusercontent.com/noaa/patent-cli/main/install.ps1 | iex
```

**방법 B — 명령 프롬프트(CMD)** (시작 메뉴 → "cmd" 검색):

```cmd
curl -fsSL https://raw.githubusercontent.com/noaa/patent-cli/main/install.bat -o "%TEMP%\gp-cli-install.bat" && "%TEMP%\gp-cli-install.bat"
```

> Windows 10 build 1803 이상이 필요합니다 (curl·tar 내장).

설치 후 터미널을 **새로 열면** `gp-cli` 명령을 바로 사용할 수 있습니다.

---

### 수동 설치 (직접 다운로드)

자동 설치가 안 될 경우 [Releases 페이지](https://github.com/noaa/patent-cli/releases)에서 직접 다운로드하세요:

| OS | 파일 |
|----|------|
| macOS (M1/M2/M3) | `gp-cli-darwin-arm64.tar.gz` |
| macOS (Intel) | `gp-cli-darwin-amd64.tar.gz` |
| Windows | `gp-cli-windows-amd64.exe.zip` |
| Linux | `gp-cli-linux-amd64.tar.gz` |

압축을 풀고 `gp-cli`(또는 `gp-cli.exe`)를 `PATH`에 포함된 폴더에 넣으면 됩니다.

---

### 소스 코드로 직접 빌드

[Go 1.21+](https://go.dev/dl/)가 설치되어 있어야 합니다.

```sh
git clone https://github.com/noaa/patent-cli.git
cd patent-cli
go build -o gp-cli ./cmd/gp-cli/
```

빌드된 바이너리를 `PATH`에 있는 디렉토리로 이동합니다:

```sh
# macOS / Linux
mv gp-cli ~/.local/bin/

# Windows (PowerShell)
Move-Item gp-cli.exe $env:LOCALAPPDATA\gp-cli\gp-cli.exe
```

---

## Claude Code 플러그인

> **왜 patent-cli인가?** 순수 HTTP 요청 방식으로 Headless 브라우저 오버헤드가 없습니다.
> MCP 호출 1회로 결과를 직접 반환 — 브라우저 기반 플러그인 대비 응답속도가 현저히 빠릅니다.

### 설치

```sh
# 1. gp-cli 바이너리 설치 (아직 설치하지 않은 경우)
curl -fsSL https://github.com/noaa/patent-cli/releases/latest/download/install.sh | sh

# 2. 마켓플레이스 등록 (플러그인 설치 전 필수)
claude plugin marketplace add noaa/patent-cli

# 3. Claude Code 플러그인 설치
claude plugin install patent-cli
```

### 제공되는 스킬 및 MCP 툴

| 스킬 | MCP 툴 | 설명 |
|------|--------|------|
| `/patent-lookup` | `patent_lookup` | 특허번호로 특허 상세 정보 조회 |
| `/patent-fields` | `patent_fields` | 사용 가능한 필드 목록 조회 |

---

## Codex 플러그인

```sh
# 1. gp-cli 바이너리 설치 (아직 설치하지 않은 경우)
curl -fsSL https://github.com/noaa/patent-cli/releases/latest/download/install.sh | sh

# 2. 저장소 클론
git clone https://github.com/noaa/patent-cli.git
cd patent-cli

# 3. 로컬 Codex marketplace 등록
codex plugin marketplace add ./codex-marketplace

# 4. 해당 marketplace에서 플러그인 설치
codex plugin add patent-cli@patent-cli-local

# 5. 설치 확인
codex plugin list
```

Claude Code 플러그인과 동일한 스킬 및 MCP 툴을 제공합니다. Codex CLI에서 설치하면 Codex 데스크탑 앱에서도 자동으로 인식됩니다.

로컬 개발 중에는 `codex-plugin/` 아래 파일을 수정한 뒤 다시 설치합니다:

```sh
codex plugin add patent-cli@patent-cli-local
```

재설치 후에는 새 Codex thread를 시작해야 업데이트된 스킬과 MCP 설정이 로드됩니다.

---

## Antigravity 플러그인

```sh
# 1. gp-cli 바이너리 설치 (아직 설치하지 않은 경우)
curl -fsSL https://github.com/noaa/patent-cli/releases/latest/download/install.sh | sh

# 2. ~/.config/antigravity/settings.json의 "mcpServers"에 다음을 추가:
#   "patent-cli": { "command": "gp-cli", "args": ["mcp"], "transport": "stdio" }

# 3. 스킬 파일을 로컬 스킬 디렉터리에 복사
cp -r antigravity-plugin/skills/* ~/.config/antigravity/skills/
```

---

## Claude Desktop 확장

`.mcpb` 번들로 드래그 앤 드롭 설치 — 바이너리가 번들 안에 포함되어 있어 사전 설치가 필요 없습니다.

```sh
# GitHub Releases에서 플랫폼에 맞는 .mcpb 파일을 다운로드한 후:
# Claude Desktop → 설정 → 확장 → patent-cli-<플랫폼>.mcpb 파일을 드래그 앤 드롭
```

deep link로도 설치할 수 있습니다(`<version>`과 `<platform>`을 바꿔 넣으세요):
```
claude://install-extension?url=https://github.com/noaa/patent-cli/releases/download/<version>/patent-cli-<platform>.mcpb
```

릴리스별 `.mcpb` 에셋:

| 파일 | 플랫폼 |
|------|--------|
| `patent-cli-darwin-arm64.mcpb` | macOS Apple Silicon |
| `patent-cli-darwin-amd64.mcpb` | macOS Intel |
| `patent-cli-windows-amd64.mcpb` | Windows x64 |

---

## 사용법

### 특허 메타데이터 조회

```sh
# JSON 형식 (기본값)
gp-cli lookup US12514139B2

# 사람이 읽기 편한 텍스트 형식
gp-cli lookup US12514139B2 --format text

# 특정 필드만 출력
gp-cli lookup US12514139B2 --fields title,assignee,filing_date

# 단일 필드 값만 출력 (plain text)
gp-cli lookup US12514139B2 --field title

# JSON 한 줄 출력 (들여쓰기 없음)
gp-cli lookup US12514139B2 --minify

# 진행 메시지 억제 (스크립트에서 유용)
gp-cli lookup US12514139B2 --quiet

# 비영어권 특허 기계번역 영문으로 조회
gp-cli lookup KR102355140B1 --language en

# 구조화된 청구항·설명 (opt-in 필드)
gp-cli lookup US12514139B2 --fields claims_structured,description_structured

# 설명을 원문 ¶ 번호가 붙은 "[0012] 본문" 줄로 출력 (문단마다 한 줄)
gp-cli lookup US20090152362A1 --field description --description-format numbered

# 파일로 저장 (stdout 출력 억제)
gp-cli lookup US12514139B2 --output-dir ./output

# 단일 필드를 파일로 저장
gp-cli lookup US12514139B2 --field claims --output-dir ./output
```

### 요청 간격과 대량 처리

Google Patents 페이지 요청(`lookup`, MCP `patent_lookup` 툴)은 **요청마다 1500–2500 ms를 무작위로
기다립니다.** 첫 요청도 포함되므로, 특허마다 `gp-cli`를 한 번씩 호출하는 셸
루프도 자동으로 간격이 생깁니다. 이 값을 바꾸는 명령행 플래그는 없습니다.
바꾸려면 설정 파일의 `delay_ms`를 지정하거나 `gp-cli configure`를 실행하세요
([설정](#설정-프록시--ca-인증서) 참고):

```toml
[request]
delay_ms = "3000-8000"   # 3–8초 무작위; 숫자 하나(delay_ms = 2000)는 고정 대기; 0은 대기 없음
```

대량 처리(`--input-file`) 중 봇 차단 응답을 받으면 요청을 계속 보내지 않고 즉시
멈춘 뒤, 처리하지 못한 특허 목록을 출력하고 exit code 6으로 종료합니다.
`lookup`에는 대량 수집을 다시 시작하고 결과를 점검하는 플래그가 두 개 더 있습니다:

```sh
gp-cli lookup --input-file pool.txt --output-dir ./docs \
  --skip-existing --require title,claims,description
```

- `--skip-existing`: `--output-dir`에 출력 파일이 이미 있는 특허를 건너뜁니다. 중단된
  작업은 같은 명령을 다시 실행하면 이어서 진행됩니다.
- `--require FIELDS`: 지정한 필드 중 하나라도 비어 있으면 실패로 처리합니다. 파일을
  쓰지 않고, stderr에 `MISSING_FIELDS` 오류를 남기며, 마지막에 실패한 특허 목록을
  출력하고 exit code 1로 종료합니다.

### 요청 로그

Google Patents로 보내는 모든 요청은 설정 파일 옆 `requests.jsonl`에 JSON 한 줄씩 추가됩니다(macOS
`~/Library/Application Support/patent-cli/requests.jsonl`, Linux
`~/.config/patent-cli/requests.jsonl`). 각 줄에는 로컬 시각(`ts`, ms 단위), 명령,
전체 URL, 요청 전 대기 시간, 상태 코드, 응답 시간이 들어갑니다. 차단 응답(403/429/503
또는 "Sorry..." 페이지)이면 응답 헤더 전체와 본문 앞 2KB도 남깁니다. 차단 전에 요청이
몇 건 있었는지 확인할 때 씁니다. `GP_CLI_REQUEST_LOG=<경로>`로 위치를 바꾸고, `GP_CLI_REQUEST_LOG=off`로 끕니다.

### 요청 예산

gp-cli는 Google에 요청하기 전에 요청 로그를 읽습니다. 모든 gp-cli 프로세스가 같은
로그를 쓰므로 셸 루프나 에이전트의 반복 호출에도 적용됩니다. Google이 요청을
차단(403/429/503 또는 "Sorry..." 페이지)한 지 **120분**이 안 됐고 그 뒤로 성공한 요청이
없으면 요청을 보내지 않습니다. 이때 명령은 exit code 6(`"status": "blocked"`)으로
멈춥니다. 메시지는 `gp-cli request budget:`으로 시작하고 다음 요청이 가능한 시각을 알려
줍니다. Google에는 아무것도 보내지 않습니다. 쉬는 시간은 설정 파일의
`block_cooldown_min`으로 바꾸고(`0`은 끄기), 한 번만 무시하려면 `GP_CLI_BUDGET=off`를
줍니다. `GP_CLI_REQUEST_LOG=off`이면 예산도 적용되지 않습니다.

### 발췌해서 읽기 (`lookup --find`)

`gp-cli lookup N --find 패턴`은 페이지 전체 대신 단어가 들어 있는 초록·청구항·상세설명 문단만 청구항·문단
번호와 함께 출력합니다. `--find` 하나가 개념 하나이고, 동의어는 `|`로 잇고, 끝의 `*`는 앞부분 일치입니다.
`--context N`은 앞뒤 문단을 더하고, `--find-all`은 모든 패턴이 함께 나오는 부분만, `--find-in`은 찾을 부분을
정합니다. 맞는 곳이 없는 패턴은 찾은 청구항·문단 수와 함께 `no match`로 알립니다. 출력은 맞는 부분 25개까지이고
(`--max-matches N`, 0 = 전부), 패턴별 위치 목록에는 모두 나옵니다.

```sh
gp-cli lookup US7211986B1 --find "seal*|waterproof|moisture" --find "coil*" --context 1 --format text
```

### 사용 가능한 필드 목록

```sh
gp-cli fields
```

---

## 출력 형식

| 옵션 | 설명 |
|------|------|
| `--format json` | JSON (기본값) — `lookup`은 `{"ok": true, "results": {...}}` 형태 |
| `--format text` | 레이블 + 값 텍스트 |
| `--format tsv` | 탭 구분 (Excel 붙여넣기용) |
| `--output-dir DIR` | 파일로 저장; stdout 출력 억제 |
| `--no-header` | TSV 헤더 행 생략 (루프에서 행 추가 시 유용) |
| `--minify` | JSON 한 줄 출력 (들여쓰기 없음) |
| `--description-format flat` | `description`을 한 줄 텍스트로 출력 (기본값) |
| `--description-format paragraphs` | `description`을 문단마다 한 줄로 출력 |
| `--description-format numbered` | `description`을 원문 ¶ 번호를 쓴 `[0012] 본문` 줄로 출력. 원문에 인쇄된 문단 번호가 없는 문헌(US 등록특허, JP 번역 페이지)은 `[P001]`, `[P002]`, …로 매기고 `DESCRIPTION_NO_SOURCE_NUMBERS` 경고를 남깁니다. `--format tsv`와 함께 쓸 수 없습니다. |

`paragraphs`와 `numbered`에서는 원문에 인쇄된 heading이 첫 문단 앞에 `## HEADING` 줄로 들어갑니다(예: `## BACKGROUND OF THE INVENTION`). 문단 줄은 `## `로 시작하지 않는 줄입니다.

## 전역 플래그

| 플래그 | 설명 |
|--------|------|
| `--quiet`, `-q` | stderr 진행 메시지 억제 (스크립트용) |
| `--minify` | JSON 한 줄 출력 (들여쓰기 없음) |
| `--verbose`, `-v` | 디버그 로그를 stderr에 출력 |
| `--language LANG` | Google 기계번역 페이지로 조회 (예: `en`). 비영어권 특허 영문 조회에 유용. |

---

## 에러 처리

에러는 **stderr**에 구조화된 JSON으로 출력되며, 유형별 exit code와 함께 종료됩니다.

```json
{
  "ok": false,
  "error": {
    "type": "NOT_FOUND",
    "message": "patent not found: US99999999X1"
  }
}
```

| Exit code | 의미 |
|-----------|------|
| `0` | 성공 |
| `1` | 일반 오류 |
| `4` | 특허 미발견 |
| `6` | 서버 오류 (봇 차단, 5xx) |

에러가 stderr로 분리되므로 stdout은 항상 순수한 데이터입니다. 파일 리디렉션이나 `jq` 파이프라인에서 에러 JSON 혼입 걱정 없이 사용할 수 있습니다.

```sh
# 안전: TSV 데이터만 파일에 저장, 에러는 터미널에 표시
while IFS= read -r num; do
  gp-cli lookup "$num" --format tsv --quiet
done < list.txt > results.tsv
```

---

## 스크립트 & 파이프라인

### 헤더 중복 없이 TSV 일괄 생성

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

### `jq`로 인용 특허번호 추출

```sh
gp-cli lookup US8725880B2 --field backward_citations --quiet \
  | jq -r '.[].publication_number'
```

### 독립항만 필터링

```sh
gp-cli lookup US12514139B2 --fields claims_structured --quiet \
  | jq '[.results.claims_structured[] | select(.type == "independent")]'
```

### 청구항 1과 직접 종속항만 추출

```sh
gp-cli lookup US12514139B2 --fields claims_structured --quiet \
  | jq '[.results.claims_structured[] | select(.number == "1" or (.depends_on // [] | any(. == "1")))]'
```

## Opt-in 구조화 필드

다음 여덟 필드는 기본 출력에 포함되지 않으며, `--field` 또는 `--fields`로 명시적으로 요청해야 합니다:

| 필드 | 스키마 |
|------|--------|
| `claims_structured` | `{"number": "1", "type": "independent"\|"dependent", "depends_on": ["N"], "text": "…"}` |
| `description_structured` | `{"number": "12", "id": "…", "text": "…"}` — `number`는 원문에 인쇄된 ¶ 번호(`id`가 아닌 `num` 속성). US 등록특허는 `p-0002` 같은 내부 id를 씀 |
| `description_sections` | `{"cross-reference": [...], "technical-field": [...], "background-art": [...], "summary-of-invention": [...], "description-of-drawings": [...], "description-of-embodiments": [...], "reference-signs-list": [...], "other": [...]}` |
| `events` | `[{"date": "2017-02-28", "type": "publication", "title": "Publication of US9584453B2", "publication_number": "US9584453B2"}, {"type": "legal-status", "title": "Active", "current": true}, …]` — Google Patents 타임라인: 출원, 공개, 등록, 양도, 법적 상태, 연장된 만료일 |
| `parent_applications` | `[{"application_number": "US12/774,700", "application_number_normalized": "US12774700", "relation_type": "Continuation", "publication_number": "US8510395B2", "priority_date": "2005-12-09", "filing_date": "2010-05-05", "title": "…"}]` — 직접 부모 출원만("Related Parent Applications") |
| `child_applications` | 같은 스키마 — 직접 자식 출원("Related Child Applications") |
| `priority_claims` | `relation_type`이 없는 같은 스키마 — 이 특허가 우선권을 주장하는 출원 전체("Applications Claiming Priority": 가출원, 조부모 출원, PCT, 외국 우선권), 대상 자신은 빼고 출원일 순 |
| `cpc_structured` | `[{"code": "G06Q10/107", "description": "Computer-aided management of electronic mailing [e-mailing]", "leaf": true, "first": true}, …]` — `cpc_codes`의 코드(같은 순서)와 페이지에 함께 표시된 설명. `leaf`는 특허에 부여된 코드(나머지는 그 상위 그룹), `first`는 Google이 첫 번째로 표시한 CPC. 같은 페이지에서 읽으므로 요청이 늘지 않음 |

`type`과 `depends_on`은 HTML `<claim-ref>` 태그를 통해 US/EP 특허에서만 감지됩니다. 번역 페이지(`--language en`)나 KR/JP/CN 원문에서는 이 마크업이 없어 해당 필드가 생략됩니다.

`description_sections`는 `description_structured`와 같은 형태의 문단(`{number, id?, text}`)을 명세서 섹션별로 묶습니다. JSON 키는 KIPO 섹션 이름을 따릅니다.

- **KR** 특허(원문 `/ko`, `--language en` 모두): KIPO XML 섹션 태그를 그대로 씁니다.
- **US, EP** 등 heading이 인쇄된 문헌: heading에서 나눕니다. `CROSS-REFERENCE TO RELATED APPLICATIONS` → `cross-reference`, `FIELD OF THE INVENTION` → `technical-field`, `BACKGROUND`/`DESCRIPTION OF RELATED ART` → `background-art`, `SUMMARY` → `summary-of-invention`, `BRIEF DESCRIPTION OF THE DRAWINGS` → `description-of-drawings`, `DETAILED DESCRIPTION`/`DESCRIPTION OF EMBODIMENTS` → `description-of-embodiments`, `REFERENCE SIGNS LIST` → `reference-signs-list`. 부제목(예: `EXAMPLE 1`)은 현재 섹션에 그대로 두고, 첫 heading 앞 문단은 `other`에 넣습니다.
- heading이 없는 문헌(예: EP1056049A2)은 섹션 태그가 있으면 태그를, 없으면 `{}`를 냅니다.

원문에 없는 섹션은 생략됩니다.

기본 필드 `family_id`는 페이지 Family 섹션 맨 위에 표시되는 패밀리 ID(`ID=38442005`)입니다. 같은 패밀리의 공보(다른 나라, continuation)는 같은 값을 가집니다. `family_applications`의 각 항목에는 `application_number_normalized`도 들어갑니다. 최상위 `application_number`와 같은 형식이라(`US12/127,343` → `US12127343`, `EP16720012.0A` → `EP167200120`) 문헌 사이에서 출원번호를 비교할 수 있습니다.

`parent_applications`, `child_applications`, `priority_claims`는 Google Patents의 출원 표를 보정 없이 그대로 옮깁니다(예: US8397264B2는 2016년 출원을 CIP "부모"로 표시). `relation_type` 값은 `Continuation`, `Continuation-In-Part`, `Division`, `Division-Into`, `A-371-Of-International`입니다. `parent_applications`에는 직접 부모만 있으므로, continuation 사슬 전체(예: US9584453B2: 가출원 US74898805P → US11/637,316 → US12/774,700)는 `priority_claims`로 봅니다. 같은 출원(같은 `application_number_normalized`)이 여러 행에 나오면 첫 행으로 합치고 빈 칸은 뒤 행에서 채웁니다. 공보가 없는 출원(가출원 등)은 `publication_number`와 `title`이 생략됩니다.

`cpc_structured`의 설명은 페이지에 표시된 그 코드 자체의 제목입니다. "using interferometric methods" 같은 하위 그룹 제목은 상위 제목과 함께 읽어야 하고, 일부 옛 코드는 설명이 비어 있습니다.

기본 필드 `priority_date`는 Google Patents가 표시하는 우선일입니다. continuation 모출원과 가출원까지 거슬러 올라간 가장 이른 날짜이므로(예: 2013-07-12 출원인 US9584453B2의 `priority_date`는 2005-12-09) 선행기술 기준일로 바로 쓸 수 있습니다.

```sh
gp-cli lookup US12514139B2 --fields claims_structured
gp-cli lookup US12514139B2 --fields claims_structured,description_structured
gp-cli lookup KR101436225B1 --fields description_sections
gp-cli lookup US9584453B2 --fields priority_date,events
gp-cli lookup US9584453B2 --fields parent_applications,child_applications,priority_claims
gp-cli lookup US9584453B2 --fields cpc_structured
gp-cli fields   # opt-in 필드 포함 전체 필드 목록 확인
```

### 데이터 품질 경고 (`_warnings`)

JSON 엔벨로프의 `ok`, `results` 옆에 `_warnings` 배열이 추가될 수 있습니다. 출력에 포함된 필드의 데이터 품질 문제를 알립니다. `claims_structured`를 요청하면 청구항 구조 문제를, `--description-format`이 `paragraphs`/`numbered`이면 설명 문단 문제를 알립니다. 필드와 관계없이, 페이지에 해당 섹션이 있는데 필드가 비었으면 `SECTION_PRESENT_BUT_EMPTY`를 남깁니다(데이터가 없는 것이 아니라 파싱 실패). `--fields`로 고르지 않은 필드의 경고는 빠집니다. 문제가 없으면 키 자체가 생략됩니다.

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

| 경고 코드 | 의미 |
|---|---|
| `TRANSLATED_PAGE_NO_TYPE_INFO` | 모든 청구항에 `type`이 없음 — 청구항 참조 마크업이 없는 기계번역 페이지나 OCR 텍스트(WO)라 `depends_on`도 없음 |
| `SUSPICIOUSLY_SHORT_CLAIM_TEXT` | 텍스트가 20자 이하인 청구항 존재 — 번역 아티팩트일 가능성 높음 |
| `DESCRIPTION_NO_SOURCE_NUMBERS` | `numbered` 설명: 원문에 인쇄된 ¶ 번호가 없어 `[P001]`, `[P002]`, …로 매김 |
| `DESCRIPTION_NOT_SEGMENTED` | `paragraphs`/`numbered` 설명: 문단을 하나도 파싱하지 못해 한 줄 텍스트를 대신 반환 |
| `SECTION_PRESENT_BUT_EMPTY` | 페이지에 섹션(`abstract`, `claims`, `description`, 제목 건수가 1 이상인 인용 표, `claims_structured`/`description_structured`)이 있는데 필드가 비었음 — 데이터 없음이 아니라 파싱 실패. 예: `claims: claims section present in the page but 0 claims parsed` |

---

## 설정 (프록시 / CA 인증서)

회사 내부망에서 프록시를 사용하는 경우:

```sh
gp-cli configure
```

설정 파일 위치: macOS `~/Library/Application Support/patent-cli/config.toml`, Linux `~/.config/patent-cli/config.toml`

```toml
[proxy]
https = "http://proxy.corp:8080"
http  = "http://proxy.corp:8080"

[ssl]
ca_bundle = "/path/to/ca.pem"

[request]
delay_ms = "3000-8000"  # 페이지 요청마다 대기: N 또는 "MIN-MAX" ms, 0은 대기 없음; 기본값은 1500–2500 무작위
block_cooldown_min = 120  # Google 차단 뒤 이 시간(분) 동안 요청하지 않음; 0은 끄기
```

---

## 버전 확인 & 업데이트

```sh
gp-cli --version
gp-cli update           # 최신 버전으로 자동 업데이트
gp-cli update --check   # 버전 정보만 확인 (업데이트 미진행)
```

`gp-cli update`는 `gp-cli configure`에서 설정한 프록시·CA 인증서 설정을 자동으로 사용합니다. 회사 내부망에서도 별도 조치 없이 업데이트 명령이 동작합니다.

---

## 제거 (Uninstall)

### macOS / Linux

```sh
curl -fsSL https://raw.githubusercontent.com/noaa/patent-cli/main/uninstall.sh | sh
```

바이너리(`~/.local/bin/gp-cli`)와 설정 디렉터리를 삭제합니다. `~/.zshrc` 또는 `~/.bashrc`의 `PATH` 항목은 안내 메시지를 참고해 직접 제거하세요.

### Windows

**PowerShell:**

```powershell
irm https://raw.githubusercontent.com/noaa/patent-cli/main/uninstall.ps1 | iex
```

**명령 프롬프트(CMD):**

```cmd
curl -fsSL https://raw.githubusercontent.com/noaa/patent-cli/main/uninstall.bat -o "%TEMP%\gp-cli-uninstall.bat" && "%TEMP%\gp-cli-uninstall.bat"
```

두 Windows 스크립트 모두 바이너리(`%LOCALAPPDATA%\gp-cli\gp-cli.exe`), 설정 디렉터리(`%APPDATA%\patent-cli`), `PATH` 레지스트리 항목을 자동으로 제거합니다.

---

## 개발

```sh
# 빌드
go build ./...
go build -o gp-cli ./cmd/gp-cli/

# 유닛 테스트 (네트워크 불필요)
go test ./internal/fetcher/ ./internal/formatter/ ./internal/parser/ -v

# 통합 테스트 (실제 Google Patents 접속 — 약 15초)
go test -tags integration ./tests/integration/ -v -timeout 300s

# MCP 서버 실행 (stdio — 입력 대기 상태면 정상)
gp-cli mcp
```

유닛 테스트: 특허번호 정규화, 봇 차단 감지, JSON/text/TSV 렌더링, 구조화 필드 경고, US/번역 청구항 및 설명 HTML 파싱 커버.

통합 테스트: 실제 특허를 대상으로 국가별(US/EP/KR/JP/CN/GB/DE/AU/BR/MX/TW/WO) 실행. NOT\_FOUND, `--minify`, `--fields`, `--language`, `claims_structured` / `description_structured` 케이스 포함.
