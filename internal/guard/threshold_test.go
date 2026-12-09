package guard

import (
	"errors"
	"testing"
)

func TestValidateThresholdBounds(t *testing.T) {
	cases := []struct {
		name string
		max  float64
		want error
	}{
		{"zero", 0, nil},
		{"default", 85, nil},
		{"upper edge", 100, nil},
		{"below zero", -0.1, ErrBadThreshold},
		{"above hundred", 100.1, ErrBadThreshold},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := ValidateThreshold(tc.max)
			if tc.want == nil {
				if err != nil {
					t.Fatalf("max=%v err = %v, want nil", tc.max, err)
				}
				return
			}
			if !errors.Is(err, tc.want) {
				t.Fatalf("max=%v err = %v, want %v", tc.max, err, tc.want)
			}
		})
	}
}
