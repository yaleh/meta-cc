package techdebt

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/yaleh/meta-cc/internal/analyzer/provenance"
	"github.com/yaleh/meta-cc/internal/types"
)

func makeToolCallWithOutput(toolName, filePath, output, status string) types.ToolCall {
	input := map[string]interface{}{}
	if filePath != "" {
		input["file_path"] = filePath
	}
	return types.ToolCall{
		UUID:      "test-uuid",
		ToolName:  toolName,
		Input:     input,
		Output:    output,
		Status:    status,
		Timestamp: "2025-10-02T10:00:00.000Z",
	}
}

func TestGetTechDebt_DetectsMarkers(t *testing.T) {
	toolCalls := []types.ToolCall{
		makeToolCallWithOutput("Read", "main.go", "func foo() {\n// TODO: fix this\n}", "success"),
	}
	result, err := GetTechDebt(nil, toolCalls)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// find the marker count for the todo label
	todoCount := 0
	for _, m := range result.Markers {
		if m.Label == "TODO" {
			todoCount = m.Count
		}
	}
	if todoCount <= 0 {
		t.Errorf("expected TODO count > 0, got %d", todoCount)
	}
	// main.go should appear in hotspot files
	found := false
	for _, f := range result.HotspotFiles {
		if f.File == "main.go" {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected main.go in HotspotFiles, got %v", result.HotspotFiles)
	}
}

func TestGetTechDebt_CountsPerFile(t *testing.T) {
	toolCalls := []types.ToolCall{
		makeToolCallWithOutput("Read", "a.go", "// TODO: first\n// TODO: second\n", "success"),
		makeToolCallWithOutput("Edit", "b.go", "// TODO: only one\n", "success"),
	}
	result, err := GetTechDebt(nil, toolCalls)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(result.HotspotFiles) < 2 {
		t.Fatalf("expected at least 2 hotspot files, got %d", len(result.HotspotFiles))
	}
	if result.HotspotFiles[0].File != "a.go" {
		t.Errorf("expected a.go first (2 markers), got %s", result.HotspotFiles[0].File)
	}
	if result.HotspotFiles[0].MarkerCount < result.HotspotFiles[1].MarkerCount {
		t.Errorf("expected descending order: %v", result.HotspotFiles)
	}
}

func TestGetTechDebt_FilePathAttributionMatchesToolCall(t *testing.T) {
	// Attribution must use the shared ToolCall.FilePath() implementation: an
	// empty/non-string file_path falls through to path, and notebook_path is a
	// first-class alternative (the local copy used to drop it).
	toolCalls := []types.ToolCall{
		{
			UUID:      "u1",
			ToolName:  "Read",
			Input:     map[string]interface{}{"file_path": "", "path": "/fallthrough.go"},
			Output:    "// TODO: fall-through",
			Status:    "success",
			Timestamp: "2025-10-02T10:00:00.000Z",
		},
		{
			UUID:      "u2",
			ToolName:  "Read",
			Input:     map[string]interface{}{"file_path": 42, "path": "/non-string.go"},
			Output:    "// FIXME: non-string",
			Status:    "success",
			Timestamp: "2025-10-02T10:01:00.000Z",
		},
		{
			UUID:      "u3",
			ToolName:  "Read",
			Input:     map[string]interface{}{"notebook_path": "/notebook.ipynb"},
			Output:    "// HACK: notebook",
			Status:    "success",
			Timestamp: "2025-10-02T10:02:00.000Z",
		},
	}

	result, err := GetTechDebt(nil, toolCalls)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	hotspots := make(map[string]bool, len(result.HotspotFiles))
	for _, f := range result.HotspotFiles {
		hotspots[f.File] = true
	}
	for _, want := range []string{"/fallthrough.go", "/non-string.go", "/notebook.ipynb"} {
		if !hotspots[want] {
			t.Errorf("expected %q in HotspotFiles, got %v", want, result.HotspotFiles)
		}
	}
}

func TestGetTechDebt_DetectsOpenIssues(t *testing.T) {
	toolCalls := []types.ToolCall{
		makeToolCallWithOutput("Bash", "", "error: build failed", "error"),
		makeToolCallWithOutput("Read", "", "more errors", "error"),
		makeToolCallWithOutput("Edit", "x.go", "stuff", "error"),
	}
	result, err := GetTechDebt(nil, toolCalls)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.OpenIssues <= 0 {
		t.Errorf("expected OpenIssues > 0, got %d", result.OpenIssues)
	}
}

func TestGetTechDebt_DataSource(t *testing.T) {
	result, err := GetTechDebt(nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result.DataSource != provenance.DataSourceMeasured {
		t.Errorf("Expected DataSource=%q, got %q", provenance.DataSourceMeasured, result.DataSource)
	}
}

// TestGetTechDebt_ProvenanceSession verifies session-transcript scan results
// tag every hotspot file with provenance "session" (DIR-055).
func TestGetTechDebt_ProvenanceSession(t *testing.T) {
	toolCalls := []types.ToolCall{
		makeToolCallWithOutput("Read", "a.go", "// TODO: x\n", "success"),
	}
	result, err := GetTechDebt(nil, toolCalls)
	require.NoError(t, err)
	if len(result.HotspotFiles) != 1 {
		t.Fatalf("expected 1 hotspot file, got %d", len(result.HotspotFiles))
	}
	if result.HotspotFiles[0].Provenance != ProvenanceSession {
		t.Errorf("expected provenance %q, got %q", ProvenanceSession, result.HotspotFiles[0].Provenance)
	}
}

func TestGetTechDebt_EmptySession(t *testing.T) {
	result, err := GetTechDebt(nil, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if result == nil {
		t.Fatal("expected non-nil result")
	}
	if result.OpenIssues != 0 {
		t.Errorf("expected 0 OpenIssues, got %d", result.OpenIssues)
	}
	if len(result.Markers) != 0 {
		t.Errorf("expected empty markers, got %v", result.Markers)
	}
	if len(result.HotspotFiles) != 0 {
		t.Errorf("expected empty hotspot files, got %v", result.HotspotFiles)
	}
}
