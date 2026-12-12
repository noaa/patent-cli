package reqlog

import (
	"bufio"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/area99/patent-cli/internal/config"
)

// The request budget reads the request log (all gp-cli processes write to it)
// and refuses a Google request before it is sent when Google blocked a request
// less than BlockCooldown ago and no request has succeeded since.
//
// Config [request] block_cooldown_min changes the cooldown (0 disables it);
// GP_CLI_BUDGET=off disables it. With the log off (GP_CLI_REQUEST_LOG=off)
// there is nothing to read and no budget.

// EnvBudget names the environment variable that disables the budget ("off").
const EnvBudget = "GP_CLI_BUDGET"

// BudgetPrefix starts every budget refusal message.
const BudgetPrefix = "gp-cli request budget"

// DefaultBlockCooldown is the wait after a block.
const DefaultBlockCooldown = 120 * time.Minute

// tailBytes is how much of the log end is read.
const tailBytes = 1 << 20

// BudgetError is returned (wrapped in *url.Error by http.Client) when the
// budget refuses a request. Nothing was sent to Google.
type BudgetError struct {
	Message string
	Until   time.Time
}

func (e *BudgetError) Error() string { return e.Message }

// Limits is the effective budget.
type Limits struct {
	BlockCooldown time.Duration // 0 = no cooldown
}

var (
	limitsOnce sync.Once
	limits     Limits
	limitsErr  error
	nowFunc    = time.Now
)

// CurrentLimits returns the limits from config (once per process).
func CurrentLimits() (Limits, error) {
	limitsOnce.Do(func() {
		limits = Limits{BlockCooldown: DefaultBlockCooldown}
		cfg, _ := config.Load()
		if v := cfg.Request.BlockCooldown; v != "" {
			n, err := strconv.Atoi(v)
			if err != nil || n < 0 {
				limitsErr = fmt.Errorf("config block_cooldown_min: %q is not a number of minutes", v)
				return
			}
			limits.BlockCooldown = time.Duration(n) * time.Minute
		}
	})
	return limits, limitsErr
}

// budgetOff reports whether the budget is disabled.
func budgetOff() bool {
	return strings.EqualFold(os.Getenv(EnvBudget), "off") || os.Getenv(EnvBudget) == "0"
}

// googleKinds are the request kinds Google rate-limits (patentimages assets are not).
var googleKinds = map[string]bool{"homepage": true, "patent_page": true}

// Check returns a *BudgetError when a request of kind must not be sent now.
func Check(kind string) error {
	if !googleKinds[kind] || budgetOff() {
		return nil
	}
	path := Path()
	if path == "" {
		return nil
	}
	lim, err := CurrentLimits()
	if err != nil {
		return &BudgetError{Message: BudgetPrefix + ": " + err.Error()}
	}
	if lim.BlockCooldown == 0 {
		return nil
	}
	mu.Lock()
	entries := readTail(path)
	mu.Unlock()
	return check(entries, lim, nowFunc())
}

type logLine struct {
	TS      string `json:"ts"`
	Event   string `json:"event"`
	Kind    string `json:"kind"`
	Status  int    `json:"status"`
	Blocked bool   `json:"blocked"`
	t       time.Time
}

func readTail(path string) []logLine {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	if st, err := f.Stat(); err == nil && st.Size() > tailBytes {
		f.Seek(st.Size()-tailBytes, io.SeekStart)
	}
	data, _ := io.ReadAll(f)
	if len(data) == tailBytes {
		// Drop the partial first line.
		if i := bytes.IndexByte(data, '\n'); i >= 0 {
			data = data[i+1:]
		}
	}
	var out []logLine
	sc := bufio.NewScanner(bytes.NewReader(data))
	sc.Buffer(make([]byte, 64*1024), 1<<20)
	for sc.Scan() {
		var l logLine
		if json.Unmarshal(sc.Bytes(), &l) != nil {
			continue
		}
		if (l.Event != "request" && l.Event != "error") || !googleKinds[l.Kind] {
			continue
		}
		t, err := time.Parse("2006-01-02T15:04:05.000-07:00", l.TS)
		if err != nil {
			continue
		}
		l.t = t
		out = append(out, l)
	}
	return out
}

func check(entries []logLine, lim Limits, now time.Time) error {
	if lim.BlockCooldown == 0 {
		return nil
	}
	var lastBlock *logLine
	for i := len(entries) - 1; i >= 0; i-- {
		e := &entries[i]
		if e.Event == "request" && e.Status == 200 && !e.Blocked {
			break // Google answered normally after the last block
		}
		if e.Blocked {
			lastBlock = e
			break
		}
	}
	if lastBlock == nil {
		return nil
	}
	until := lastBlock.t.Add(lim.BlockCooldown)
	if !now.Before(until) {
		return nil
	}
	return &BudgetError{Until: until, Message: fmt.Sprintf(
		"%s: Google blocked a request at %s (HTTP %d); no request is sent for %d min after a block, until %s. Not sent to Google. Set %s=off to override.",
		BudgetPrefix, lastBlock.t.Format("15:04"), lastBlock.Status, int(lim.BlockCooldown.Minutes()), until.Format("15:04"), EnvBudget)}
}
