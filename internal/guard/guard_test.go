package guard

import (
	"errors"
	"math"
	"testing"
)

func TestUsedPercent(t *testing.T) {
	cases := []struct {
		name string
		u    Usage
		want float64
	}{
		{"half", Usage{Total: 200, Free: 100}, 50},
		{"empty", Usage{Total: 0, Free: 0}, 0},
		{"free above total", Usage{Total: 100, Free: 250}, 0},
		{"full", Usage{Total: 100, Free: 0}, 100},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := tc.u.UsedPercent(); math.Abs(got-tc.want) > 1e-9 {
				t.Fatalf("UsedPercent() = %v, want %v", got, tc.want)
			}
		})
	}
}

func TestEvaluate(t *testing.T) {
	u := Usage{Mount: "/var", Total: 1000, Free: 120}
	res, err := Evaluate(u, 85)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if !res.Exceeded {
		t.Fatalf("expected threshold breach, got %+v", res)
	}
	if res.UsedPct != 88 {
		t.Fatalf("UsedPct = %v, want 88", res.UsedPct)
	}
	if res.MaxPct != 85 {
		t.Fatalf("MaxPct = %v, want 85", res.MaxPct)
	}
	if res.Mount != "/var" {
		t.Fatalf("Mount = %q, want /var", res.Mount)
	}
}

func TestEvaluateUnderThreshold(t *testing.T) {
	res, err := Evaluate(Usage{Mount: "/srv", Total: 1000, Free: 500}, 85)
	if err != nil {
		t.Fatalf("Evaluate() error = %v", err)
	}
	if res.Exceeded {
		t.Fatalf("unexpected breach: %+v", res)
	}
}

func TestEvaluateRejectsBadThreshold(t *testing.T) {
	for _, max := range []float64{-1, 100.5, math.NaN()} {
		if _, err := Evaluate(Usage{Total: 1}, max); !errors.Is(err, ErrBadThreshold) {
			t.Fatalf("max=%v err = %v, want ErrBadThreshold", max, err)
		}
	}
}
