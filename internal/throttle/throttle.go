// Package throttle spaces out requests to Google Patents to avoid IP blocks.
//
// Every page request is preceded by a random wait, including the first one in a
// process, so a shell loop calling gp-cli once per patent is spaced out as well.
package throttle

import (
	"fmt"
	"math/rand"
	"strconv"
	"strings"
	"time"

	"github.com/area99/patent-cli/internal/config"
	"github.com/area99/patent-cli/internal/reqlog"
)

// Range is a wait in milliseconds, drawn uniformly from [Min, Max] for each request.
// The zero Range disables waiting.
type Range struct {
	Min, Max int
}

// Default is the wait applied when config delay_ms is not set.
var Default = Range{Min: 1500, Max: 2500}

// Configured returns the wait from config delay_ms ("N" or "MIN-MAX" ms, "0"
// disables) when set, else Default. There is deliberately no CLI flag, so callers
// (including LLM agents) never need to choose a delay.
func Configured() (Range, error) {
	cfg, _ := config.Load()
	if cfg.Request.Delay == "" {
		return Default, nil
	}
	r, err := ParseRange(cfg.Request.Delay)
	if err != nil {
		return Range{}, fmt.Errorf("config delay_ms: %w", err)
	}
	return r, nil
}

// ParseRange parses "N" (fixed) or "MIN-MAX" milliseconds. "0" disables waiting.
func ParseRange(s string) (Range, error) {
	s = strings.TrimSpace(s)
	lo, hi, isRange := strings.Cut(s, "-")
	min, err1 := strconv.Atoi(strings.TrimSpace(lo))
	max, err2 := min, error(nil)
	if isRange {
		max, err2 = strconv.Atoi(strings.TrimSpace(hi))
	}
	if err1 != nil || err2 != nil || min < 0 || max < min {
		return Range{}, fmt.Errorf("invalid delay %q: use N or MIN-MAX milliseconds (e.g. 2000 or 3000-8000)", s)
	}
	return Range{Min: min, Max: max}, nil
}

// Wait sleeps for a duration drawn from r and returns it.
func Wait(r Range) time.Duration {
	if r.Max <= 0 {
		return 0
	}
	d := time.Duration(r.Min+rand.Intn(r.Max-r.Min+1)) * time.Millisecond
	time.Sleep(d)
	reqlog.NoteWait(d)
	return d
}
