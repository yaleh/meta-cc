package techdebt

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
)

func TestScanSourceDir_DetectsMarkers(t *testing.T) {
	// Create temp directory with source files containing known markers
	tmpDir := t.TempDir()

	// Create a known code file
	writeFile(t, filepath.Join(tmpDir, "main.go"), "package main\n\n// TODO: fix this later\nfunc foo() {\n\t// FIXME: broken\n}\n")
	writeFile(t, filepath.Join(tmpDir, "lib.py"), "# HACK: workaround\ndef bar():\n\t# XXX: clean up\n\tpass\n")

	// Create hidden dir with code files (should be skipped)
	hiddenDir := filepath.Join(tmpDir, ".git")
	err := os.MkdirAll(hiddenDir, 0755)
	require.NoError(t, err)
	writeFile(t, filepath.Join(hiddenDir, "config.go"), "// TODO: should not be seen\n")

	result, err := ScanSourceDir(tmpDir)
	require.NoError(t, err)
	require.NotNil(t, result)

	// Check marker counts: one of each label (todo/fixme/hack/xxx)
	labelMap := make(map[string]int)
	for _, m := range result.Markers {
		labelMap[m.Label] = m.Count
	}
	assert.Equal(t, 1, labelMap["TODO"], "TODO count mismatch")
	assert.Equal(t, 1, labelMap["FIXME"], "FIXME count mismatch")
	assert.Equal(t, 1, labelMap["HACK"], "HACK count mismatch")
	assert.Equal(t, 1, labelMap["XXX"], "XXX count mismatch")

	// Check hotspot files: expect 2 files
	assert.Equal(t, 2, len(result.HotspotFiles), "expected 2 hotspot files")

	// Hidden dir files should NOT appear
	for _, f := range result.HotspotFiles {
		assert.NotContains(t, f.File, ".git", "hidden dir files should be skipped")
	}

	// DataSource should be measured
	assert.Equal(t, provenance.DataSourceMeasured, result.DataSource)

	// Source marker/comment detection is lexical rather than parser-backed, so
	// ADR-007 surfaces both scanner-derived fields as estimated.
	assert.ElementsMatch(t, []string{"markers", "hotspot_files"}, result.EstimatedFields)

	data, err := json.Marshal(result)
	require.NoError(t, err)
	assert.Contains(t, string(data), `"estimated_fields":["markers","hotspot_files"]`)

	// OpenIssues should be 0 (source scan has no open issues)
	assert.Equal(t, 0, result.OpenIssues)
}

func TestScanSourceDir_SkipsNodeModules(t *testing.T) {
	tmpDir := t.TempDir()
	nmDir := filepath.Join(tmpDir, "node_modules")
	err := os.MkdirAll(nmDir, 0755)
	require.NoError(t, err)
	writeFile(t, filepath.Join(nmDir, "index.js"), "// TODO: in node_modules\n")

	result, err := ScanSourceDir(tmpDir)
	require.NoError(t, err)
	assert.Equal(t, 0, len(result.HotspotFiles), "node_modules should be skipped entirely")
}

// TestScanSourceDir_ProvenanceSource verifies source-dir scan results tag
// every hotspot file with provenance "source" (DIR-055).
func TestScanSourceDir_ProvenanceSource(t *testing.T) {
	tmpDir := t.TempDir()
	writeFile(t, filepath.Join(tmpDir, "a.go"), "// TODO: x\n")

	result, err := ScanSourceDir(tmpDir)
	require.NoError(t, err)
	require.Equal(t, 1, len(result.HotspotFiles))
	assert.Equal(t, ProvenanceSource, result.HotspotFiles[0].Provenance)
}

// TestScanSourceDir_StringLiteralMarkersNotCounted is the AC fixture spec:
// a marker inside a string literal counts 0; the same marker inside a //
// comment counts 1 (DIR-055).
func TestScanSourceDir_StringLiteralMarkersNotCounted(t *testing.T) {
	tmpDir := t.TempDir()
	writeFile(t, filepath.Join(tmpDir, "str.go"), "package main\n\nfunc f() {\n\tx := \"TODO: fix\"\n\t_ = x\n}\n")
	writeFile(t, filepath.Join(tmpDir, "comment.go"), "package main\n\n// TODO: fix\nfunc g() {}\n")

	result, err := ScanSourceDir(tmpDir)
	require.NoError(t, err)

	labelMap := make(map[string]int)
	for _, m := range result.Markers {
		labelMap[m.Label] = m.Count
	}
	assert.Equal(t, 1, labelMap["TODO"], "only the comment marker should count")

	for _, f := range result.HotspotFiles {
		assert.NotEqual(t, filepath.Join(tmpDir, "str.go"), f.File,
			"string-literal marker must not create a hotspot entry")
	}
	require.Equal(t, 1, len(result.HotspotFiles))
	assert.Equal(t, filepath.Join(tmpDir, "comment.go"), result.HotspotFiles[0].File)
	assert.Equal(t, 1, result.HotspotFiles[0].MarkerCount)
}

// TestScanSourceDir_RawStringRegexMarkersNotCounted covers the scanner's own
// definition shape: markers inside a backtick raw string / regex literal must
// not count (DIR-055 root cause 1 — self-match).
func TestScanSourceDir_RawStringRegexMarkersNotCounted(t *testing.T) {
	tmpDir := t.TempDir()
	writeFile(t, filepath.Join(tmpDir, "re.go"),
		"package main\n\nimport \"regexp\"\n\nvar re = regexp.MustCompile(`\\b(TODO|FIXME|HACK|XXX)\\b`)\n")

	result, err := ScanSourceDir(tmpDir)
	require.NoError(t, err)
	assert.Equal(t, 0, len(result.HotspotFiles), "markers inside a raw string literal must not count")
	assert.Equal(t, 0, len(result.Markers))
}

// TestScanSourceDir_MultilineRawStringAndBlockComments verifies state that
// spans lines: markers inside a multi-line backtick raw string do not count,
// while markers inside /* */ block comments (single- and multi-line) do
// (DIR-055).
func TestScanSourceDir_MultilineRawStringAndBlockComments(t *testing.T) {
	tmpDir := t.TempDir()
	writeFile(t, filepath.Join(tmpDir, "raw.go"),
		"package main\n\nvar tmpl = `first line\nTODO FIXME inside raw string\nlast line`\n\n// HACK: after raw string\nvar x = 1\n")
	writeFile(t, filepath.Join(tmpDir, "block.go"),
		"package main\n\n/* XXX: single-line block */\n/*\nFIXME: multi-line block\n*/\nvar y = 2\n")

	result, err := ScanSourceDir(tmpDir)
	require.NoError(t, err)

	labelMap := make(map[string]int)
	for _, m := range result.Markers {
		labelMap[m.Label] = m.Count
	}
	assert.Equal(t, 0, labelMap["TODO"], "raw string content must not count")
	// fixme appears once inside the multi-line block comment in block.go (counted)
	// and once inside the raw string in raw.go (must not count).
	assert.Equal(t, 1, labelMap["FIXME"], "only the block-comment FIXME counts")
	assert.Equal(t, 1, labelMap["XXX"], "single-line block comment marker counts")
	assert.Equal(t, 1, labelMap["HACK"], "comment after closed raw string counts")
}

// TestScanSourceDir_SkipsDocsAndDataFiles verifies .md and .json files never
// appear in the source-mode hotspot ranking (DIR-055 root cause 2), while
// other scanned extensions (e.g. .yaml) still do.
func TestScanSourceDir_SkipsDocsAndDataFiles(t *testing.T) {
	tmpDir := t.TempDir()
	writeFile(t, filepath.Join(tmpDir, "README.md"), "# TODO: document this\n\nFIXME prose\n")
	writeFile(t, filepath.Join(tmpDir, "data.json"), "{\"note\": \"TODO: fix\"}\n")
	writeFile(t, filepath.Join(tmpDir, "conf.yaml"), "# HACK: workaround\nkey: value\n")

	result, err := ScanSourceDir(tmpDir)
	require.NoError(t, err)

	require.Equal(t, 1, len(result.HotspotFiles))
	assert.Equal(t, filepath.Join(tmpDir, "conf.yaml"), result.HotspotFiles[0].File)
	for _, f := range result.HotspotFiles {
		assert.NotContains(t, f.File, ".md")
		assert.NotContains(t, f.File, ".json")
	}
}
