// Package guard samples filesystem usage and compares it to a threshold.
package guard

import (
	"errors"
	"fmt"
	"math"
	"syscall"
)

// ErrBadThreshold is returned when a max percentage falls outside 0..100.
var ErrBadThreshold = errors.New("threshold must be within 0..100")

// Usage is a single filesystem sample for one path.
type Usage struct {
	Mount string
	Total uint64
	Free  uint64
}

// UsedBytes returns the allocated byte count, clamped at zero.
func (u Usage) UsedBytes() uint64 {
	if u.Free >= u.Total {
		return 0
	}
	return u.Total - u.Free
}

// UsedPercent returns the used share of the filesystem as 0..100.
func (u Usage) UsedPercent() float64 {
	if u.Total == 0 {
		return 0
	}
	return float64(u.UsedBytes()) / float64(u.Total) * 100
}

// Result is the outcome of one threshold comparison.
type Result struct {
	Mount    string  `json:"mount"`
	UsedPct  float64 `json:"used_pct"`
	MaxPct   float64 `json:"max_pct"`
	Exceeded bool    `json:"exceeded"`
}

// ValidateThreshold rejects percentages outside the 0..100 range.
func ValidateThreshold(max float64) error {
	if math.IsNaN(max) || max < 0 || max > 100 {
		return fmt.Errorf("%w: got %g", ErrBadThreshold, max)
	}
	return nil
}

// Evaluate compares a sample against max and rounds the reported percentage.
func Evaluate(u Usage, max float64) (Result, error) {
	if err := ValidateThreshold(max); err != nil {
		return Result{}, err
	}
	pct := u.UsedPercent()
	return Result{
		Mount:    u.Mount,
		UsedPct:  round2(pct),
		MaxPct:   max,
		Exceeded: pct > max,
	}, nil
}

// ReadUsage samples the filesystem that backs path.
func ReadUsage(path string) (Usage, error) {
	var st syscall.Statfs_t
	if err := syscall.Statfs(path, &st); err != nil {
		return Usage{}, fmt.Errorf("statfs %q: %w", path, err)
	}
	block := uint64(st.Bsize)
	return Usage{
		Mount: path,
		Total: st.Blocks * block,
		Free:  st.Bavail * block,
	}, nil
}

func round2(v float64) float64 {
	return math.Round(v*100) / 100
}
