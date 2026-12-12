package fetcher

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/area99/patent-cli/internal/reqlog"
)

var baseURL = "https://patents.google.com/patent" // var for tests

// A 429 is retried once after a long wait; short repeated retries extend
// Google's rate limit. Other statuses (503 = blocked) are returned at once.
var retryWait429 = 60 * time.Second

const maxRetries429 = 1

var pub6DigitRE = regexp.MustCompile(`^(US)(\d{4})(\d{6})([A-Z]\d*)?$`)
var nonAlphanumRE = regexp.MustCompile(`[^A-Z0-9]`)

// PatentNotFoundError is returned when the patent page returns 404.
type PatentNotFoundError struct {
	PatentNumber string
}

func (e *PatentNotFoundError) Error() string {
	return fmt.Sprintf("patent not found: %s", e.PatentNumber)
}

// BotBlockedError is returned when Google detects automated access, or when the
// request budget (internal/reqlog) refused to send the request; Reason then
// says which.
type BotBlockedError struct {
	Reason string
}

func (e *BotBlockedError) Error() string {
	if e.Reason != "" {
		return e.Reason
	}
	return "request blocked by Google (bot detection / rate limiting); try again later or increase delay_ms in config"
}

// FetchError wraps network or HTTP errors.
type FetchError struct {
	Message string
}

func (e *FetchError) Error() string {
	return e.Message
}

// Options controls HTTP behavior.
type Options struct {
	Timeout  time.Duration
	Proxies  map[string]string
	CABundle string
	Language string // if set, appends /<language> to the patent URL (e.g. "en" for machine translation)
}

// NormalizeForURL converts a patent number to the Google Patents URL format.
// US publication numbers with a 6-digit sequence are zero-padded to 7 digits.
func NormalizeForURL(patentNumber string) string {
	clean := nonAlphanumRE.ReplaceAllString(strings.ToUpper(patentNumber), "")
	m := pub6DigitRE.FindStringSubmatch(clean)
	if m != nil {
		country, year, seq6, kind := m[1], m[2], m[3], m[4]
		for len(seq6) < 7 {
			seq6 = "0" + seq6
		}
		return country + year + seq6 + kind
	}
	return clean
}

// NewClient builds an http.Client with proxy and CA settings from opts.
// Falls back to environment-based proxy (HTTPS_PROXY / HTTP_PROXY) when no
// explicit proxy is configured.
func NewClient(opts Options) (*http.Client, error) {
	transport := &http.Transport{}

	if opts.CABundle != "" {
		caCert, err := os.ReadFile(opts.CABundle)
		if err != nil {
			return nil, &FetchError{Message: fmt.Sprintf("failed to read CA bundle: %v", err)}
		}
		pool := x509.NewCertPool()
		pool.AppendCertsFromPEM(caCert)
		transport.TLSClientConfig = &tls.Config{RootCAs: pool}
	}

	transport.Proxy = func(req *http.Request) (*url.URL, error) {
		if p, ok := opts.Proxies[req.URL.Scheme]; ok {
			return url.Parse(p)
		}
		return http.ProxyFromEnvironment(req)
	}

	timeout := opts.Timeout
	if timeout == 0 {
		timeout = 15 * time.Second
	}

	return &http.Client{Transport: reqlog.Wrap(transport), Timeout: timeout}, nil
}

func get(targetURL string, opts Options) (*http.Response, error) {
	client, err := NewClient(opts)
	if err != nil {
		return nil, err
	}

	for attempt := 0; attempt <= maxRetries429; attempt++ {
		req, err := http.NewRequest("GET", targetURL, nil)
		if err != nil {
			return nil, &FetchError{Message: err.Error()}
		}
		req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; patent-cli/1.0)")

		resp, err := client.Do(req)
		if err != nil {
			var budget *reqlog.BudgetError
			if errors.As(err, &budget) {
				return nil, &BotBlockedError{Reason: budget.Message}
			}
			return nil, &FetchError{Message: err.Error()}
		}

		// The retry is skipped while the request budget is in its post-block cooldown.
		if resp.StatusCode == 429 && attempt < maxRetries429 && reqlog.Check(reqlog.Kind(targetURL)) == nil {
			resp.Body.Close()
			time.Sleep(retryWait429)
			reqlog.NoteWait(retryWait429)
			continue
		}
		return resp, nil
	}
	return nil, &FetchError{Message: "max retries exceeded"}
}

// FetchHTML fetches the Google Patents page and returns its HTML.
func FetchHTML(patentNumber string, opts Options) (string, error) {
	normalized := NormalizeForURL(patentNumber)
	targetURL := fmt.Sprintf("%s/%s", baseURL, normalized)
	if opts.Language != "" {
		targetURL = fmt.Sprintf("%s/%s/%s", baseURL, normalized, opts.Language)
	}

	resp, err := get(targetURL, opts)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode == 404 {
		return "", &PatentNotFoundError{PatentNumber: patentNumber}
	}
	if resp.StatusCode == 429 || resp.StatusCode == 503 {
		return "", &BotBlockedError{Reason: fmt.Sprintf("HTTP %d for %s: request blocked by Google", resp.StatusCode, targetURL)}
	}
	if resp.StatusCode != 200 {
		return "", &FetchError{Message: fmt.Sprintf("HTTP %d for %s", resp.StatusCode, targetURL)}
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", &FetchError{Message: err.Error()}
	}
	html := string(body)
	if isBotBlocked(html) {
		return "", &BotBlockedError{}
	}
	return html, nil
}

// isBotBlocked reports whether the HTML is Google's bot-detection / rate-limit page.
// Google returns HTTP 200 for this page, so status code alone is insufficient.
func isBotBlocked(html string) bool {
	// <title>Sorry...</title> is the canonical marker on the block page.
	// Also catch the fallback text Google embeds in the body.
	return strings.Contains(html, "<title>Sorry...</title>") ||
		strings.Contains(html, "Our systems have detected unusual traffic")
}
