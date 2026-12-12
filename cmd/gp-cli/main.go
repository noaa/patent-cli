package main

import (
	"bufio"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/area99/patent-cli/internal/config"
	"github.com/area99/patent-cli/internal/excerpt"
	"github.com/area99/patent-cli/internal/fetcher"
	"github.com/area99/patent-cli/internal/formatter"
	"github.com/area99/patent-cli/internal/mcpserver"
	"github.com/area99/patent-cli/internal/parser"
	"github.com/area99/patent-cli/internal/reqlog"
	"github.com/area99/patent-cli/internal/throttle"
	"github.com/area99/patent-cli/internal/updater"
	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/spf13/cobra"
)

var version = "0.3.1"

const (
	exitOK           = 0
	exitGeneralError = 1
	exitNotFound     = 4
	exitServerError  = 6
)

var (
	verbose bool
	quiet   bool
	minify  bool
)

// nonEnglishCountryCodes lists country prefixes where patents are typically in a non-English language.
var nonEnglishCountryCodes = map[string]bool{
	"KR": true, "JP": true, "CN": true, "DE": true, "FR": true,
	"IT": true, "ES": true, "RU": true, "NL": true, "SE": true,
	"FI": true, "DK": true, "NO": true, "PL": true, "CZ": true,
	"HU": true, "PT": true, "RO": true, "TW": true, "BR": true,
	"MX": true, "AR": true, "IN": true, "IL": true, "TR": true,
}

func main() {
	root := &cobra.Command{
		Use:   "gp-cli",
		Short: "Google Patents CLI — fetch patent metadata by patent number",
		Long: `Google Patents CLI — fetch patent metadata by patent number.

Commands:
  lookup        Fetch metadata for a patent number (or bulk via --input-file)
  fields        List all available output fields
  configure     Set proxy / CA-cert options
  update        Update gp-cli to the latest release
  mcp           Run as an MCP server over stdio

Quick start:
  gp-cli lookup US12514139B2
  gp-cli lookup US20250350789 --format text
  gp-cli lookup US20250350789 --fields title,assignee
  gp-cli lookup --input-file patents.txt --format tsv --output-dir ./results
  gp-cli fields`,
		Version:       version,
		SilenceUsage:  true,
		SilenceErrors: true,
		PersistentPreRun: func(cmd *cobra.Command, args []string) {
			reqlog.SetCommand(cmd.Name(), version)
		},
	}

	root.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Print progress and debug logs to stderr")
	root.PersistentFlags().BoolVarP(&quiet, "quiet", "q", false, "Suppress progress messages on stderr")
	root.PersistentFlags().BoolVar(&minify, "minify", false, "Compact JSON output (no indentation)")

	root.AddCommand(
		lookupCmd(),
		fieldsCmd(),
		configureCmd(),
		updateCmd(),
		mcpCmd(),
	)

	if err := root.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, "Error:", err)
		os.Exit(1)
	}
}

func logf(format string, args ...interface{}) {
	if verbose {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}

func progressf(format string, args ...interface{}) {
	if !quiet {
		fmt.Fprintf(os.Stderr, format+"\n", args...)
	}
}

func exitError(errType, message string, code int) {
	formatter.PrintErrorJSON(errType, message)
	os.Exit(code)
}

func needsStructured(single string, fields []string) bool {
	for _, name := range formatter.StructuredFieldNames {
		if single == name {
			return true
		}
		for _, f := range fields {
			if f == name {
				return true
			}
		}
	}
	return false
}

// HTTP timeouts per request type.
const (
	pageTimeout = 15 * time.Second
)

// buildOpts constructs request options from config.
func buildOpts(timeout time.Duration) fetcher.Options {
	cfg, _ := config.Load()
	reqOpts := config.GetRequestOptions(cfg)
	return fetcher.Options{
		Timeout:  timeout,
		Proxies:  reqOpts.Proxies,
		CABundle: reqOpts.CABundle,
	}
}

func waitBeforeRequest(r throttle.Range) {
	if d := throttle.Wait(r); d > 0 {
		logf("delay: %dms", d.Milliseconds())
	}
}

// stopBulkOnBotBlock ends a bulk run once Google starts blocking: further requests
// would only extend the block. Exits with exitServerError.
func stopBulkOnBotBlock(message string, remaining []string, hint string) {
	formatter.PrintErrorJSON("SERVER_ERROR", message)
	fmt.Fprintf(os.Stderr, "Stopped: request blocked (by Google or the request budget); %d patent(s) not processed: %s\n",
		len(remaining), strings.Join(remaining, " "))
	if hint != "" {
		fmt.Fprintln(os.Stderr, hint)
	}
	os.Exit(exitServerError)
}

// readPatentFile reads patent numbers from a file, one per line.
// Blank lines and lines beginning with '#' are skipped.
func readPatentFile(path string) ([]string, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	var numbers []string
	scanner := bufio.NewScanner(f)
	for scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		numbers = append(numbers, line)
	}
	return numbers, scanner.Err()
}

// isNonEnglishPatent returns true when the patent number's country prefix suggests
// the native page language is not English.
func isNonEnglishPatent(patentNumber string) bool {
	upper := strings.ToUpper(strings.TrimSpace(patentNumber))
	if len(upper) >= 2 {
		return nonEnglishCountryCodes[upper[:2]]
	}
	return false
}

// ── lookup ────────────────────────────────────────────────────────────────────

func lookupCmd() *cobra.Command {
	var (
		fmt_         string
		singleField  string
		multiFields  []string
		outputDir    string
		language     string
		noHeader     bool
		inputFile    string
		descFormat   string
		skipExisting bool
		require      []string
		find         []string
		findIn       string
		findContext  int
		findAll      bool
		findMax      int
	)

	cmd := &cobra.Command{
		Use:   "lookup PATENT_NUMBER",
		Short: "Fetch Google Patents metadata for PATENT_NUMBER",
		Long: `Fetch Google Patents metadata for PATENT_NUMBER.
Use --input-file to process multiple patents from a file (one number per line).
A random 1500–2500 ms delay is applied before every request to avoid IP blocks.
A bulk run stops at the first bot-block response.

Examples:
  gp-cli lookup US20250350789
  gp-cli lookup US12514139B2 --format text
  gp-cli lookup US20250350789 --field title
  gp-cli lookup US20250350789 --fields title,assignee,filing_date
  gp-cli lookup US20250350789 --format tsv
  gp-cli lookup US12514139B2 --output-dir ./output
  gp-cli lookup US12514139B2 --format text --output-dir ./output
  gp-cli lookup US20090152362A1 --field description --description-format numbered
  gp-cli lookup US7211986B1 --find "seal*|waterproof|moisture" --find "coil*" --context 1 --format text

--find prints only the abstract, claims and description paragraphs that
contain a term, with their claim or paragraph numbers, instead of the page.
Each --find is one concept: alternatives joined with "|"; "seal*" matches
words starting with "seal"; "hall sensor" matches the words in order. Case
is ignored. Patterns that match nothing are reported as "no match", with how
many claims and paragraphs were searched. --context N adds N neighbouring
description paragraphs; --find-all prints only the parts matching every
--find (use it when one concept is common, like "coil"); --find-in limits the
parts (abstract,claims,description); --fields adds those fields. At most 25
matching parts are printed (--max-matches; 0 = all), so the output stays
readable; the per-pattern lists still name every match.
  gp-cli lookup --input-file patents.txt --format tsv --output-dir ./results
  gp-cli lookup --input-file patents.txt --fields title,assignee --format json
  gp-cli lookup --input-file pool.txt --output-dir ./docs --skip-existing \
      --require title,claims,description`,
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			patentNumbers, err := resolvePatentNumbers(args, inputFile)
			if err != nil {
				return err
			}
			isBulk := len(patentNumbers) > 1

			if err := formatter.ValidateDescriptionFormat(descFormat); err != nil {
				return err
			}
			delayRange, err := throttle.Configured()
			if err != nil {
				return err
			}
			if skipExisting && outputDir == "" {
				return fmt.Errorf("--skip-existing requires --output-dir")
			}
			var findGroups []excerpt.Group
			var findOpt excerpt.Options
			if len(find) > 0 {
				if findGroups, err = excerpt.Parse(find); err != nil {
					return err
				}
				if singleField != "" || outputDir != "" || fmt_ == "tsv" {
					return fmt.Errorf("--find prints excerpts: it cannot be used with --field, --output-dir or --format tsv")
				}
				for _, part := range strings.Split(findIn, ",") {
					if part = strings.TrimSpace(part); part == "" {
						continue
					}
					if !slices.Contains(excerpt.Parts, part) {
						return fmt.Errorf("invalid --find-in %q: comma-separated %s", part, strings.Join(excerpt.Parts, ", "))
					}
					findOpt.Parts = append(findOpt.Parts, part)
				}
				if findContext < 0 {
					return fmt.Errorf("--context must be 0 or more")
				}
				findOpt.Context = findContext
				findOpt.All = findAll
				if findMax < 0 {
					return fmt.Errorf("--max-matches must be 0 (all) or more")
				}
				findOpt.Max = findMax
			} else if cmd.Flags().Changed("find-in") || cmd.Flags().Changed("context") || findAll || cmd.Flags().Changed("max-matches") {
				return fmt.Errorf("--find-in, --context, --find-all and --max-matches need --find")
			}
			var requiredFields []string
			for _, token := range require {
				for _, f := range strings.Split(token, ",") {
					if f = strings.TrimSpace(f); f != "" {
						if !formatter.IsKnownField(f) {
							return fmt.Errorf("unknown --require field %q; run 'gp-cli fields' for available fields", f)
						}
						requiredFields = append(requiredFields, f)
					}
				}
			}
			// Multi-line descriptions would break TSV rows.
			if fmt_ == "tsv" && descFormat != "flat" && singleField == "" {
				return fmt.Errorf("--description-format %s cannot be used with --format tsv", descFormat)
			}

			// Parse --fields list once, outside the loop.
			var fieldsList []string
			for _, token := range multiFields {
				for _, f := range strings.Split(token, ",") {
					f = strings.TrimSpace(f)
					if f != "" {
						fieldsList = append(fieldsList, f)
					}
				}
			}
			requestsStructured := needsStructured(singleField, append(fieldsList, requiredFields...))

			var okCount, skipCount, existCount, errCount int
			var requireFailures []string
			firstTSVRow := true

		PATENTS:
			for i, patentNumber := range patentNumbers {
				if isBulk {
					progressf("[%d/%d] %s", i+1, len(patentNumbers), patentNumber)
				}

				if skipExisting {
					dest := formatter.OutputPath(outputDir, fmt_, patentNumber)
					if singleField != "" {
						dest = filepath.Join(outputDir, patentNumber+".txt")
					}
					if _, err := os.Stat(dest); err == nil {
						progressf("  → exists: %s (skipped)", dest)
						existCount++
						continue PATENTS
					}
				}

				waitBeforeRequest(delayRange)

				opts := buildOpts(pageTimeout)
				opts.Language = language

				html, fetchErr := fetcher.FetchHTML(patentNumber, opts)
				if fetchErr != nil {
					errType, message, code := classifyFetchError(fetchErr, patentNumber)
					if _, blocked := fetchErr.(*fetcher.BotBlockedError); blocked && isBulk {
						hint := ""
						if outputDir != "" {
							hint = "Rerun the same command with --skip-existing to resume."
						}
						stopBulkOnBotBlock(message, patentNumbers[i:], hint)
					}
					if isBulk {
						formatter.PrintErrorJSON(errType, message)
						if errType == "NOT_FOUND" {
							progressf("  → NOT_FOUND (skipped)")
							skipCount++
						} else {
							progressf("  → %s: %s (skipped)", errType, message)
							errCount++
						}
						continue PATENTS
					}
					exitError(errType, message, code)
				}

				data := parser.ParseAll(html)
				dm := formatter.ToDataMap(data)

				if requestsStructured {
					formatter.AddStructuredFields(dm, data)
				}
				formatter.ApplyDescriptionFormat(dm, data, descFormat) //nolint:errcheck // validated above

				// --require: an empty required field fails the patent; nothing is written.
				if missing := formatter.MissingFields(dm, requiredFields); len(missing) > 0 {
					msg := fmt.Sprintf("required field(s) empty for %s: %s", patentNumber, strings.Join(missing, ", "))
					formatter.PrintErrorJSON("MISSING_FIELDS", msg)
					if !isBulk {
						os.Exit(exitGeneralError)
					}
					progressf("  → MISSING_FIELDS: %s (not saved)", strings.Join(missing, ", "))
					requireFailures = append(requireFailures, patentNumber)
					continue PATENTS
				}

				// Hint: non-English patent without --language en loses claim structure.
				if requestsStructured && language == "" && isNonEnglishPatent(patentNumber) {
					for _, w := range dm.Warnings() {
						if w.Code == "TRANSLATED_PAGE_NO_TYPE_INFO" {
							fmt.Fprintf(os.Stderr,
								"Hint [%s]: non-English patent — use --language en for English machine translation (claim type/dependency data unavailable on translated pages)\n",
								patentNumber)
							break
						}
					}
				}

				// --find: excerpts instead of the page.
				if len(findGroups) > 0 {
					for _, f := range fieldsList {
						if _, ok := dm.Get(f); !ok {
							fmt.Fprintf(os.Stderr, "Unknown field: %q. Run 'gp-cli fields' for available fields.\n", f)
							os.Exit(exitGeneralError)
						}
					}
					res := excerpt.Find(data, findGroups, findOpt)
					rendered := renderFind(patentNumber, data, dm, fieldsList, res, fmt_)
					fmt.Println(rendered)
					okCount++
					continue PATENTS
				}

				// --field: single plain-text value.
				if singleField != "" {
					v, ok := dm.Get(singleField)
					if !ok {
						fmt.Fprintf(os.Stderr, "Unknown field: %q. Run 'gp-cli fields' for available fields.\n", singleField)
						if isBulk {
							errCount++
							continue PATENTS
						}
						os.Exit(exitGeneralError)
					}
					if outputDir != "" {
						if err := os.MkdirAll(outputDir, 0755); err != nil {
							fmt.Fprintf(os.Stderr, "Save error: %v\n", err)
							if isBulk {
								errCount++
								continue PATENTS
							}
							os.Exit(exitGeneralError)
						}
						dest := filepath.Join(outputDir, patentNumber+".txt")
						if err := os.WriteFile(dest, []byte(formatter.FieldToString(v)), 0644); err != nil {
							fmt.Fprintf(os.Stderr, "Save error: %v\n", err)
							if isBulk {
								errCount++
								continue PATENTS
							}
							os.Exit(exitGeneralError)
						}
						progressf("Saved: %s", dest)
					} else {
						formatter.PrintField(v)
					}
					okCount++
					continue PATENTS
				}

				// Validate requested field names.
				for _, f := range fieldsList {
					if _, ok := dm.Get(f); !ok {
						fmt.Fprintf(os.Stderr, "Unknown field: %q. Run 'gp-cli fields' for available fields.\n", f)
						if isBulk {
							errCount++
							continue PATENTS
						}
						os.Exit(exitGeneralError)
					}
				}

				out := formatter.SelectFields(dm, fieldsList)

				// In bulk TSV mode: omit header after the first successful row.
				effectiveNoHeader := noHeader
				if isBulk && fmt_ == "tsv" && !firstTSVRow {
					effectiveNoHeader = true
				}

				rendered := formatter.Render(out, fmt_, minify, effectiveNoHeader)
				if outputDir == "" {
					fmt.Println(rendered)
				} else {
					saved, saveErr := formatter.SaveToDir(out, fmt_, outputDir, patentNumber)
					if saveErr != nil {
						fmt.Fprintf(os.Stderr, "Save error: %v\n", saveErr)
						if isBulk {
							errCount++
							continue PATENTS
						}
						os.Exit(exitGeneralError)
					}
					progressf("Saved: %s", saved)
				}

				if fmt_ == "tsv" {
					firstTSVRow = false
				}
				okCount++
			}

			if isBulk {
				progressf("Bulk complete: %d ok, %d skipped (NOT_FOUND), %d already saved, %d missing required fields, %d errors",
					okCount, skipCount, existCount, len(requireFailures), errCount)
			}
			if len(requireFailures) > 0 {
				fmt.Fprintf(os.Stderr, "Missing required fields: %s\n", strings.Join(requireFailures, " "))
				os.Exit(exitGeneralError)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&fmt_, "format", "f", "json", "Output format: json (default), text, or tsv")
	cmd.Flags().StringVar(&singleField, "field", "", "Print a single field value as plain text (overrides --format)")
	cmd.Flags().StringArrayVar(&multiFields, "fields", nil, "Comma-separated field list. Repeatable: --fields title --fields abstract")
	cmd.Flags().StringVar(&language, "language", "", "Fetch patent in specified language via Google machine translation (e.g. 'en')")
	cmd.Flags().StringVarP(&outputDir, "output-dir", "o", "", "Save result to DIR; filename is derived from the patent number. Suppresses stdout output.")
	cmd.Flags().BoolVar(&noHeader, "no-header", false, "Omit the header row from TSV output (useful when appending in a loop)")
	cmd.Flags().StringVar(&inputFile, "input-file", "", "File with patent numbers to process in bulk (one per line; # comments and blank lines ignored)")
	cmd.Flags().BoolVar(&skipExisting, "skip-existing", false, "Skip patents whose output file already exists in --output-dir (resume an interrupted bulk run)")
	cmd.Flags().StringArrayVar(&require, "require", nil, "Comma-separated fields that must be non-empty; otherwise the patent is not saved, is listed at the end, and the exit code is 1")
	cmd.Flags().StringVar(&descFormat, "description-format", "flat", "Description layout: flat (single line), paragraphs (one per line), or numbered ('[0012] text' per line)")
	cmd.Flags().StringArrayVar(&find, "find", nil, "Print only the abstract, claims and description paragraphs containing these terms: one concept per --find, alternatives joined with |, trailing * for prefixes (repeatable)")
	cmd.Flags().StringVar(&findIn, "find-in", "", "With --find, the parts to search: comma-separated abstract, claims, description (default all)")
	cmd.Flags().IntVar(&findContext, "context", 0, "With --find, also print N description paragraphs before and after each match")
	cmd.Flags().IntVar(&findMax, "max-matches", 25, "With --find, print at most N matching parts (0 = all); the per-pattern lists still name every match")
	cmd.Flags().BoolVar(&findAll, "find-all", false, "With several --find, print only the parts that match every pattern (the per-pattern counts still cover all parts)")
	return cmd
}

// renderFind renders a --find result: json (default) or text.
func renderFind(number string, data parser.PatentData, dm *formatter.DataMap, fields []string, res excerpt.Result, format string) string {
	title := data.Title
	if format == "text" {
		out := excerpt.RenderText(number, title, res)
		if len(fields) > 0 {
			out = formatter.Render(formatter.SelectFields(dm, fields), "text", false, false) + "\n" + out
		}
		return out
	}
	env := map[string]interface{}{"publication_number": number, "title": title, "find": res.Groups, "searched": res.Searched, "matches": res.Hits}
	keys := []string{"publication_number", "title", "fields", "find", "searched", "matches"}
	if len(fields) > 0 {
		var sel interface{}
		_ = json.Unmarshal([]byte(formatter.Render(formatter.SelectFields(dm, fields), "json", true, false)), &sel)
		env["fields"] = sel
	}
	return formatter.MarshalOrdered(env, keys, minify)
}

func fieldsCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "fields",
		Short: "List all available output fields and their labels",
		RunE: func(cmd *cobra.Command, args []string) error {
			for _, key := range formatter.FieldOrder {
				label := formatter.LabelFor(key)
				fmt.Printf("  %-25s %s\n", key, label)
			}
			fmt.Println()
			fmt.Println("Opt-in structured fields (use --field or --fields to request):")
			for _, key := range formatter.StructuredFieldNames {
				label := formatter.LabelFor(key)
				fmt.Printf("  %-25s %s\n", key, label)
			}
			return nil
		},
	}
}

// ── configure ─────────────────────────────────────────────────────────────────

func configureCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "configure",
		Short: "Interactively set proxy, CA-cert, and request delay options and save to config file",
		Long: `Interactively set proxy, CA-cert, and request delay options and save to config file.

Press Enter with no value to skip a field.
Existing values are shown as defaults.`,
		RunE: func(cmd *cobra.Command, args []string) error {
			existing, _ := config.Load()
			scanner := bufio.NewScanner(os.Stdin)

			configPath, err := config.ConfigPath()
			if err != nil {
				return err
			}

			fmt.Println("Google Patent CLI — Configuration")
			fmt.Println(strings.Repeat("─", 40))
			fmt.Println("Config file:", configPath)
			fmt.Println()

			httpsProxy := prompt(scanner, "HTTPS proxy URL", existing.Proxy.HTTPS)
			httpProxy := prompt(scanner, "HTTP  proxy URL", existing.Proxy.HTTP)
			caBundle := prompt(scanner, "CA bundle file path", existing.SSL.CABundle)

			delay := prompt(scanner, "Request delay in ms: N or MIN-MAX, 0 = disabled (empty = default 1500-2500)", existing.Request.Delay)
			if delay != "" {
				if _, err := throttle.ParseRange(delay); err != nil {
					return err
				}
			}

			// Keep the [request] keys this prompt does not ask about.
			req := existing.Request
			req.Delay = delay
			newCfg := config.Config{
				Proxy:   config.ProxyConfig{HTTPS: httpsProxy, HTTP: httpProxy},
				SSL:     config.SSLConfig{CABundle: caBundle},
				Request: req,
			}

			if httpsProxy == "" && httpProxy == "" && caBundle == "" && delay == "" {
				fmt.Println("\nNo values entered — config file not saved.")
				return nil
			}

			if err := config.Save(newCfg); err != nil {
				return fmt.Errorf("failed to save config: %w", err)
			}
			fmt.Println("\nConfig saved:", configPath)
			fmt.Println()
			if httpsProxy != "" {
				fmt.Println("  proxy.https =", httpsProxy)
			}
			if httpProxy != "" {
				fmt.Println("  proxy.http =", httpProxy)
			}
			if caBundle != "" {
				fmt.Println("  ssl.ca_bundle =", caBundle)
			}
			if delay != "" {
				fmt.Println("  request.delay_ms =", delay)
			}
			return nil
		},
	}
}

// ── update ────────────────────────────────────────────────────────────────────

func updateCmd() *cobra.Command {
	var checkOnly bool

	cmd := &cobra.Command{
		Use:   "update",
		Short: "Check for a newer release and update gp-cli in-place",
		Long: `Check GitHub for a newer release of gp-cli and, if found, download and
replace the running binary in-place.

Examples:
  gp-cli update           # check and update automatically
  gp-cli update --check   # only print version info, do not update`,
		RunE: func(cmd *cobra.Command, args []string) error {
			fmt.Fprintf(os.Stderr, "Current version: %s\n", version)
			fmt.Fprintf(os.Stderr, "Checking for updates...\n")

			opts := buildOpts(15 * time.Second)
			latestTag, err := updater.LatestTag(opts)
			if err != nil {
				return fmt.Errorf("could not reach GitHub: %w", err)
			}

			if !updater.HasUpdate(version, latestTag) {
				fmt.Fprintf(os.Stderr, "Already up to date (%s).\n", version)
				return nil
			}

			fmt.Fprintf(os.Stderr, "New version available: %s\n", latestTag)

			if checkOnly {
				fmt.Fprintf(os.Stderr, "Run 'gp-cli update' (without --check) to install.\n")
				return nil
			}

			if err := updater.Do(latestTag, opts); err != nil {
				return fmt.Errorf("update failed: %w", err)
			}

			fmt.Fprintf(os.Stderr, "Updated to %s. Restart your terminal if needed.\n", latestTag)
			return nil
		},
	}

	cmd.Flags().BoolVar(&checkOnly, "check", false, "Only check for a new version; do not download or install")
	return cmd
}

// ── mcp ───────────────────────────────────────────────────────────────────────

func mcpCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "mcp",
		Short: "Run as an MCP server over stdio (for Claude Code / Codex / Antigravity integration)",
		Long: `Start gp-cli as a Model Context Protocol (MCP) server.

Communicates over stdin/stdout using newline-delimited JSON-RPC.
Intended to be launched by an MCP host (Claude Code, Codex, Antigravity CLI, etc.)
via the mcpServers configuration, not run directly.

Exposed tools:
  patent_lookup   Fetch patent metadata by patent number
  patent_fields   List all available output field names

Example plugin.json entry:
  "mcpServers": {
    "patent-cli": { "command": "gp-cli", "args": ["mcp"] }
  }`,
		RunE: func(cmd *cobra.Command, args []string) error {
			srv := mcpserver.Build(version)
			session, err := srv.Connect(context.Background(), &mcp.StdioTransport{}, nil)
			if err != nil {
				return fmt.Errorf("mcp server connect: %w", err)
			}
			if err := session.Wait(); err != nil && !isClosedErr(err) {
				return fmt.Errorf("mcp server: %w", err)
			}
			return nil
		},
	}
}

// ── helpers ───────────────────────────────────────────────────────────────────

func prompt(scanner *bufio.Scanner, label, defaultVal string) string {
	if defaultVal != "" {
		fmt.Printf("%s [%s]: ", label, defaultVal)
	} else {
		fmt.Printf("%s: ", label)
	}
	if scanner.Scan() {
		line := strings.TrimSpace(scanner.Text())
		if line == "" {
			return defaultVal
		}
		return line
	}
	return defaultVal
}

// isClosedErr returns true for errors that indicate a normal MCP session shutdown
// (client closed the connection or EOF on stdin).
func isClosedErr(err error) bool {
	if err == nil {
		return false
	}
	s := err.Error()
	return strings.Contains(s, "EOF") ||
		strings.Contains(s, "server is closing") ||
		strings.Contains(s, "use of closed")
}

// resolvePatentNumbers returns the list of patent numbers to process.
// If inputFile is set, numbers are read from the file; otherwise args[0] is used.
func resolvePatentNumbers(args []string, inputFile string) ([]string, error) {
	if inputFile != "" {
		if len(args) > 0 {
			return nil, fmt.Errorf("cannot combine PATENT_NUMBER argument with --input-file")
		}
		nums, err := readPatentFile(inputFile)
		if err != nil {
			return nil, fmt.Errorf("reading input file: %w", err)
		}
		if len(nums) == 0 {
			return nil, fmt.Errorf("no patent numbers found in %q", inputFile)
		}
		return nums, nil
	}
	if len(args) != 1 {
		return nil, fmt.Errorf("accepts 1 arg(s), received %d; use --input-file to process multiple patents", len(args))
	}
	return []string{args[0]}, nil
}

// classifyFetchError maps a fetch error to (errType, message, exitCode).
func classifyFetchError(err error, patentNumber string) (errType, message string, code int) {
	switch err.(type) {
	case *fetcher.PatentNotFoundError:
		return "NOT_FOUND", "patent not found: " + patentNumber, exitNotFound
	case *fetcher.BotBlockedError:
		return "SERVER_ERROR", err.Error(), exitServerError
	default:
		return "NETWORK_ERROR", fmt.Sprintf("network error: %v", err), exitGeneralError
	}
}
