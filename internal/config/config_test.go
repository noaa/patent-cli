package config

import (
	"strings"
	"testing"
)

func TestDelayRoundTrip(t *testing.T) {
	for _, delay := range []string{"3000", "3000-8000", "0"} {
		dumped := dumpToml(Config{Request: RequestConfig{Delay: delay}})
		if got := parseToml(dumped).Request.Delay; got != delay {
			t.Errorf("delay %q: round trip = %q\n%s", delay, got, dumped)
		}
	}
	if !strings.Contains(dumpToml(Config{Request: RequestConfig{Delay: "3000"}}), "delay_ms = 3000\n") {
		t.Error("numeric delay should be written unquoted")
	}
	if dumped := dumpToml(Config{}); strings.Contains(dumped, "[request]") {
		t.Errorf("empty delay should omit [request]:\n%s", dumped)
	}
}

func TestParseDelayForms(t *testing.T) {
	cfg := parseToml("[request]\ndelay_ms = \"3000-8000\"\n")
	if cfg.Request.Delay != "3000-8000" {
		t.Errorf("quoted range = %q, want 3000-8000", cfg.Request.Delay)
	}
	cfg = parseToml("[request]\ndelay_ms = 500\n")
	if cfg.Request.Delay != "500" {
		t.Errorf("bare int = %q, want 500", cfg.Request.Delay)
	}
}
