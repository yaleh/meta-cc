// Package techdebt counts technical-debt markers in Claude Code session tool
// output and source trees, and projects the result into aggregate stats.
//
// The package is split by concern:
//   - tech_debt.go   — shared result types and the marker regexp
//   - marker_scan.go — the per-language lexical marker scanner
//   - analyze.go     — session and source-dir analysis entry points
//   - result_merge.go — building/sorting and merging results
//   - stats.go       — the aggregate-only stats projection
package techdebt

import (
	"regexp"

	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
)

var markerPattern = regexp.MustCompile(`\b(TODO|FIXME|HACK|XXX)\b`)

// MarkerCount holds the count for a single debt marker label.
type MarkerCount struct {
	Label string `json:"label"`
	Count int    `json:"count"`
}

// Provenance identifies which scan bucket a FileDebt entry came from, so
// merged output is auditable (DIR-055).
type Provenance string

const (
	// ProvenanceSession marks entries counted from session-transcript tool
	// output text (GetTechDebt).
	ProvenanceSession Provenance = "session"
	// ProvenanceSource marks entries counted from a source-dir walk
	// (ScanSourceDir).
	ProvenanceSource Provenance = "source"
	// ProvenanceBoth marks entries whose path appeared in both the session
	// and source buckets (MergeTechDebtResults).
	ProvenanceBoth Provenance = "both"
)

// FileDebt holds per-file marker count for hotspot ranking. Provenance
// records which bucket produced the entry; it is omitted from JSON when
// unset (e.g. hand-built fixtures).
type FileDebt struct {
	File        string     `json:"file"`
	MarkerCount int        `json:"marker_count"`
	Provenance  Provenance `json:"provenance,omitempty"`
}

// TechDebtResult is the output of GetTechDebt. Provenance follows ADR-007:
// DataSource records the dominant provenance ("measured" — Markers and
// HotspotFiles are scanned directly from tool output text), and
// EstimatedFields lists the heuristic-derived fields by JSON name. OpenIssues
// is heuristic (error call with no subsequent success for the same tool), so
// session-scan results carry EstimatedFields ["open_issues"].
type TechDebtResult struct {
	Markers         []MarkerCount         `json:"markers"`
	HotspotFiles    []FileDebt            `json:"hotspot_files"`
	OpenIssues      int                   `json:"open_issues"`
	DataSource      provenance.DataSource `json:"data_source"`
	EstimatedFields []string              `json:"estimated_fields,omitempty"`
	// Warnings names any session files skipped during load (DIR-018).
	Warnings []string `json:"warnings,omitempty"`
}

// scannerToolNames is the set of tool names whose Output we scan for markers.
var scannerToolNames = map[string]bool{
	"Read":  true,
	"Edit":  true,
	"Write": true,
	"Bash":  true,
}
