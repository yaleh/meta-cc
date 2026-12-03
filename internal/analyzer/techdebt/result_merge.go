package techdebt

import (
	"sort"

	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
)

// buildTechDebtResult crystallizes the shared build+sort block previously
// duplicated across GetTechDebt, ScanSourceDir, and MergeTechDebtResults
// (DIR-055): markers sorted by count descending, hotspot files sorted by
// marker count descending then path ascending.
func buildTechDebtResult(labelCounts map[string]int, fileDebt map[string]FileDebt, openIssues int, source provenance.DataSource, estimatedFields []string) *TechDebtResult {
	var markers []MarkerCount
	for label, count := range labelCounts {
		markers = append(markers, MarkerCount{Label: label, Count: count})
	}
	sort.Slice(markers, func(i, j int) bool {
		return markers[i].Count > markers[j].Count
	})

	var hotspots []FileDebt
	for _, fd := range fileDebt {
		hotspots = append(hotspots, fd)
	}
	sort.Slice(hotspots, func(i, j int) bool {
		if hotspots[i].MarkerCount != hotspots[j].MarkerCount {
			return hotspots[i].MarkerCount > hotspots[j].MarkerCount
		}
		return hotspots[i].File < hotspots[j].File
	})

	return &TechDebtResult{
		Markers:      markers,
		HotspotFiles: hotspots,
		OpenIssues:   openIssues,
		Envelope: provenance.Envelope{
			DataSource:      source,
			EstimatedFields: estimatedFields,
		},
	}
}

// unionEstimatedFields returns the deduplicated union of two ADR-007
// estimated_fields lists, preserving first-seen order. Returns nil when the
// union is empty so the JSON field stays omitted.
func unionEstimatedFields(a, b []string) []string {
	seen := make(map[string]bool, len(a)+len(b))
	var out []string
	for _, f := range a {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	for _, f := range b {
		if !seen[f] {
			seen[f] = true
			out = append(out, f)
		}
	}
	return out
}

// combineProvenance merges the provenance of two entries for the same path:
// equal values stay, an empty side yields to the other, and two distinct
// non-empty values combine into "both".
func combineProvenance(a, b Provenance) Provenance {
	switch {
	case a == b:
		return a
	case a == "":
		return b
	case b == "":
		return a
	default:
		return ProvenanceBoth
	}
}

// MergeTechDebtResults merges two TechDebtResults into one. Label marker
// counts sum (they are aggregate totals), but per-file hotspot counts take
// the MAX per path, not the sum: a file both Read during a session and
// source-scanned carries the same on-disk markers in both buckets, so
// summing double-counts it (DIR-055). Each merged hotspot entry records
// provenance ("session", "source", or "both"). OpenIssues uses the max of
// both inputs. The DataSource is set to the provided combinedSource, and the
// EstimatedFields lists of both inputs are unioned (ADR-007): a merged result
// that carries a session-scan OpenIssues value inherits "open_issues".
func MergeTechDebtResults(a, b *TechDebtResult, combinedSource provenance.DataSource) *TechDebtResult {
	labelCounts := make(map[string]int)
	fileDebt := make(map[string]FileDebt)

	for _, m := range a.Markers {
		labelCounts[m.Label] += m.Count
	}
	for _, m := range b.Markers {
		labelCounts[m.Label] += m.Count
	}

	for _, f := range a.HotspotFiles {
		fileDebt[f.File] = f
	}
	for _, f := range b.HotspotFiles {
		existing, ok := fileDebt[f.File]
		if !ok {
			fileDebt[f.File] = f
			continue
		}
		if f.MarkerCount > existing.MarkerCount {
			existing.MarkerCount = f.MarkerCount
		}
		existing.Provenance = combineProvenance(existing.Provenance, f.Provenance)
		fileDebt[f.File] = existing
	}

	openIssues := a.OpenIssues
	if b.OpenIssues > openIssues {
		openIssues = b.OpenIssues
	}

	return buildTechDebtResult(labelCounts, fileDebt, openIssues, combinedSource, unionEstimatedFields(a.EstimatedFields, b.EstimatedFields))
}
