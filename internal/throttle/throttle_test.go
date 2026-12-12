package throttle

import (
	"testing"
	"time"
)

func TestParseRange(t *testing.T) {
	cases := []struct {
		in      string
		want    Range
		wantErr bool
	}{
		{"2000", Range{2000, 2000}, false},
		{"3000-8000", Range{3000, 8000}, false},
		{" 1500 - 2500 ", Range{1500, 2500}, false},
		{"0", Range{0, 0}, false},
		{"8000-3000", Range{}, true},
		{"-5", Range{}, true},
		{"abc", Range{}, true},
		{"", Range{}, true},
	}
	for _, c := range cases {
		got, err := ParseRange(c.in)
		if (err != nil) != c.wantErr {
			t.Errorf("ParseRange(%q) error = %v, wantErr %v", c.in, err, c.wantErr)
			continue
		}
		if got != c.want {
			t.Errorf("ParseRange(%q) = %+v, want %+v", c.in, got, c.want)
		}
	}
}

func TestWait(t *testing.T) {
	if d := Wait(Range{}); d != 0 {
		t.Errorf("Wait(zero) = %v, want 0", d)
	}
	for i := 0; i < 5; i++ {
		d := Wait(Range{Min: 1, Max: 3})
		if d < time.Millisecond || d > 3*time.Millisecond {
			t.Errorf("Wait(1-3ms) = %v, want within [1ms, 3ms]", d)
		}
	}
}
