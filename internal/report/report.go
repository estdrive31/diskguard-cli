// Package report renders guard results as a stable JSON document.
package report

import (
	"encoding/json"
	"io"

	"github.com/estdrive31/diskguard-cli/internal/guard"
)

// Version is bumped when the document shape changes.
const Version = 1

// Document is the machine readable envelope printed by --json.
type Document struct {
	Version int            `json:"version"`
	OK      bool           `json:"ok"`
	Checks  []guard.Result `json:"checks"`
}

// New builds a document and folds every check into the ok flag.
func New(results []guard.Result) Document {
	ok := true
	for _, r := range results {
		if r.Exceeded {
			ok = false
			break
		}
	}
	if results == nil {
		results = []guard.Result{}
	}
	return Document{Version: Version, OK: ok, Checks: results}
}

// Write encodes doc as indented JSON followed by a newline.
func Write(w io.Writer, doc Document) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(doc)
}
