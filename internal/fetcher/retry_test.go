package fetcher

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestGetRetryPolicy(t *testing.T) {
	saved := retryWait429
	retryWait429 = 0
	t.Cleanup(func() { retryWait429 = saved })

	cases := []struct {
		name     string
		statuses []int
		requests int
		final    int
	}{
		{"503 is not retried", []int{503}, 1, 503},
		{"429 is retried once", []int{429, 200}, 2, 200},
		{"429 twice gives up", []int{429, 429, 200}, 2, 429},
	}
	for _, c := range cases {
		n := 0
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.WriteHeader(c.statuses[min(n, len(c.statuses)-1)])
			n++
		}))
		resp, err := get(srv.URL, Options{})
		srv.Close()
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		resp.Body.Close()
		if n != c.requests || resp.StatusCode != c.final {
			t.Errorf("%s: %d requests, status %d; want %d, %d", c.name, n, resp.StatusCode, c.requests, c.final)
		}
	}
}

func TestFetchHTMLBlockedStatus(t *testing.T) {
	for _, code := range []int{429, 503} {
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(code) }))
		origWait, origBase := retryWait429, baseURL
		retryWait429, baseURL = 0, srv.URL+"/patent"
		_, err := FetchHTML("US1A", Options{})
		retryWait429, baseURL = origWait, origBase
		srv.Close()
		if _, ok := err.(*BotBlockedError); !ok {
			t.Errorf("HTTP %d: got %T %v, want *BotBlockedError", code, err, err)
		}
	}
}
