// Package reqlog appends one JSON line per Google request to a local log so
// that request volume can be compared with Google's 429/503 blocks.
//
// Every HTTP request made through fetcher.NewClient is logged by Transport.
// The log lives at os.UserConfigDir()/patent-cli/requests.jsonl.
// GP_CLI_REQUEST_LOG overrides the path; "off" disables logging.
package reqlog

import (
	"bytes"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"
)

// EnvPath names the environment variable that overrides the log path.
const EnvPath = "GP_CLI_REQUEST_LOG"

// snippetLen is the number of body bytes kept for non-200 or blocked responses.
const snippetLen = 2048

// Entry is one log line.
type Entry struct {
	TS        string            `json:"ts"`                // local time with offset, ms precision
	Event     string            `json:"event"`             // run | request | cache_hit | error | refused (budget; not sent) | unsent (transport could not send)
	RunID     string            `json:"run_id"`            // one per process
	Seq       int               `json:"seq,omitempty"`     // request order within the run
	PID       int               `json:"pid,omitempty"`     // run line only
	Argv      []string          `json:"argv,omitempty"`    // run line only
	Version   string            `json:"version,omitempty"` // run line only
	Proxy     string            `json:"proxy,omitempty"`   // run line only: proxy env in effect
	Command   string            `json:"cmd,omitempty"`
	Kind      string            `json:"kind,omitempty"`
	Method    string            `json:"method,omitempty"`
	URL       string            `json:"url,omitempty"`
	UA        string            `json:"ua,omitempty"` // browser | patent-cli | other
	CookiesIn []string          `json:"cookies_sent,omitempty"`
	WaitMs    int64             `json:"wait_ms,omitempty"` // throttle wait just before this request
	GapMs     int64             `json:"gap_ms,omitempty"`  // since the previous request in this run
	Status    int               `json:"status,omitempty"`
	LatencyMs int64             `json:"latency_ms,omitempty"`
	Bytes     int               `json:"bytes,omitempty"`
	CType     string            `json:"content_type,omitempty"`
	Blocked   bool              `json:"blocked,omitempty"` // 429/503/403 or a captcha/sorry page
	Headers   map[string]string `json:"headers,omitempty"` // selected response headers
	SetCookie []string          `json:"set_cookie,omitempty"`
	Snippet   string            `json:"snippet,omitempty"`
	Error     string            `json:"error,omitempty"`
}

var (
	mu       sync.Mutex
	runID    string
	command  string
	version  string
	seq      int
	started  bool
	lastReq  time.Time
	pendWait time.Duration
)

func init() {
	b := make([]byte, 4)
	rand.Read(b)
	runID = hex.EncodeToString(b)
}

// SetCommand records the subcommand name and the binary version for later entries.
func SetCommand(name, ver string) {
	mu.Lock()
	command, version = name, ver
	mu.Unlock()
}

// NoteWait records a throttle wait; it is attached to the next request entry.
func NoteWait(d time.Duration) {
	mu.Lock()
	pendWait += d
	mu.Unlock()
}

// Path returns the log path, or "" when logging is off. Unit tests (httptest
// servers) never log unless they set GP_CLI_REQUEST_LOG.
func Path() string {
	if p := os.Getenv(EnvPath); p != "" {
		if strings.EqualFold(p, "off") || p == "0" {
			return ""
		}
		return p
	}
	if testing.Testing() {
		return ""
	}
	base, err := os.UserConfigDir()
	if err != nil {
		return ""
	}
	return filepath.Join(base, "patent-cli", "requests.jsonl")
}

// Kind classifies a request URL.
func Kind(u string) string {
	switch {
	case strings.Contains(u, "patentimages."):
		return "asset"
	case strings.Contains(u, "/patent/"):
		return "patent_page"
	case strings.TrimRight(strings.TrimPrefix(strings.TrimPrefix(u, "https://"), "http://"), "/") == "patents.google.com":
		return "homepage"
	}
	return "other"
}

func write(e Entry) {
	path := Path()
	if path == "" {
		return
	}
	mu.Lock()
	defer mu.Unlock()
	now := time.Now()
	var lines []Entry
	if !started {
		started = true
		proxy := os.Getenv("HTTPS_PROXY")
		if proxy == "" {
			proxy = os.Getenv("https_proxy")
		}
		lines = append(lines, Entry{TS: stamp(now), Event: "run", RunID: runID, PID: os.Getpid(),
			Argv: os.Args, Version: version, Proxy: proxy, Command: command})
	}
	e.TS = stamp(now)
	e.RunID = runID
	if e.Command == "" {
		e.Command = command
	}
	if e.Event == "request" || e.Event == "error" {
		seq++
		e.Seq = seq
		e.WaitMs = pendWait.Milliseconds()
		pendWait = 0
		if !lastReq.IsZero() {
			e.GapMs = now.Sub(lastReq).Milliseconds() - e.LatencyMs
		}
		lastReq = now
	}
	lines = append(lines, e)

	var buf bytes.Buffer
	for _, l := range lines {
		b, err := json.Marshal(l)
		if err != nil {
			continue
		}
		buf.Write(b)
		buf.WriteByte('\n')
	}
	if os.MkdirAll(filepath.Dir(path), 0o700) != nil {
		return
	}
	f, err := os.OpenFile(path, os.O_APPEND|os.O_CREATE|os.O_WRONLY, 0o600)
	if err != nil {
		return
	}
	f.Write(buf.Bytes()) // one write per call keeps concurrent runs' lines whole
	f.Close()
}

// sleepFunc is time.Sleep, replaced in tests.
var sleepFunc = time.Sleep

func stamp(t time.Time) string {
	return t.Format("2006-01-02T15:04:05.000-07:00")
}

// Transport logs every request it carries. Bodies of HTML and JSON responses
// are buffered (the callers read them whole anyway) to detect block pages;
// other bodies stream through untouched.
type Transport struct {
	Base http.RoundTripper
}

// Wrap returns base wrapped in a logging Transport (base nil = http.DefaultTransport).
func Wrap(base http.RoundTripper) http.RoundTripper {
	if base == nil {
		base = http.DefaultTransport
	}
	return &Transport{Base: base}
}

var keepHeaders = []string{"Retry-After", "Location", "Server", "Cache-Control", "Date", "X-Content-Type-Options"}

func (t *Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	u := req.URL.String()
	e := Entry{Event: "request", Kind: Kind(u), Method: req.Method, URL: u, UA: uaKind(req.UserAgent())}
	for _, c := range req.Cookies() {
		e.CookiesIn = append(e.CookiesIn, c.Name)
	}
	if berr := Check(e.Kind); berr != nil {
		e.Event = "refused"
		e.Error = berr.Error()
		write(e)
		return nil, berr
	}
	start := time.Now()
	resp, err := t.Base.RoundTrip(req)
	e.LatencyMs = time.Since(start).Milliseconds()
	if err != nil {
		e.Event = "error"
		e.Error = err.Error()
		write(e)
		return nil, err
	}

	e.Status = resp.StatusCode
	e.CType = resp.Header.Get("Content-Type")
	for _, c := range resp.Cookies() {
		e.SetCookie = append(e.SetCookie, c.Name)
	}
	blockedStatus := resp.StatusCode == 403 || resp.StatusCode == 429 || resp.StatusCode == 503
	e.Headers = map[string]string{}
	for _, h := range keepHeaders {
		if v := resp.Header.Get(h); v != "" {
			e.Headers[h] = v
		}
	}
	if blockedStatus {
		// Keep every header of a block response: it is the evidence we lack.
		for k, v := range resp.Header {
			e.Headers[k] = strings.Join(v, ", ")
		}
	}

	ct := strings.ToLower(e.CType)
	if e.Kind != "asset" && (strings.Contains(ct, "html") || strings.Contains(ct, "json") || strings.Contains(ct, "text") || resp.StatusCode != 200) {
		body, rerr := io.ReadAll(resp.Body)
		resp.Body.Close()
		resp.Body = io.NopCloser(bytes.NewReader(body))
		e.Bytes = len(body)
		if rerr != nil {
			e.Error = rerr.Error()
		}
		sorry := bytes.Contains(body, []byte("unusual traffic")) || bytes.Contains(body, []byte("<title>Sorry...</title>"))
		e.Blocked = blockedStatus || sorry
		if resp.StatusCode != 200 || sorry {
			n := len(body)
			if n > snippetLen {
				n = snippetLen
			}
			e.Snippet = string(body[:n])
		}
	} else if resp.ContentLength > 0 {
		e.Bytes = int(resp.ContentLength)
		e.Blocked = blockedStatus
	} else {
		e.Blocked = blockedStatus
	}
	write(e)
	return resp, nil
}

func uaKind(ua string) string {
	switch {
	case strings.Contains(ua, "patent-cli"):
		return "patent-cli"
	case strings.Contains(ua, "Chrome/"):
		return "browser"
	case ua == "":
		return "none"
	}
	return "other"
}
