package analyzer

import "github.com/yaleh/meta-cc/internal/analyzer/provenance"

// DataSource indicates whether a result field was derived from direct
// session-trace measurements ("measured") or from heuristic inference
// ("estimated"). Implements BAIME Layer 7 provenance tracking (ADR-007).
//
// The type lives in the provenance subpackage so every domain subpackage can
// share it without importing the facade; this alias preserves the historical
// analyzer.DataSource API.
type DataSource = provenance.DataSource

// Envelope is the shared ADR-007 provenance block (DataSource,
// EstimatedFields, Warnings) embedded anonymously by every analysis result.
// The alias preserves the facade API while the type lives in the provenance
// subpackage.
type Envelope = provenance.Envelope

const (
	// DataSourceMeasured indicates the value was computed by directly counting
	// or aggregating observable events from the session trace (tool calls,
	// entries, timestamps). High confidence; no inferential leap.
	DataSourceMeasured = provenance.DataSourceMeasured

	// DataSourceEstimated indicates the value was inferred via a heuristic
	// rule rather than directly observed. Examples: open-issue detection based
	// on "error with no subsequent success", context-switch detection based on
	// file-path proximity within 5 min. Lower confidence; treat as approximate.
	DataSourceEstimated = provenance.DataSourceEstimated
)
