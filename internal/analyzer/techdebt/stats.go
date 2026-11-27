package techdebt

import (
	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
)

// TechDebtStats holds aggregate-only tech debt output: marker counts (bounded
// to the four known marker labels) and a hotspot file *count*, omitting the
// full HotspotFiles path list — which can grow to one entry per matched file
// across an entire scanned source tree — and any other per-item detail
// (DIR-042). Provenance is preserved per ADR-007: DataSource and
// EstimatedFields pass through from the source result.
type TechDebtStats struct {
	MarkerCount      int                   `json:"marker_count"`
	Markers          []MarkerCount         `json:"markers"`
	HotspotFileCount int                   `json:"hotspot_file_count"`
	OpenIssueCount   int                   `json:"open_issue_count"`
	DataSource       provenance.DataSource `json:"data_source"`
	EstimatedFields  []string              `json:"estimated_fields,omitempty"`
	// Warnings names any session files skipped during load (DIR-018).
	Warnings []string `json:"warnings,omitempty"`
}

// TechDebtResultStats converts an already-computed TechDebtResult (which may
// already be a session+source_dir merge, per MergeTechDebtResults) into an
// aggregate-only stats view with no per-file hotspot list.
func TechDebtResultStats(result *TechDebtResult) *TechDebtStats {
	total := 0
	for _, m := range result.Markers {
		total += m.Count
	}
	return &TechDebtStats{
		MarkerCount:      total,
		Markers:          result.Markers,
		HotspotFileCount: len(result.HotspotFiles),
		OpenIssueCount:   result.OpenIssues,
		DataSource:       result.DataSource,
		EstimatedFields:  techDebtStatsEstimatedFields(result.EstimatedFields),
		Warnings:         result.Warnings,
	}
}

func techDebtStatsEstimatedFields(fields []string) []string {
	mapped := make([]string, 0, len(fields))
	for _, field := range fields {
		switch field {
		case "markers":
			mapped = append(mapped, "markers", "marker_count")
		case "hotspot_files":
			mapped = append(mapped, "hotspot_file_count")
		case "open_issues":
			mapped = append(mapped, "open_issue_count")
		}
	}
	return mapped
}
