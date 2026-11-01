package query

import (
	"go/ast"
	goparser "go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/yaleh/meta-cc/internal/parser"
	"github.com/yaleh/meta-cc/internal/types"
)

// The architecture-analysis routine filed internal/query as a god package
// (12 non-test files, 38 functions, seven builder families). The families now
// live in subpackages (context, files, prompts, projectstate, signals, stats)
// and this package is only a re-export facade. These limits are the AC that
// finding was filed against; pinning them here means the package cannot grow
// back into a builder package between architecture-analysis rounds.
const (
	maxQueryFiles   = 6
	maxQueryExports = 15
)

func TestInternalQueryStaysThin(t *testing.T) {
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatalf("read package dir: %v", err)
	}

	var (
		goFiles []string
		exports []string
		fset    = token.NewFileSet()
	)

	for _, entry := range entries {
		name := entry.Name()
		if entry.IsDir() || !strings.HasSuffix(name, ".go") {
			continue
		}
		goFiles = append(goFiles, name)
		if strings.HasSuffix(name, "_test.go") {
			continue
		}

		file, err := goparser.ParseFile(fset, filepath.Join(".", name), nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", name, err)
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.FuncDecl:
				if d.Recv == nil && d.Name.IsExported() {
					exports = append(exports, d.Name.Name)
				}
			case *ast.GenDecl:
				for _, spec := range d.Specs {
					switch s := spec.(type) {
					case *ast.TypeSpec:
						if s.Name.IsExported() {
							exports = append(exports, s.Name.Name)
						}
					case *ast.ValueSpec:
						for _, ident := range s.Names {
							if ident.IsExported() {
								exports = append(exports, ident.Name)
							}
						}
					}
				}
			}
		}
	}

	if len(goFiles) > maxQueryFiles {
		t.Errorf("internal/query has %d .go files (%v), want <= %d: move builder families into subpackages",
			len(goFiles), goFiles, maxQueryFiles)
	}
	if len(exports) > maxQueryExports {
		t.Errorf("internal/query exports %d symbols (%v), want <= %d: keep only the re-export facade",
			len(exports), exports, maxQueryExports)
	}
}

// mockSessionLoader is a test double implementing SessionLoader.
type mockSessionLoader struct {
	entries   []types.SessionEntry
	toolCalls []types.ToolCall
	turnIndex map[string]int
}

func (m *mockSessionLoader) Entries() []types.SessionEntry {
	return m.entries
}

func (m *mockSessionLoader) ExtractToolCalls() []types.ToolCall {
	return m.toolCalls
}

func (m *mockSessionLoader) BuildTurnIndex() map[string]int {
	return m.turnIndex
}

func makeTextEntry(uuid, role, text, timestamp string) types.SessionEntry {
	return types.SessionEntry{
		Type:      role,
		UUID:      uuid,
		Timestamp: timestamp,
		Message: &parser.Message{
			Role:    role,
			Content: []parser.ContentBlock{{Type: "text", Text: text}},
		},
	}
}

func TestRunUserMessagesQuery_PatternAndContext(t *testing.T) {
	entries := []types.SessionEntry{
		makeTextEntry("uuid-1", "user", "Fix bug in parser", "2025-10-02T10:00:00.000Z"),
		makeTextEntry("uuid-2", "assistant", "Sure", "2025-10-02T10:00:10.000Z"),
		makeTextEntry("uuid-3", "user", "Add new feature", "2025-10-02T10:01:00.000Z"),
	}
	turnIndex := map[string]int{
		"uuid-1": 0,
		"uuid-2": 1,
		"uuid-3": 2,
	}

	loader := &mockSessionLoader{
		entries:   entries,
		turnIndex: turnIndex,
	}

	opts := UserMessagesQueryOptions{
		Pattern: "Fix",
		Context: 1,
	}

	msgs, err := RunUserMessagesQuery(loader, opts)
	if err != nil {
		t.Fatalf("RunUserMessagesQuery failed: %v", err)
	}

	if len(msgs) != 1 {
		t.Fatalf("expected 1 user message, got %d", len(msgs))
	}

	if len(msgs[0].ContextAfter) == 0 {
		t.Fatalf("expected context after message")
	}

	if msgs[0].ContextAfter[0].Role != "assistant" {
		t.Fatalf("expected assistant context after, got %s", msgs[0].ContextAfter[0].Role)
	}
}

func TestRunUserMessagesQuery_LimitOffset(t *testing.T) {
	entries := []types.SessionEntry{
		makeTextEntry("uuid-1", "user", "Message 1", "2025-10-02T10:00:00.000Z"),
		makeTextEntry("uuid-2", "user", "Message 2", "2025-10-02T10:01:00.000Z"),
		makeTextEntry("uuid-3", "user", "Message 3", "2025-10-02T10:02:00.000Z"),
	}
	turnIndex := map[string]int{
		"uuid-1": 0,
		"uuid-2": 1,
		"uuid-3": 2,
	}

	loader := &mockSessionLoader{
		entries:   entries,
		turnIndex: turnIndex,
	}

	opts := UserMessagesQueryOptions{
		Offset: 1,
		Limit:  1,
	}

	msgs, err := RunUserMessagesQuery(loader, opts)
	if err != nil {
		t.Fatalf("RunUserMessagesQuery failed: %v", err)
	}

	if len(msgs) != 1 {
		t.Fatalf("expected 1 message after pagination, got %d", len(msgs))
	}

	if msgs[0].Content != "Message 2" {
		t.Fatalf("expected Message 2, got %s", msgs[0].Content)
	}
}

func TestRunToolsQuery_FiltersAndPagination(t *testing.T) {
	loader := &mockSessionLoader{
		toolCalls: []types.ToolCall{
			{ToolName: "Grep", UUID: "tool-1", Timestamp: "2025-10-02T10:00:00.000Z"},
			{ToolName: "Read", UUID: "tool-2", Timestamp: "2025-10-02T10:02:00.000Z", Status: "error", Error: "file not found"},
		},
	}

	opts := ToolsQueryOptions{
		Status: "error",
		Limit:  1,
	}

	calls, err := RunToolsQuery(loader, opts)
	if err != nil {
		t.Fatalf("RunToolsQuery failed: %v", err)
	}

	if len(calls) != 1 {
		t.Fatalf("expected 1 call after limit/filter, got %d", len(calls))
	}

	if calls[0].ToolName != "Read" {
		t.Fatalf("expected Read tool, got %s", calls[0].ToolName)
	}
}

func TestRunToolsQuery_FilterByToolName(t *testing.T) {
	loader := &mockSessionLoader{
		toolCalls: []types.ToolCall{
			{ToolName: "Bash", UUID: "tool-1", Timestamp: "2025-10-02T10:00:00.000Z"},
			{ToolName: "Read", UUID: "tool-2", Timestamp: "2025-10-02T10:01:00.000Z"},
		},
	}

	opts := ToolsQueryOptions{
		Tool: "Bash",
	}

	calls, err := RunToolsQuery(loader, opts)
	if err != nil {
		t.Fatalf("RunToolsQuery failed: %v", err)
	}

	if len(calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(calls))
	}

	if calls[0].ToolName != "Bash" {
		t.Fatalf("expected Bash tool, got %s", calls[0].ToolName)
	}
}

func TestRunToolsQuery_WhereLike(t *testing.T) {
	loader := &mockSessionLoader{
		toolCalls: []types.ToolCall{
			{ToolName: "meta-cc-run", UUID: "tool-1", Timestamp: "2025-10-02T10:00:00.000Z"},
		},
	}

	opts := ToolsQueryOptions{
		Where: "tool LIKE 'meta-cc%'",
	}

	calls, err := RunToolsQuery(loader, opts)
	if err != nil {
		t.Fatalf("RunToolsQuery failed: %v", err)
	}

	if len(calls) != 1 {
		t.Fatalf("expected 1 call, got %d", len(calls))
	}
	if calls[0].ToolName != "meta-cc-run" {
		t.Fatalf("expected meta-cc-run tool, got %s", calls[0].ToolName)
	}
}
