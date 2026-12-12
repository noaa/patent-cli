package reqlog

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

var t0 = time.Date(2026, 10, 4, 12, 0, 0, 0, time.FixedZone("KST", 9*3600))

func line(at time.Time, kind string, status int, blocked bool) logLine {
	return logLine{Event: "request", Kind: kind, Status: status, Blocked: blocked, t: at}
}

func TestCheckCooldown(t *testing.T) {
	lim := Limits{BlockCooldown: 120 * time.Minute}
	blocked := []logLine{line(t0, "patent_page", 200, false), line(t0.Add(time.Minute), "patent_page", 503, true)}

	err := check(blocked, lim, t0.Add(30*time.Minute))
	var be *BudgetError
	if !errors.As(err, &be) || !be.Until.Equal(t0.Add(121*time.Minute)) || !strings.Contains(be.Message, "HTTP 503") {
		t.Fatalf("within cooldown: %v", err)
	}
	if err := check(blocked, lim, t0.Add(122*time.Minute)); err != nil {
		t.Errorf("after cooldown: %v", err)
	}
	recovered := append(blocked, line(t0.Add(10*time.Minute), "homepage", 200, false))
	if err := check(recovered, lim, t0.Add(11*time.Minute)); err != nil {
		t.Errorf("a success after the block ends the cooldown: %v", err)
	}
	if err := check(blocked, Limits{}, t0.Add(2*time.Minute)); err != nil {
		t.Errorf("cooldown disabled: %v", err)
	}
}

func TestTransportRefuses(t *testing.T) {
	resetState()
	limitsOnce.Do(func() { limits = Limits{BlockCooldown: 120 * time.Minute} })
	path := filepath.Join(t.TempDir(), "req.jsonl")
	t.Setenv(EnvPath, path)
	ts := time.Now().Add(-10 * time.Minute).Format("2006-01-02T15:04:05.000-07:00")
	os.WriteFile(path, []byte(fmt.Sprintf(`{"ts":%q,"event":"request","kind":"patent_page","status":503,"blocked":true}`+"\n", ts)), 0o600)

	hits := 0
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { hits++ }))
	defer srv.Close()
	client := &http.Client{Transport: Wrap(nil)}
	_, err := client.Get(srv.URL + "/patent/US1A")
	var be *BudgetError
	if !errors.As(err, &be) || hits != 0 {
		t.Fatalf("err %v, server hits %d", err, hits)
	}
	data, _ := os.ReadFile(path)
	if !strings.Contains(string(data), `"event":"refused"`) {
		t.Errorf("no refused line:\n%s", data)
	}

	t.Setenv(EnvBudget, "off")
	if _, err := client.Get(srv.URL + "/patent/US1A"); err != nil || hits != 1 {
		t.Errorf("%s=off: err %v, hits %d", EnvBudget, err, hits)
	}
}
