package executor

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/analyzer"
	"github.com/yaleh/meta-cc/internal/mcp/tools"
	"github.com/yaleh/meta-cc/internal/types"
)

// mockAnalysisService is a minimal stub that satisfies the analysis.AnalysisService interface.
// It delegates QueryEditSequences to return a static JSON result for testing.
type mockEditSeqAnalysisSvc struct {
	callArgs map[string]interface{}
}

func (m *mockEditSeqAnalysisSvc) AnalyzeBugs(args map[string]interface{}) (string, error) {
	return `{}`, nil
}
func (m *mockEditSeqAnalysisSvc) AnalyzeErrors(args map[string]interface{}) (string, error) {
	return `{}`, nil
}
func (m *mockEditSeqAnalysisSvc) QualityScan(args map[string]interface{}) (string, error) {
	return `{}`, nil
}
func (m *mockEditSeqAnalysisSvc) GetWorkPatterns(args map[string]interface{}) (string, error) {
	return `{}`, nil
}
func (m *mockEditSeqAnalysisSvc) GetTimeline(args map[string]interface{}) (string, error) {
	return `{}`, nil
}
func (m *mockEditSeqAnalysisSvc) GetTechDebt(args map[string]interface{}) (string, error) {
	return `{}`, nil
}
func (m *mockEditSeqAnalysisSvc) QueryEditSequences(args map[string]interface{}) (string, error) {
	m.callArgs = args
	return `{"files":{},"summary":{"totalFiles":0,"patternDistribution":{"A":0,"B":0,"C":0}}}`, nil
}

func (m *mockEditSeqAnalysisSvc) QueryToolSequences(args map[string]interface{}) (string, error) {
	m.callArgs = args
	return `{"sequences":[]}`, nil
}

func TestHandleQueryEditSequences_MissingFiles(t *testing.T) {
	t.Parallel()
	svc := &mockEditSeqAnalysisSvc{}
	exec := &ToolExecutor{AnalysisSvc: svc}

	_, err := exec.ExecuteTool(nil, "query_edit_sequences", map[string]interface{}{
		"files": []interface{}{},
	})
	if err == nil {
		t.Fatal("expected error when files is empty")
	}
}

func TestHandleQueryEditSequences_ValidInput(t *testing.T) {
	t.Parallel()
	svc := &mockEditSeqAnalysisSvc{}
	exec := &ToolExecutor{AnalysisSvc: svc}

	result, err := exec.ExecuteTool(nil, "query_edit_sequences", map[string]interface{}{
		"files": []interface{}{"/some/file.go"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// Validate JSON response contains 'files' key
	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(result), &decoded); err != nil {
		t.Fatalf("result is not valid JSON: %v", err)
	}
	if _, ok := decoded["files"]; !ok {
		t.Errorf("expected 'files' key in result: %s", result)
	}
}

func TestGetToolDefinitions_IncludesQueryEditSequences(t *testing.T) {
	t.Parallel()
	defs := tools.GetToolDefinitions()
	found := false
	for _, tool := range defs {
		if tool.Name == "query_edit_sequences" {
			found = true
			// Verify 'files' is in required fields
			requiresFiles := false
			for _, req := range tool.InputSchema.Required {
				if req == "files" {
					requiresFiles = true
					break
				}
			}
			if !requiresFiles {
				t.Errorf("query_edit_sequences should require 'files' parameter")
			}
			break
		}
	}
	if !found {
		t.Error("expected query_edit_sequences in GetToolDefinitions()")
	}
}

// ─── Unreadable-input vs. no-events regression tests ─────────────────────────
//
// A queried path that cannot be read must not produce output byte-identical to
// a readable path that simply has no recorded events. The transcript corpus
// below is a synthetic fixture (never this host's session history) and the
// on-disk files live in t.TempDir().

// editSeqFixtureEntry builds one synthetic assistant tool_use entry. The corpus
// is never read from this host's transcripts.
func editSeqFixtureEntry(uuid, sessionID, timestamp, tool, filePath string) types.SessionEntry {
	return types.SessionEntry{
		Type:      "assistant",
		UUID:      uuid,
		SessionID: sessionID,
		Timestamp: timestamp,
		Message: &types.Message{
			Role: "assistant",
			Content: []types.ContentBlock{{
				Type:    "tool_use",
				ToolUse: &types.ToolUse{ID: "tu-" + uuid, Name: tool, Input: map[string]interface{}{"file_path": filePath}},
			}},
		},
	}
}

// editSeqFixtureCorpus creates a temp dir holding two real files: one that the
// synthetic transcript touches, and one it never touches. It also returns the
// path of a file that does not exist.
func editSeqFixtureCorpus(t *testing.T) (touched, untouched, missing string) {
	t.Helper()
	dir := t.TempDir()
	touched = filepath.Join(dir, "touched.go")
	untouched = filepath.Join(dir, "untouched.go")
	missing = filepath.Join(dir, "nope-does-not-exist.ts")
	for _, p := range []string{touched, untouched} {
		if err := os.WriteFile(p, []byte("package fixture\n"), 0o644); err != nil {
			t.Fatalf("write fixture file %s: %v", p, err)
		}
	}
	return touched, untouched, missing
}

// TestBuildEditSequences_ThreeWayResolution pins the three distinct outcomes:
// unreadable, readable-without-events, readable-with-events.
func TestBuildEditSequences_ThreeWayResolution(t *testing.T) {
	t.Parallel()
	touched, untouched, missing := editSeqFixtureCorpus(t)
	entries := []types.SessionEntry{
		editSeqFixtureEntry("u1", "fixture-session", "2025-10-02T10:00:00.000Z", "Read", touched),
		editSeqFixtureEntry("u2", "fixture-session", "2025-10-02T10:01:00.000Z", "Edit", touched),
	}

	result := analyzer.BuildEditSequences(entries, []string{touched, untouched, missing}, false, 0)

	if got := result.Resolution[missing]; got != analyzer.ResolutionUnresolved {
		t.Errorf("resolution[missing] = %q, want %q", got, analyzer.ResolutionUnresolved)
	}
	if got := result.Resolution[untouched]; got != analyzer.ResolutionNoEvents {
		t.Errorf("resolution[untouched] = %q, want %q", got, analyzer.ResolutionNoEvents)
	}
	if got := result.Resolution[touched]; got != analyzer.ResolutionWithEvents {
		t.Errorf("resolution[touched] = %q, want %q", got, analyzer.ResolutionWithEvents)
	}

	// The mixed input must not hide the unreadable entry behind a non-zero
	// totalFiles.
	if result.Summary.TotalFiles == 0 {
		t.Fatal("expected the touched file to be counted, got totalFiles=0")
	}
	if len(result.Unresolved) != 1 || result.Unresolved[0] != missing {
		t.Errorf("unresolved = %v, want [%q]", result.Unresolved, missing)
	}
}

// TestBuildEditSequences_UnresolvedIsExplicitJSON verifies that "not evaluated"
// is a distinct, explicit value rather than something a caller infers from an
// empty container, and that an unreadable path is never byte-identical to a
// readable path with no events.
func TestBuildEditSequences_UnresolvedIsExplicitJSON(t *testing.T) {
	t.Parallel()
	_, untouched, missing := editSeqFixtureCorpus(t)

	unreadable := marshalEditSeq(t, analyzer.BuildEditSequences(nil, []string{missing}, false, 0))
	noEvents := marshalEditSeq(t, analyzer.BuildEditSequences(nil, []string{untouched}, false, 0))

	if unreadable == noEvents {
		t.Fatalf("unreadable input produced byte-identical output to a readable path with no events:\n%s", unreadable)
	}

	var decoded map[string]interface{}
	if err := json.Unmarshal([]byte(unreadable), &decoded); err != nil {
		t.Fatalf("unresolved output is not valid JSON: %v", err)
	}
	unresolved, ok := decoded["unresolved"].([]interface{})
	if !ok {
		t.Fatalf("expected explicit 'unresolved' array in %s", unreadable)
	}
	if len(unresolved) != 1 || unresolved[0] != missing {
		t.Errorf("unresolved = %v, want [%q]", unresolved, missing)
	}

	// A readable path with no events must still carry the explicit signal,
	// empty rather than absent, so it is never inferred from totalFiles == 0.
	var noEventsDecoded map[string]interface{}
	if err := json.Unmarshal([]byte(noEvents), &noEventsDecoded); err != nil {
		t.Fatalf("no-events output is not valid JSON: %v", err)
	}
	if _, ok := noEventsDecoded["unresolved"].([]interface{}); !ok {
		t.Errorf("expected explicit 'unresolved' array in %s", noEvents)
	}
}

func marshalEditSeq(t *testing.T, result analyzer.EditSequencesResult) string {
	t.Helper()
	data, err := json.Marshal(result)
	if err != nil {
		t.Fatalf("marshal EditSequencesResult: %v", err)
	}
	return string(data)
}

func TestHandleQueryEditSequences_NoFilesParam(t *testing.T) {
	t.Parallel()
	svc := &mockEditSeqAnalysisSvc{}
	exec := &ToolExecutor{AnalysisSvc: svc}

	_, err := exec.ExecuteTool(nil, "query_edit_sequences", map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error when 'files' param is missing")
	}
	if !strings.Contains(err.Error(), "files") {
		t.Errorf("expected error message to mention 'files', got: %v", err)
	}
}
