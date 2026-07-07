package main

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestRunUsageError(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run(nil, &out, &errOut); code != exitError {
		t.Fatalf("run() = %d, want %d", code, exitError)
	}
	if !strings.Contains(errOut.String(), "usage:") {
		t.Fatalf("missing usage hint: %q", errOut.String())
	}
}

func TestRunJSON(t *testing.T) {
	dir := t.TempDir()
	var out, errOut bytes.Buffer
	code := run([]string{"--json", "--max", "100", dir}, &out, &errOut)
	if code != exitOK {
		t.Fatalf("run() = %d, want %d (stderr %q)", code, exitOK, errOut.String())
	}
	var doc struct {
		Version int  `json:"version"`
		OK      bool `json:"ok"`
		Checks  []struct {
			Mount    string  `json:"mount"`
			UsedPct  float64 `json:"used_pct"`
			MaxPct   float64 `json:"max_pct"`
			Exceeded bool    `json:"exceeded"`
		} `json:"checks"`
	}
	if err := json.Unmarshal(out.Bytes(), &doc); err != nil {
		t.Fatalf("decode report: %v", err)
	}
	if doc.Version != 1 || !doc.OK || len(doc.Checks) != 1 {
		t.Fatalf("unexpected document: %+v", doc)
	}
	if doc.Checks[0].Mount != dir {
		t.Fatalf("mount = %q, want %q", doc.Checks[0].Mount, dir)
	}
}

func TestRunBadThreshold(t *testing.T) {
	var out, errOut bytes.Buffer
	if code := run([]string{"--max", "120", t.TempDir()}, &out, &errOut); code != exitError {
		t.Fatalf("run() = %d, want %d", code, exitError)
	}
	if out.Len() != 0 {
		t.Fatalf("stdout should stay empty, got %q", out.String())
	}
}
