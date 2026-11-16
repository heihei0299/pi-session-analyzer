package main

import (
	"strings"
	"testing"
	"time"
)

func TestFmtCompact(t *testing.T) {
	cases := map[float64]string{
		0:          "0",
		999:        "999",
		9999:       "9,999",
		10000:      "10k",
		15500:      "15.5k",
		1000000:    "1M",
		1200000:    "1.2M",
		1000000000: "1B",
	}
	for in, want := range cases {
		if got := fmtCompact(in); got != want {
			t.Errorf("fmtCompact(%v) = %q, want %q", in, got, want)
		}
	}
}

func TestCostStates(t *testing.T) {
	if got, partial := costText(0, ""); got != unpricedLabel || partial {
		t.Errorf("zero cost = %q partial=%v", got, partial)
	}
	if got, partial := costText(0, "unpriced"); got != unpricedLabel || partial {
		t.Errorf("unpriced zero = %q partial=%v", got, partial)
	}
	if got, partial := costText(1.25, "unpriced"); got != "$1.25（含 unpriced 源）" || !partial {
		t.Errorf("partial cost = %q partial=%v", got, partial)
	}
	if got, partial := costText(0.000123, ""); got != "$0.000123" || partial {
		t.Errorf("priced cost = %q partial=%v", got, partial)
	}
}

func TestFmtTimestampIsLocal(t *testing.T) {
	saved := time.Local
	time.Local = time.UTC
	defer func() { time.Local = saved }()
	if got := fmtTimestamp("2026-08-01T10:05:00Z"); got != "2026-08-01 10:05:00" {
		t.Fatalf("timestamp = %q", got)
	}
	if got := fmtTimestamp("not a timestamp"); got != "not a timestamp" {
		t.Fatalf("invalid timestamp = %q", got)
	}
}

func TestFmtRate(t *testing.T) {
	if got := fmtRate(0.123456); got != "12.35%" && !strings.HasPrefix(got, "12.3") {
		t.Fatalf("rate = %q", got)
	}
}

func TestShortPath(t *testing.T) {
	if got := shortPath("/home/user/.pi/agent/sessions"); got != "…/sessions" {
		t.Fatalf("short path = %q", got)
	}
	if got := shortPath(""); got != "—" {
		t.Fatalf("empty short path = %q", got)
	}
}
