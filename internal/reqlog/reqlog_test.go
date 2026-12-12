package reqlog

import (
	"bufio"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func readEntries(t *testing.T, path string) []Entry {
	t.Helper()
	f, err := os.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	var out []Entry
	sc := bufio.NewScanner(f)
	sc.Buffer(make([]byte, 1<<20), 1<<20)
	for sc.Scan() {
		var e Entry
		if err := json.Unmarshal(sc.Bytes(), &e); err != nil {
			t.Fatalf("bad line %q: %v", sc.Text(), err)
		}
		out = append(out, e)
	}
	return out
}

func TestTransportLogsBlockAndKeepsBody(t *testing.T) {
	resetState()
	path := filepath.Join(t.TempDir(), "req.jsonl")
	t.Setenv(EnvPath, path)
	t.Setenv(EnvBudget, "off")

	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/patent/US2A" {
			w.Header().Set("Content-Type", "text/html")
			io.WriteString(w, "<html>ok</html>")
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Header().Set("Retry-After", "3600")
		w.WriteHeader(503)
		io.WriteString(w, "<html><title>Sorry...</title>unusual traffic</html>")
	}))
	defer srv.Close()

	client := &http.Client{Transport: Wrap(nil)}
	NoteWait(1500 * time.Millisecond)
	resp, err := client.Get(srv.URL + "/patent/US2A")
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	resp, err = client.Get(srv.URL + "/patent/US1A")
	if err != nil {
		t.Fatal(err)
	}
	body, _ := io.ReadAll(resp.Body)
	resp.Body.Close()
	if string(body) != "<html><title>Sorry...</title>unusual traffic</html>" {
		t.Fatalf("caller lost the body: %q", body)
	}

	es := readEntries(t, path)
	if len(es) != 3 || es[0].Event != "run" {
		t.Fatalf("entries = %+v", es)
	}
	x, p := es[1], es[2]
	if x.Kind != "patent_page" || x.Status != 200 || x.Blocked || x.WaitMs != 1500 || x.Seq != 1 {
		t.Errorf("first entry = %+v", x)
	}
	if p.Kind != "patent_page" || p.Status != 503 || !p.Blocked || p.Headers["Retry-After"] != "3600" || p.Snippet == "" || p.Seq != 2 || p.WaitMs != 0 {
		t.Errorf("block entry = %+v", p)
	}
}

func TestKind(t *testing.T) {
	for u, want := range map[string]string{
		"https://patents.google.com/":                             "homepage",
		"https://patents.google.com":                              "homepage",
		"https://patents.google.com/patent/US9014905B1/en":        "patent_page",
		"https://patentimages.storage.googleapis.com/a/b/US1.pdf": "asset",
	} {
		if got := Kind(u); got != want {
			t.Errorf("Kind(%q) = %q, want %q", u, got, want)
		}
	}
}

func TestOff(t *testing.T) {
	t.Setenv(EnvPath, "off")
	if Path() != "" {
		t.Fatal("off should disable logging")
	}
}

// resetState clears the per-process log state so each test starts a new run.
func resetState() {
	mu.Lock()
	started, seq, lastReq, pendWait = false, 0, time.Time{}, 0
	mu.Unlock()
}
