package techdebt

import (
	"encoding/json"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
	"github.com/yaleh/meta-cc/internal/types"
)

func TestMergeTechDebtResults(t *testing.T) {
	a := &TechDebtResult{
		Markers: []MarkerCount{{Label: "TODO", Count: 3}, {Label: "FIXME", Count: 1}},
		HotspotFiles: []FileDebt{
			{File: "a.go", MarkerCount: 2, Provenance: ProvenanceSession},
			{File: "b.go", MarkerCount: 1, Provenance: ProvenanceSession},
		},
		OpenIssues: 2,
		Envelope:   provenance.Envelope{DataSource: provenance.DataSourceMeasured},
	}
	b := &TechDebtResult{
		Markers: []MarkerCount{{Label: "TODO", Count: 1}, {Label: "HACK", Count: 4}},
		HotspotFiles: []FileDebt{
			{File: "a.go", MarkerCount: 3, Provenance: ProvenanceSource},
			{File: "c.go", MarkerCount: 4, Provenance: ProvenanceSource},
		},
		OpenIssues: 1,
		Envelope:   provenance.Envelope{DataSource: provenance.DataSourceMeasured},
	}

	merged := MergeTechDebtResults(a, b, provenance.DataSourceMeasured)

	// Check markers: todo=4, fixme=1, hack=4 (label counts still sum)
	labelMap := make(map[string]int)
	for _, m := range merged.Markers {
		labelMap[m.Label] = m.Count
	}
	assert.Equal(t, 4, labelMap["TODO"])
	assert.Equal(t, 1, labelMap["FIXME"])
	assert.Equal(t, 4, labelMap["HACK"])

	// Check hotspot files: per-path MAX (not sum) — c.go=4, a.go=max(2,3)=3,
	// b.go=1 (sorted desc). A file observed by both buckets is counted once.
	assert.Equal(t, 3, len(merged.HotspotFiles))
	assert.Equal(t, "c.go", merged.HotspotFiles[0].File)
	assert.Equal(t, 4, merged.HotspotFiles[0].MarkerCount)
	assert.Equal(t, "a.go", merged.HotspotFiles[1].File)
	assert.Equal(t, 3, merged.HotspotFiles[1].MarkerCount)
	assert.Equal(t, "b.go", merged.HotspotFiles[2].File)
	assert.Equal(t, 1, merged.HotspotFiles[2].MarkerCount)

	// Provenance: a.go in both inputs -> "both"; b.go session-only; c.go source-only
	assert.Equal(t, ProvenanceBoth, merged.HotspotFiles[1].Provenance)
	assert.Equal(t, ProvenanceSession, merged.HotspotFiles[2].Provenance)
	assert.Equal(t, ProvenanceSource, merged.HotspotFiles[0].Provenance)

	// OpenIssues uses max
	assert.Equal(t, 2, merged.OpenIssues)

	// DataSource passed through
	assert.Equal(t, provenance.DataSourceMeasured, merged.DataSource)
}

// TestMergeTechDebtResults_BothBucketCountedOnce verifies the AC: a file with
// N markers that is both Read in-session and source-scanned reports
// marker_count N (not 2N) and provenance "both" (DIR-055 root cause 3).
func TestMergeTechDebtResults_BothBucketCountedOnce(t *testing.T) {
	toolCalls := []types.ToolCall{
		makeToolCallWithOutput("Read", "/repo/x.go", "// TODO: a\n// TODO: b\n// TODO: c\n", "success"),
	}
	session, err := GetTechDebt(nil, toolCalls)
	require.NoError(t, err)

	srcDir := t.TempDir()
	writeFile(t, filepath.Join(srcDir, "x.go"), "// TODO: a\n// TODO: b\n// TODO: c\n")
	// ScanSourceDir reports absolute paths under srcDir; rename to match the
	// session path so the merge sees the same path in both buckets.
	source, err := ScanSourceDir(srcDir)
	require.NoError(t, err)
	require.Equal(t, 1, len(source.HotspotFiles))
	source.HotspotFiles[0].File = "/repo/x.go"

	merged := MergeTechDebtResults(session, source, provenance.DataSourceMeasured)

	require.Equal(t, 1, len(merged.HotspotFiles))
	assert.Equal(t, "/repo/x.go", merged.HotspotFiles[0].File)
	assert.Equal(t, 3, merged.HotspotFiles[0].MarkerCount, "max(N,N)=N, not sum 2N")
	assert.Equal(t, ProvenanceBoth, merged.HotspotFiles[0].Provenance)
}

// TestFileDebt_ProvenanceJSON verifies the provenance field serializes for
// populated entries and is omitted when empty (DIR-055).
func TestFileDebt_ProvenanceJSON(t *testing.T) {
	withProv, err := json.Marshal(FileDebt{File: "a.go", MarkerCount: 1, Provenance: ProvenanceBoth})
	require.NoError(t, err)
	assert.Contains(t, string(withProv), `"provenance":"both"`)

	withoutProv, err := json.Marshal(FileDebt{File: "a.go", MarkerCount: 1})
	require.NoError(t, err)
	assert.NotContains(t, string(withoutProv), "provenance")
}
