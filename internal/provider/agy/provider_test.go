package agy

import (
	"context"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/yaleh/meta-cc/internal/locator/agy"

	_ "modernc.org/sqlite"

	"github.com/yaleh/meta-cc/internal/config"
	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/provider"
	providerrecords "github.com/yaleh/meta-cc/internal/provider/records"
	"github.com/yaleh/meta-cc/internal/provider/selection"
	"github.com/yaleh/meta-cc/internal/testutil"
)

// stubProvider is a minimal Provider standing in for the Claude/Codex
// providers in the registry-level aggregation test, so the assertion is about
// the registry/selection wiring rather than about unrelated corpora on the
// host.
type stubProvider struct {
	id      conversation.ProviderID
	session conversation.Session
}

func (s stubProvider) ID() conversation.ProviderID      { return s.id }
func (s stubProvider) IsAvailable(context.Context) bool { return true }
func (s stubProvider) ListSessions(context.Context) ([]conversation.Session, error) {
	return []conversation.Session{s.session}, nil
}
func (s stubProvider) GetSession(context.Context, string) (conversation.Session, error) {
	return s.session, nil
}
func (s stubProvider) LoadTurns(context.Context, string) ([]conversation.Turn, error) {
	return nil, nil
}

// TestRegistryAllAggregatesAgyWithProvenance covers AC "an agy host's
// explicit provider=all contains Claude, Codex and agy, each retaining its
// own provider provenance": on a META_CC_HOST=agy process, an omitted
// provider resolves to agy alone, while an explicit all fans out over the
// full registry and every returned session keeps the provider that produced
// it (agy data is never relabelled as Claude/Codex or vice versa).
func TestRegistryAllAggregatesAgyWithProvenance(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "agy-1", validTranscript())
	agyProvider := NewProvider(agy.NewAgyLocatorAt(root), "")

	registry := provider.NewRegistry(
		agyProvider,
		stubProvider{id: conversation.ProviderClaude, session: conversation.Session{
			ID: "claude-1", Provider: conversation.ProviderClaude,
		}},
		stubProvider{id: conversation.ProviderCodex, session: conversation.Session{
			ID: "codex-1", Provider: conversation.ProviderCodex,
		}},
	)

	restore := config.SwapProcessDefault("agy")
	defer restore()

	// An agy host with an omitted provider resolves to agy alone.
	omitted, err := selection.Resolve("")
	if err != nil {
		t.Fatalf("Resolve(\"\"): %v", err)
	}
	if len(omitted) != 1 || omitted[0] != conversation.ProviderAgy {
		t.Fatalf("agy host omitted provider = %v, want [agy]", omitted)
	}

	// An explicit all fans out over every provider in declaration order.
	all, err := selection.Resolve("all")
	if err != nil {
		t.Fatalf("Resolve(all): %v", err)
	}
	if want := len(selection.Names()); len(all) != want {
		t.Fatalf("Resolve(all) = %v, want all %d canonical providers (this registry only wires claude+codex+agy, the rest are skipped)", all, want)
	}

	sessions, err := registry.MergedSessions(context.Background(), all)
	if err != nil {
		t.Fatalf("MergedSessions(): %v", err)
	}
	got := make(map[conversation.ProviderID]string)
	for _, session := range sessions {
		got[session.Provider] = session.ID
	}
	if got[conversation.ProviderClaude] != "claude-1" ||
		got[conversation.ProviderCodex] != "codex-1" ||
		got[conversation.ProviderAgy] != "agy-1" {
		t.Fatalf("provider=all sessions = %#v, want one session per provider with its own provenance", got)
	}
}

func TestProviderMetadataAndIdentity(t *testing.T) {
	p := NewProvider(agy.NewAgyLocatorAt(t.TempDir()), "")
	if got := p.ID(); got != conversation.ProviderAgy {
		t.Fatalf("ID() = %q, want %q", got, conversation.ProviderAgy)
	}
}

func TestProviderIsAvailable(t *testing.T) {
	if NewProvider(agy.NewAgyLocatorAt(""), "").IsAvailable(context.Background()) {
		t.Fatal("provider with empty root reported available")
	}

	root := t.TempDir()
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	if p.IsAvailable(context.Background()) {
		t.Fatal("provider over empty root reported available")
	}
	writeTranscript(t, root, "sess-1", validTranscript())
	if !p.IsAvailable(context.Background()) {
		t.Fatal("provider over a transcript-only root reported unavailable")
	}
}

func TestListSessionsFromSummariesAndProjectBoundary(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	other := t.TempDir()

	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		{
			"id":         "conv-project",
			"title":      "Project session",
			"workspaces": `["file://` + project + `"]`,
			"modified":   "2026-12-10 14:00:00.123456789+00:00",
		},
		{
			"id":         "conv-other",
			"title":      "Other project",
			"workspaces": `["file://` + other + `"]`,
			"modified":   "2026-12-10 15:00:00+00:00",
		},
	})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions() returned %d sessions, want 1: %#v", len(sessions), sessions)
	}
	session := sessions[0]
	if session.ID != "conv-project" || session.Provider != conversation.ProviderAgy {
		t.Errorf("unexpected session identity: %#v", session)
	}
	if session.CWD != project {
		t.Errorf("CWD = %q, want %q", session.CWD, project)
	}
	if session.Title != "Project session" {
		t.Errorf("Title = %q", session.Title)
	}
	if got := session.UpdatedAt.UTC().Format(time.RFC3339); got != "2026-12-10T14:00:00Z" {
		t.Errorf("UpdatedAt = %s, want 2026-12-10T14:00:00Z", got)
	}
}

// TestListSessionsProjectBoundaryWorktreeAttribution covers the shared
// project-boundary contract (gap-agy-project-boundary-exact-path): by default
// a session recorded in a sibling *-worktrees tree is a different project, and
// opting into path.WorktreeAttributionEnv attributes it (including a CWD below
// the worktree root) while a prefix-similar sibling such as repo-other stays
// excluded.
func TestListSessionsProjectBoundaryWorktreeAttribution(t *testing.T) {
	base := t.TempDir()
	project := filepath.Join(base, "repo")
	worktree := filepath.Join(base, "repo-worktrees", "task-a")
	probe := filepath.Join(worktree, ".probe", "ws1")
	other := filepath.Join(base, "repo-other")
	for _, dir := range []string{project, probe, other} {
		if err := os.MkdirAll(dir, 0o755); err != nil {
			t.Fatal(err)
		}
	}

	root := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		{"id": "conv-main", "title": "Main", "workspaces": `["file://` + project + `"]`, "modified": "2026-12-10 12:00:00+00:00"},
		{"id": "conv-worktree", "title": "Worktree", "workspaces": `["file://` + probe + `"]`, "modified": "2026-12-10 11:00:00+00:00"},
		{"id": "conv-other", "title": "Sibling", "workspaces": `["file://` + other + `"]`, "modified": "2026-12-10 10:00:00+00:00"},
	})

	ids := func() map[string]bool {
		t.Helper()
		p := NewProvider(agy.NewAgyLocatorAt(root), project)
		sessions, err := p.ListSessions(context.Background())
		if err != nil {
			t.Fatalf("ListSessions(): %v", err)
		}
		got := make(map[string]bool, len(sessions))
		for _, session := range sessions {
			got[session.ID] = true
		}
		return got
	}

	t.Setenv("META_CC_PROJECT_WORKTREE_ATTRIBUTION", "")
	if got := ids(); len(got) != 1 || !got["conv-main"] {
		t.Fatalf("default boundary = %v, want only conv-main (worktree is a different project by default)", got)
	}

	t.Setenv("META_CC_PROJECT_WORKTREE_ATTRIBUTION", "1")
	got := ids()
	if len(got) != 2 || !got["conv-main"] || !got["conv-worktree"] {
		t.Fatalf("opt-in boundary = %v, want conv-main + conv-worktree", got)
	}
	if got["conv-other"] {
		t.Fatalf("opt-in boundary = %v, must not attribute the prefix-similar repo-other project", got)
	}
}

// TestSummariesMetadataMapping covers AC "query_sessions {provider:\"agy\"}
// returns a non-empty, distinct status/created_at and maps parent/nesting when
// the data is there": the documented summaries columns reach the canonical
// Session fields, CreatedAt is the last user input time (not a copy of
// UpdatedAt), and a child conversation carries its parent, lineage and
// subagent classification. The exact-session path (GetSession) maps the same
// row shape.
func TestSummariesMetadataMapping(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		{
			"id":              "conv-root",
			"title":           "Root session",
			"workspaces":      `["file://` + project + `"]`,
			"modified":        "2026-12-10 09:02:30+00:00",
			"last_user_input": "2026-12-10 09:00:37+00:00",
			"status":          "CASCADE_RUN_STATUS_IDLE",
			"source":          "USER_EXPLICIT",
		},
		{
			"id":              "conv-child",
			"title":           "Child session",
			"workspaces":      `["file://` + project + `"]`,
			"modified":        "2026-12-10 09:05:00+00:00",
			"last_user_input": "2026-12-10 09:04:00+00:00",
			"status":          "CASCADE_RUN_STATUS_IDLE",
			"source":          "MODEL",
			"parent":          "conv-root",
			"nesting":         "1",
			"agent":           "researcher",
		},
	})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	// IncludeSubagents is explicit: the shared listing contract excludes
	// subagents by default, and conv-child is now positively classified as one.
	sessions, _, err := p.ListSessionsFiltered(context.Background(), conversation.SessionFilter{IncludeSubagents: true})
	if err != nil {
		t.Fatalf("ListSessionsFiltered(): %v", err)
	}
	if len(sessions) != 2 {
		t.Fatalf("ListSessions() returned %d sessions, want 2: %#v", len(sessions), sessions)
	}
	byID := make(map[string]conversation.Session, len(sessions))
	for _, session := range sessions {
		byID[session.ID] = session
	}

	rootSession := byID["conv-root"]
	if rootSession.Status != "active" {
		t.Errorf("root Status = %q, want active (CASCADE_RUN_STATUS_IDLE is not an archive marker)", rootSession.Status)
	}
	if rootSession.Archived {
		t.Errorf("root Archived = true, want false: the verified store documents no archive marker")
	}
	if rootSession.SourceKind != "USER_EXPLICIT" {
		t.Errorf("root SourceKind = %q, want USER_EXPLICIT", rootSession.SourceKind)
	}
	if got, want := rootSession.CreatedAt.UTC().Format(time.RFC3339), "2026-12-10T09:00:37Z"; got != want {
		t.Errorf("root CreatedAt = %s, want %s (last_user_input_time)", got, want)
	}
	if got, want := rootSession.UpdatedAt.UTC().Format(time.RFC3339), "2026-12-10T09:02:30Z"; got != want {
		t.Errorf("root UpdatedAt = %s, want %s", got, want)
	}
	if rootSession.CreatedAt.Equal(rootSession.UpdatedAt) {
		t.Error("root CreatedAt == UpdatedAt; last_user_input_time must not be replaced by last_modified_time")
	}
	if rootSession.ParentThreadID != "" || rootSession.IsSubagent {
		t.Errorf("root lineage = parent %q subagent %v, want none", rootSession.ParentThreadID, rootSession.IsSubagent)
	}
	if rootSession.Lineage != conversation.LineageStatusRoot {
		t.Errorf("root Lineage = %q, want %q", rootSession.Lineage, conversation.LineageStatusRoot)
	}

	child := byID["conv-child"]
	if child.ParentThreadID != "conv-root" {
		t.Errorf("child ParentThreadID = %q, want conv-root", child.ParentThreadID)
	}
	if child.Lineage != conversation.LineageStatusChild {
		t.Errorf("child Lineage = %q, want %q", child.Lineage, conversation.LineageStatusChild)
	}
	if !child.IsSubagent {
		t.Error("child IsSubagent = false, want true (parent/nesting_depth recorded)")
	}
	if got, want := child.CreatedAt.UTC().Format(time.RFC3339), "2026-12-10T09:04:00Z"; got != want {
		t.Errorf("child CreatedAt = %s, want %s", got, want)
	}

	// The exact-session fast path reads the same projection.
	exact, err := p.GetSession(context.Background(), "conv-child")
	if err != nil {
		t.Fatalf("GetSession(conv-child): %v", err)
	}
	if exact.Status != "active" || exact.SourceKind != "MODEL" ||
		exact.ParentThreadID != "conv-root" || !exact.IsSubagent ||
		exact.Lineage != conversation.LineageStatusChild {
		t.Errorf("GetSession metadata = %#v, want the same mapping as the listing", exact)
	}
	if exact.CreatedAt.Equal(exact.UpdatedAt) {
		t.Error("GetSession CreatedAt == UpdatedAt, want the last_user_input_time reading")
	}
}

// TestSummariesUnknownStatusIsNotActive covers AC "an unknown status value is
// not silently reported as active": only the measured enum is mapped; anything
// else is preserved verbatim.
func TestSummariesUnknownStatusIsNotActive(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{{
		"id":         "conv-future-status",
		"title":      "Future status",
		"workspaces": `["file://` + project + `"]`,
		"modified":   "2026-12-10 09:02:30+00:00",
		"status":     "CASCADE_RUN_STATUS_DRAINING",
	}})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	session, err := p.GetSession(context.Background(), "conv-future-status")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.Status == "active" {
		t.Fatalf("unknown status %q was silently reported as active", "CASCADE_RUN_STATUS_DRAINING")
	}
	if session.Status != "CASCADE_RUN_STATUS_DRAINING" {
		t.Errorf("Status = %q, want the unverified value preserved verbatim", session.Status)
	}
}

// TestSummariesEmptyMetadataColumnsStayZero covers AC "empty columns keep
// their zero values": a row whose source/status/parent/nesting columns are
// empty carries no fabricated metadata. A present-but-empty parent column is a
// confirmed root (a classification, not invented data); with the column absent
// the lineage stays unspecified (see the legacy-schema test).
func TestSummariesEmptyMetadataColumnsStayZero(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{{
		"id":         "conv-empty",
		"title":      "Empty metadata",
		"workspaces": `["file://` + project + `"]`,
		"modified":   "2026-12-10 09:02:30+00:00",
	}})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	session, err := p.GetSession(context.Background(), "conv-empty")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.Status != "" || session.SourceKind != "" || session.ParentThreadID != "" {
		t.Errorf("empty columns produced metadata: status=%q source=%q parent=%q",
			session.Status, session.SourceKind, session.ParentThreadID)
	}
	if session.IsSubagent {
		t.Error("empty parent/nesting columns classified the session as a subagent")
	}
	if session.Lineage != conversation.LineageStatusRoot {
		t.Errorf("Lineage = %q, want root (the parent column exists and is empty)", session.Lineage)
	}
	if !session.CreatedAt.Equal(session.UpdatedAt) {
		t.Errorf("CreatedAt = %s, UpdatedAt = %s: an absent last_user_input_time must fall back to last_modified_time",
			session.CreatedAt, session.UpdatedAt)
	}
}

// TestSummariesLegacySchemaKeepsMetadataZero covers the column-tolerance rule:
// a store that predates a documented column is still listed, and every field
// backed by an absent column keeps its zero value instead of failing the
// listing or guessing at the data.
func TestSummariesLegacySchemaKeepsMetadataZero(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	writeLegacySummaries(t, root, supportedSummariesVersion, []map[string]string{{
		"id":         "conv-legacy",
		"title":      "Legacy schema",
		"workspaces": `["file://` + project + `"]`,
		"modified":   "2026-12-10 09:02:30+00:00",
	}})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions() over a legacy schema: %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "conv-legacy" {
		t.Fatalf("ListSessions() = %#v, want the legacy session listed", sessions)
	}
	session := sessions[0]
	if session.Status != "" || session.SourceKind != "" || session.ParentThreadID != "" || session.IsSubagent {
		t.Errorf("absent columns produced metadata: %#v", session)
	}
	if session.Lineage != conversation.LineageStatusUnspecified {
		t.Errorf("Lineage = %q, want the zero (unspecified) value when the parent column is absent", session.Lineage)
	}
	if !session.CreatedAt.Equal(session.UpdatedAt) {
		t.Errorf("CreatedAt = %s, UpdatedAt = %s, want the last_modified_time fallback", session.CreatedAt, session.UpdatedAt)
	}
}

// TestSummariesMetadataIsFilterable covers the DoD "可查询、可过滤": the mapped
// summaries metadata flows into the canonical SessionFilter dimensions, so an
// agy listing can be narrowed by parent, source kind, archived state and
// subagent inclusion exactly like a Codex listing.
func TestSummariesMetadataIsFilterable(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	rows := []map[string]string{
		{
			"id":         "conv-root-a",
			"title":      "Root A",
			"workspaces": `["file://` + project + `"]`,
			"modified":   "2026-12-10 09:02:30+00:00",
			"status":     "CASCADE_RUN_STATUS_IDLE",
			"source":     "USER_EXPLICIT",
		},
		{
			"id":         "conv-root-b",
			"title":      "Root B",
			"workspaces": `["file://` + project + `"]`,
			"modified":   "2026-12-10 09:03:30+00:00",
			"status":     "CASCADE_RUN_STATUS_IDLE",
			"source":     "USER_EXPLICIT",
		},
		{
			"id":              "conv-child",
			"title":           "Child",
			"workspaces":      `["file://` + project + `"]`,
			"modified":        "2026-12-10 09:05:00+00:00",
			"last_user_input": "2026-12-10 09:04:00+00:00",
			"status":          "CASCADE_RUN_STATUS_IDLE",
			"source":          "MODEL",
			"parent":          "conv-root-a",
			"nesting":         "1",
		},
	}
	writeSummaries(t, root, supportedSummariesVersion, rows)
	p := NewProvider(agy.NewAgyLocatorAt(root), project)

	ids := func(filter conversation.SessionFilter) []string {
		t.Helper()
		sessions, _, err := p.ListSessionsFiltered(context.Background(), filter)
		if err != nil {
			t.Fatalf("ListSessionsFiltered(%+v): %v", filter, err)
		}
		out := make([]string, 0, len(sessions))
		for _, session := range sessions {
			out = append(out, session.ID)
		}
		return out
	}

	if got := ids(conversation.SessionFilter{ParentThreadID: "conv-root-a", IncludeSubagents: true}); len(got) != 1 || got[0] != "conv-child" {
		t.Errorf("parent_thread_id filter = %v, want [conv-child]", got)
	}
	if got := ids(conversation.SessionFilter{SourceKinds: []string{"MODEL"}, IncludeSubagents: true}); len(got) != 1 || got[0] != "conv-child" {
		t.Errorf("source_kind filter = %v, want [conv-child]", got)
	}
	roots := ids(conversation.SessionFilter{IncludeSubagents: false})
	if len(roots) != 2 {
		t.Errorf("include_subagents=false = %v, want the two roots", roots)
	}
	archivedFalse := false
	if got := ids(conversation.SessionFilter{Archived: &archivedFalse, IncludeSubagents: true}); len(got) != 3 {
		t.Errorf("archived=false filter = %v, want all three (agy documents no archive marker)", got)
	}
}

func TestListSessionsFallsBackToConversationFiles(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-file-only", validTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != "sess-file-only" {
		t.Fatalf("ListSessions() = %#v, want sess-file-only", sessions)
	}
	if sessions[0].CWD != "" {
		t.Errorf("transcript-only session CWD = %q, want unknown (empty)", sessions[0].CWD)
	}
}

func TestListSessionsRejectsUnsupportedSummariesVersion(t *testing.T) {
	root := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion+1, nil)

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.ListSessions(context.Background())
	if err == nil {
		t.Fatal("ListSessions() succeeded with an unsupported summaries version")
	}
	if !errors.Is(err, ErrUnsupportedVersion) {
		t.Fatalf("error = %v, want ErrUnsupportedVersion", err)
	}
	if !strings.Contains(err.Error(), "search_schema_version=4") {
		t.Errorf("error %q must name the observed version", err)
	}
}

func TestGetSession(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{{
		"id":         "conv-1",
		"title":      "One",
		"workspaces": `["file://` + project + `"]`,
		"modified":   "2026-12-10 14:00:00+00:00",
	}})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	session, err := p.GetSession(context.Background(), "conv-1")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.ID != "conv-1" || session.CWD != project {
		t.Fatalf("GetSession() = %#v", session)
	}

	_, err = p.GetSession(context.Background(), "nope")
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("GetSession(nope) error = %v, want ErrSessionNotFound", err)
	}

	if _, err := p.GetSession(context.Background(), "../escape"); err == nil {
		t.Fatal("GetSession() accepted a path-escaping session id")
	}
}

func TestLoadTurnsConvertsContractRecords(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-1", validTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), "sess-1")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if len(turns) != 1 {
		t.Fatalf("LoadTurns() returned %d turns, want 1: %#v", len(turns), turns)
	}
	turn := turns[0]
	if turn.UserText != "hello" {
		t.Errorf("UserText = %q, want hello", turn.UserText)
	}
	if turn.AssistantText != "runningdone" {
		t.Errorf("AssistantText = %q, want runningdone", turn.AssistantText)
	}
	if turn.Status != conversation.TurnStatusCompleted {
		t.Errorf("Turn status = %q, want completed", turn.Status)
	}
	if len(turn.ToolCalls) != 1 {
		t.Fatalf("ToolCalls = %#v, want one call", turn.ToolCalls)
	}
	call := turn.ToolCalls[0]
	if call.Name != "read_file" {
		t.Errorf("tool name = %q", call.Name)
	}
	if string(call.Input) != `{"path":"a.txt"}` {
		t.Errorf("tool input = %s", call.Input)
	}
	if call.Output != "file body" || call.IsError {
		t.Errorf("tool result = %q isError=%v, want file body/false", call.Output, call.IsError)
	}

	var kinds []conversation.ItemKind
	for _, item := range turn.Items {
		kinds = append(kinds, item.Kind)
	}
	wantKinds := []conversation.ItemKind{
		conversation.ItemKindUserMessage,
		conversation.ItemKindReasoning,
		conversation.ItemKindAgentMessage,
		conversation.ItemKindToolCall,
		conversation.ItemKindToolResult,
		conversation.ItemKindAgentMessage,
	}
	if len(kinds) != len(wantKinds) {
		t.Fatalf("item kinds = %v, want %v", kinds, wantKinds)
	}
	for i := range wantKinds {
		if kinds[i] != wantKinds[i] {
			t.Fatalf("item kinds = %v, want %v", kinds, wantKinds)
		}
	}
	if turn.Items[3].ToolCallID != turn.Items[4].ToolCallID || turn.Items[3].ToolCallID == "" {
		t.Errorf("tool call/result are not correlated: call=%q result=%q", turn.Items[3].ToolCallID, turn.Items[4].ToolCallID)
	}
}

func TestLoadTurnsUnwrapsQuotedToolArgs(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-quoted", strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"go"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T14:00:00Z","tool_calls":[{"name":"write","args":"{\"path\":\"b.txt\"}"}]}`,
	}, "\n"))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), "sess-quoted")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if got := string(turns[0].ToolCalls[0].Input); got != `{"path":"b.txt"}` {
		t.Fatalf("quoted tool args = %s, want unwrapped JSON object", got)
	}
}

func TestLoadTurnsMalformedRecordFailsClosed(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-bad", "{not json\n")

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), "sess-bad")
	if err == nil {
		t.Fatal("LoadTurns() accepted a malformed JSON record")
	}
	if !strings.Contains(err.Error(), "line 1") || !strings.Contains(err.Error(), "malformed JSON") {
		t.Fatalf("error = %q, want line-numbered malformed-JSON diagnostic", err)
	}
}

func TestLoadTurnsUsesFullTranscriptForTruncatedFields(t *testing.T) {
	root := t.TempDir()
	id := "sess-truncated"
	writeTranscript(t, root, id, `{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"short","truncated_fields":["content"]}`+"\n")
	writeFullTranscript(t, root, id, `{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"the full untruncated text"}`+"\n")

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if got := turns[0].UserText; got != "the full untruncated text" {
		t.Fatalf("UserText = %q, want the full-transcript replacement", got)
	}
}

func TestLoadTurnsTruncatedWithoutFullTranscriptFailsClosed(t *testing.T) {
	root := t.TempDir()
	id := "sess-truncated-missing"
	writeTranscript(t, root, id, `{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"short","truncated_fields":["content"]}`+"\n")

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), id)
	if err == nil || !strings.Contains(err.Error(), "transcript_full.jsonl") {
		t.Fatalf("error = %v, want a diagnostic naming transcript_full.jsonl", err)
	}
}

func TestLoadTurnsRejectsUnsupportedConversationVersion(t *testing.T) {
	root := t.TempDir()
	id := "sess-versioned"
	writeTranscript(t, root, id, validTranscript())
	writeConversationDB(t, root, id, supportedConversationVersion+1)

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), id)
	if err == nil {
		t.Fatal("LoadTurns() accepted an unsupported conversation user_version")
	}
	if !errors.Is(err, ErrUnsupportedVersion) || !strings.Contains(err.Error(), "user_version=2") {
		t.Fatalf("error = %v, want ErrUnsupportedVersion naming user_version=2", err)
	}
}

func TestLoadTurnsMissingTranscriptFailsClosed(t *testing.T) {
	root := t.TempDir()
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), "sess-absent")
	if !errors.Is(err, ErrSessionNotFound) {
		t.Fatalf("error = %v, want ErrSessionNotFound", err)
	}
}

func TestLoadTurnsPermissionDeniedFailsClosed(t *testing.T) {
	if os.Geteuid() == 0 {
		t.Skip("root can read a chmod-000 file")
	}
	root := t.TempDir()
	id := "sess-forbidden"
	path := writeTranscript(t, root, id, validTranscript())
	if err := os.Chmod(path, 0o000); err != nil {
		t.Fatalf("chmod: %v", err)
	}
	t.Cleanup(func() { _ = os.Chmod(path, 0o644) })

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), id)
	if err == nil {
		t.Fatal("LoadTurns() succeeded on a permission-denied transcript")
	}
	if !strings.Contains(err.Error(), "permission denied") {
		t.Fatalf("error = %q, want a permission-denied diagnostic", err)
	}
}

func TestLoadTurnsPreservesUnknownRecordShape(t *testing.T) {
	root := t.TempDir()
	id := "sess-unknown-type"
	writeTranscript(t, root, id, strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"hello"}`,
		`{"step_index":1,"type":"SOME_FUTURE_TYPE","status":"DONE","created_at":"2026-12-10T14:00:00Z","content":"x"}`,
	}, "\n"))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if len(turns[0].Items) != 2 {
		t.Fatalf("items = %#v, want the unknown record preserved as a second item", turns[0].Items)
	}
	if turns[0].Items[1].Kind != conversation.ItemKindUnknown {
		t.Fatalf("unknown record kind = %q, want %q", turns[0].Items[1].Kind, conversation.ItemKindUnknown)
	}
}

// TestProviderReadsAuthorizedSample exercises the real provider/locator/
// parser against the authorized, redacted agy transcript shipped by the
// contract task (tests/fixtures/agy/transcript-user-input-sample.jsonl):
// session enumeration, designated-session load, and unified-record read all
// go through the same Provider interface production callers use.
func TestProviderReadsAuthorizedSample(t *testing.T) {
	sample, err := os.ReadFile(filepath.Join("..", "..", "..", "tests", "fixtures", "agy", "transcript-user-input-sample.jsonl"))
	if err != nil {
		t.Fatalf("read authorized sample: %v", err)
	}

	root := t.TempDir()
	const id = "authorized-sample"
	writeTranscript(t, root, id, string(sample))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")

	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 || sessions[0].ID != id {
		t.Fatalf("ListSessions() = %#v, want the authorized sample session", sessions)
	}

	session, err := p.GetSession(context.Background(), id)
	if err != nil {
		t.Fatalf("GetSession(%q): %v", id, err)
	}
	if session.Provider != conversation.ProviderAgy {
		t.Fatalf("sample session provider = %q, want agy", session.Provider)
	}

	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(%q): %v", id, err)
	}
	if len(turns) != 1 {
		t.Fatalf("LoadTurns() returned %d turns, want 1", len(turns))
	}
	if !strings.Contains(turns[0].UserText, "Reply with: ok") {
		t.Fatalf("sample user text = %q, want the authorized prompt", turns[0].UserText)
	}
	if len(turns[0].Items) != 1 || turns[0].Items[0].Kind != conversation.ItemKindUserMessage {
		t.Fatalf("sample items = %#v, want one unified user-message item", turns[0].Items)
	}
}

// tokenTranscript exercises the model/token projection: one turn with two
// PLANNER_RESPONSE steps (usage must sum), then a second turn with its own
// usage. Every step reports the same model.
func tokenTranscript() string {
	return strings.Join([]string{
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T15:00:00Z","content":"first"}`,
		`{"step_index":1,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:01Z","content":"a","model":"gpt-6.1-sol","input_tokens":100,"cache_read_tokens":10,"output_tokens":5}`,
		`{"step_index":2,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:02Z","content":"b","model":"gpt-6.1-sol","input_tokens":50,"cache_read_tokens":0,"output_tokens":2}`,
		`{"step_index":3,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T15:00:03Z","content":"second"}`,
		`{"step_index":4,"source":"MODEL","type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:04Z","content":"c","model":"gpt-6.1-sol","input_tokens":7,"cache_read_tokens":1,"output_tokens":1}`,
	}, "\n") + "\n"
}

// TestLoadTurnsParsesModelAndTokenUsage covers AC "agy PLANNER_RESPONSE
// model/input_tokens/cache_read_tokens/output_tokens are parsed into
// Turn.TokenUsage and Session.Model": the per-turn counters accumulate across
// multiple planner steps, cache_read_tokens maps to CacheTokens, and the
// session carries the first reported model.
func TestLoadTurnsParsesModelAndTokenUsage(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-tokens", tokenTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), "sess-tokens")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if len(turns) != 2 {
		t.Fatalf("turns = %d, want 2", len(turns))
	}
	if got, want := turns[0].TokenUsage, (conversation.TokenUsage{InputTokens: 150, OutputTokens: 7, CacheTokens: 10}); got != want {
		t.Errorf("turn 0 usage = %+v, want %+v", got, want)
	}
	if got, want := turns[1].TokenUsage, (conversation.TokenUsage{InputTokens: 7, OutputTokens: 1, CacheTokens: 1}); got != want {
		t.Errorf("turn 1 usage = %+v, want %+v", got, want)
	}

	session, err := p.GetSession(context.Background(), "sess-tokens")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.Model != "gpt-6.1-sol" {
		t.Errorf("Session.Model = %q, want gpt-6.1-sol", session.Model)
	}
	if got, want := session.TokenUsage, (conversation.TokenUsage{InputTokens: 157, OutputTokens: 8, CacheTokens: 11}); got != want {
		t.Errorf("session usage = %+v, want %+v", got, want)
	}

	// ListSessions must resolve the model too (the summaries table has no
	// model column, so this exercises the bounded transcript head scan).
	listed, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(listed) != 1 || listed[0].Model != "gpt-6.1-sol" {
		t.Fatalf("ListSessions() = %#v, want one session with model gpt-6.1-sol", listed)
	}
}

// TestNormalizeEmitsTokenSignalShape proves the tokens signal can see agy
// usage: after the provider fills Turn.TokenUsage/Session.Model, the shared
// normalized-record projection (the layer query_session_signals(type=tokens)
// filters with `.type == "assistant" and .message has usage`) carries the
// readable model and counters.
func TestNormalizeEmitsTokenSignalShape(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-signal", tokenTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	session, err := p.GetSession(context.Background(), "sess-signal")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	turns, err := p.LoadTurns(context.Background(), "sess-signal")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}

	var assistant int
	for _, record := range providerrecords.Normalize(session, turns) {
		if record["type"] != "assistant" {
			continue
		}
		assistant++
		message, _ := record["message"].(map[string]interface{})
		if message["model"] != "gpt-6.1-sol" {
			t.Errorf("assistant message.model = %v, want gpt-6.1-sol", message["model"])
		}
		usage, ok := message["usage"].(map[string]interface{})
		if !ok {
			t.Fatalf("assistant record has no message.usage: %#v", record)
		}
		if usage["input_tokens"] != 150 && usage["input_tokens"] != 7 {
			t.Errorf("message.usage.input_tokens = %v, want a per-turn count", usage["input_tokens"])
		}
		if _, ok := usage["cache_tokens"]; !ok {
			t.Errorf("message.usage is missing cache_tokens: %#v", usage)
		}
	}
	if assistant != 2 {
		t.Fatalf("normalized assistant records = %d, want one per turn (2)", assistant)
	}
}

// TestLoadTurnsMissingUsageIsZero covers AC "missing usage fields yield zero
// values without an error".
func TestLoadTurnsMissingUsageIsZero(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-nousage", strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T15:00:00Z","content":"hi"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:01Z","content":"hello"}`,
	}, "\n"))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), "sess-nousage")
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if turns[0].TokenUsage.HasAny() {
		t.Fatalf("turn usage = %+v, want the zero value", turns[0].TokenUsage)
	}
	if turns[0].TokenUsage != (conversation.TokenUsage{}) {
		t.Fatalf("turn usage = %+v, want the zero value", turns[0].TokenUsage)
	}

	session, err := p.GetSession(context.Background(), "sess-nousage")
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.Model != "" || session.TokenUsage.HasAny() {
		t.Fatalf("session metadata = model %q usage %+v, want zero values", session.Model, session.TokenUsage)
	}
}

// TestLoadTurnsNonNumericTokenFailsClosed covers AC "non-numeric/corrupt
// records fail closed with a line-numbered diagnostic": the value is not
// coerced to zero. GetSession stays tolerant (metadata lookup) and leaves the
// token total unset rather than reporting a partial one.
func TestLoadTurnsNonNumericTokenFailsClosed(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "sess-badtoken", strings.Join([]string{
		`{"step_index":0,"type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T15:00:00Z","content":"hi"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T15:00:01Z","content":"hello","model":"gpt-6.1-sol","input_tokens":"15200","output_tokens":3}`,
	}, "\n"))

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	_, err := p.LoadTurns(context.Background(), "sess-badtoken")
	if err == nil {
		t.Fatal("LoadTurns() accepted a non-numeric input_tokens value")
	}
	for _, want := range []string{"line 2", "input_tokens", "invalid"} {
		if !strings.Contains(err.Error(), want) {
			t.Fatalf("error = %q, want it to mention %q", err, want)
		}
	}

	session, err := p.GetSession(context.Background(), "sess-badtoken")
	if err != nil {
		t.Fatalf("GetSession() must stay tolerant of a damaged transcript: %v", err)
	}
	if session.TokenUsage.HasAny() {
		t.Fatalf("tolerant GetSession reported a partial usage: %+v", session.TokenUsage)
	}
	if session.Model != "gpt-6.1-sol" {
		t.Errorf("Session.Model = %q, want the model readable without the token parse", session.Model)
	}
}

// TestFixtureSessionBasicCarriesTokenUsage ties the committed fixture to the
// parser: the PLANNER_RESPONSE steps carry model/input_tokens/
// cache_read_tokens/output_tokens, and both the per-turn and session-level
// readings are derived from them.
func TestFixtureSessionBasicCarriesTokenUsage(t *testing.T) {
	root := t.TempDir()
	const id = "fixture-basic-tokens"
	installAgyFixture(t, root, id, "session-basic.jsonl")

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	turns, err := p.LoadTurns(context.Background(), id)
	if err != nil {
		t.Fatalf("LoadTurns(): %v", err)
	}
	if got, want := turns[0].TokenUsage, (conversation.TokenUsage{InputTokens: 15200, OutputTokens: 34, CacheTokens: 0}); got != want {
		t.Errorf("turn 0 usage = %+v, want %+v", got, want)
	}
	if got, want := turns[1].TokenUsage, (conversation.TokenUsage{InputTokens: 800, OutputTokens: 5, CacheTokens: 128}); got != want {
		t.Errorf("turn 1 usage = %+v, want %+v", got, want)
	}

	session, err := p.GetSession(context.Background(), id)
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if session.Model != "gpt-6.1-sol" {
		t.Errorf("Session.Model = %q, want gpt-6.1-sol", session.Model)
	}
	if got, want := session.TokenUsage, (conversation.TokenUsage{InputTokens: 16000, OutputTokens: 39, CacheTokens: 128}); got != want {
		t.Errorf("session usage = %+v, want %+v", got, want)
	}
}

// sessionExtensionPath decodes the Extensions bag and returns its "path" value
// (empty when absent).
func sessionExtensionPath(t *testing.T, session conversation.Session) string {
	t.Helper()
	var ext map[string]string
	if err := json.Unmarshal(session.Extensions, &ext); err != nil {
		t.Fatalf("unmarshal Extensions: %v", err)
	}
	return ext["path"]
}

// TestSummariesSessionRecordsSourcePath covers AC "agy 会话的 FTS SourceMeta
// 含真实 path/size/mtime" from the provider side: a summaries-listed session
// records the absolute transcript path in Extensions["path"], which is what
// ftsindex.DefaultSourceMeta stats for the invalidation fingerprint.
func TestSummariesSessionRecordsSourcePath(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	const id = "conv-source-path"
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		{
			"id":         id,
			"title":      "Path session",
			"workspaces": `["file://` + project + `"]`,
			"modified":   "2026-12-10 14:00:00+00:00",
		},
	})
	transcript := writeTranscript(t, root, id, validTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions() returned %d sessions, want 1", len(sessions))
	}
	if got := sessionExtensionPath(t, sessions[0]); got != transcript {
		t.Errorf("Extensions[path] = %q, want the transcript %q", got, transcript)
	}

	// GetSession (the exact-session path) records the same fingerprint.
	session, err := p.GetSession(context.Background(), id)
	if err != nil {
		t.Fatalf("GetSession(): %v", err)
	}
	if got := sessionExtensionPath(t, session); got != transcript {
		t.Errorf("GetSession Extensions[path] = %q, want %q", got, transcript)
	}
}

// TestFilesSessionRecordsSourcePath covers the files-backend half: a session
// enumerated from disk (no summaries row) also records its transcript path.
func TestFilesSessionRecordsSourcePath(t *testing.T) {
	root := t.TempDir()
	const id = "conv-files-path"
	transcript := writeTranscript(t, root, id, validTranscript())

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions() returned %d sessions, want 1", len(sessions))
	}
	if got := sessionExtensionPath(t, sessions[0]); got != transcript {
		t.Errorf("Extensions[path] = %q, want the transcript %q", got, transcript)
	}
}

// TestConversationDBOnlySessionRecordsDBPath covers the fallback file: a
// session that has only its per-conversation database (no transcript yet)
// fingerprints that database rather than degrading to UpdatedAt.
func TestConversationDBOnlySessionRecordsDBPath(t *testing.T) {
	root := t.TempDir()
	const id = "conv-db-only"
	writeConversationDB(t, root, id, supportedConversationVersion)

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions() returned %d sessions, want 1", len(sessions))
	}
	want := filepath.Join(root, "conversations", id+".db")
	if got := sessionExtensionPath(t, sessions[0]); got != want {
		t.Errorf("Extensions[path] = %q, want the conversation DB %q", got, want)
	}
}

// TestSummariesSessionWithoutFilesOmitsSourcePath covers the AC "缺失路径时
// 回退 UpdatedAt" from the provider side: a summaries row with no transcript
// and no conversation DB on disk must not record a path, so
// ftsindex.DefaultSourceMeta falls back to UpdatedAt.
func TestSummariesSessionWithoutFilesOmitsSourcePath(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	const id = "conv-no-files"
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		{
			"id":         id,
			"workspaces": `["file://` + project + `"]`,
			"modified":   "2026-12-10 14:00:00+00:00",
		},
	})

	p := NewProvider(agy.NewAgyLocatorAt(root), project)
	sessions, err := p.ListSessions(context.Background())
	if err != nil {
		t.Fatalf("ListSessions(): %v", err)
	}
	if len(sessions) != 1 {
		t.Fatalf("ListSessions() returned %d sessions, want 1", len(sessions))
	}
	if got := sessionExtensionPath(t, sessions[0]); got != "" {
		t.Errorf("Extensions[path] = %q, want empty so DefaultSourceMeta falls back to UpdatedAt", got)
	}
}

// validTranscript is one user input, one planner step with a tool call, its
// generic tool result, and a final planner message. Every line uses only the
// contract-documented fields.
func validTranscript() string {
	return strings.Join([]string{
		`{"step_index":0,"source":"USER_EXPLICIT","type":"USER_INPUT","status":"DONE","created_at":"2026-12-10T13:59:58Z","content":"hello"}`,
		`{"step_index":1,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T14:00:00Z","content":"running","thinking":"think","tool_calls":[{"name":"read_file","args":{"path":"a.txt"}}]}`,
		`{"step_index":2,"type":"GENERIC","status":"DONE","created_at":"2026-12-10T14:00:01Z","content":"file body"}`,
		`{"step_index":3,"type":"PLANNER_RESPONSE","status":"DONE","created_at":"2026-12-10T14:00:02Z","content":"done"}`,
	}, "\n") + "\n"
}

func writeTranscript(t *testing.T, root, id, content string) string {
	t.Helper()
	path := filepath.Join(root, "brain", id, ".system_generated", "logs", "transcript.jsonl")
	testutil.WriteFile(t, path, content)
	return path
}

func writeFullTranscript(t *testing.T, root, id, content string) {
	t.Helper()
	testutil.WriteFile(t, filepath.Join(root, "brain", id, ".system_generated", "logs", "transcript_full.jsonl"), content)
}

func writeSummaries(t *testing.T, root string, version int, rows []map[string]string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir root: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()

	// The full documented shape (tests/fixtures/agy/conversation-schema.json
	// "summaries.columns"): every column the provider projects exists, so a
	// row can carry the real observed metadata. Legacy stores with fewer
	// columns are covered separately by writeLegacySummaries.
	statements := []string{
		`CREATE TABLE search_schema_version (version INTEGER)`,
		`CREATE TABLE conversation_summaries (
			conversation_id TEXT, title TEXT, workspace_uris TEXT, last_modified_time TEXT,
			last_user_input_time TEXT, status TEXT, source TEXT,
			parent_conversation_id TEXT, agent_name TEXT, nesting_depth INTEGER)`,
		`INSERT INTO search_schema_version(version) VALUES (` + itoa(version) + `)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("exec %q: %v", statement, err)
		}
	}
	for _, row := range rows {
		// An unset nesting_depth is NULL, not the empty string: the column is
		// INTEGER, and the provider scans it through a nullable int.
		var nesting interface{}
		if value := row["nesting"]; value != "" {
			parsed, err := strconv.Atoi(value)
			if err != nil {
				t.Fatalf("nesting depth %q: %v", value, err)
			}
			nesting = parsed
		}
		if _, err := db.Exec(
			`INSERT INTO conversation_summaries(
				conversation_id, title, workspace_uris, last_modified_time,
				last_user_input_time, status, source,
				parent_conversation_id, agent_name, nesting_depth)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			row["id"], row["title"], row["workspaces"], row["modified"],
			row["last_user_input"], row["status"], row["source"],
			row["parent"], row["agent"], nesting,
		); err != nil {
			t.Fatalf("insert summary row: %v", err)
		}
	}
}

// writeDatetimeSummaries creates the measured real-store shape: the timestamp
// columns are declared DATETIME (PRAGMA table_info) while their values are
// stored as ISO-8601 text. The driver honours the declaration and returns a
// DATETIME-declared value as time.Time on a raw scan, which is exactly the
// bounded-pagination failure mode the CAST(... AS TEXT) projection fixes. The
// TEXT-declared fixture (writeSummaries) never exercised this.
func writeDatetimeSummaries(t *testing.T, root string, version int, rows []map[string]string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir root: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()

	statements := []string{
		`CREATE TABLE search_schema_version (version INTEGER)`,
		`CREATE TABLE conversation_summaries (
			conversation_id TEXT, title TEXT, workspace_uris TEXT, last_modified_time DATETIME,
			last_user_input_time DATETIME, status TEXT, source TEXT,
			parent_conversation_id TEXT, agent_name TEXT, nesting_depth INTEGER)`,
		`INSERT INTO search_schema_version(version) VALUES (` + itoa(version) + `)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("exec %q: %v", statement, err)
		}
	}
	for _, row := range rows {
		var nesting interface{}
		if value := row["nesting"]; value != "" {
			parsed, err := strconv.Atoi(value)
			if err != nil {
				t.Fatalf("nesting depth %q: %v", value, err)
			}
			nesting = parsed
		}
		if _, err := db.Exec(
			`INSERT INTO conversation_summaries(
				conversation_id, title, workspace_uris, last_modified_time,
				last_user_input_time, status, source,
				parent_conversation_id, agent_name, nesting_depth)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			row["id"], row["title"], row["workspaces"], row["modified"],
			row["last_user_input"], row["status"], row["source"],
			row["parent"], row["agent"], nesting,
		); err != nil {
			t.Fatalf("insert summary row: %v", err)
		}
	}
}

// writeLegacySummaries creates the pre-DIR-030 four-column shape so the
// provider's column-tolerance can be exercised: a store that predates the
// documented metadata columns must still list, with those fields at zero.
func writeLegacySummaries(t *testing.T, root string, version int, rows []map[string]string) {
	t.Helper()
	if err := os.MkdirAll(root, 0o755); err != nil {
		t.Fatalf("mkdir root: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()

	statements := []string{
		`CREATE TABLE search_schema_version (version INTEGER)`,
		`CREATE TABLE conversation_summaries (conversation_id TEXT, title TEXT, workspace_uris TEXT, last_modified_time TEXT)`,
		`INSERT INTO search_schema_version(version) VALUES (` + itoa(version) + `)`,
	}
	for _, statement := range statements {
		if _, err := db.Exec(statement); err != nil {
			t.Fatalf("exec %q: %v", statement, err)
		}
	}
	for _, row := range rows {
		if _, err := db.Exec(
			`INSERT INTO conversation_summaries(conversation_id, title, workspace_uris, last_modified_time) VALUES (?, ?, ?, ?)`,
			row["id"], row["title"], row["workspaces"], row["modified"],
		); err != nil {
			t.Fatalf("insert summary row: %v", err)
		}
	}
}

func writeConversationDB(t *testing.T, root, id string, userVersion int) {
	t.Helper()
	dir := filepath.Join(root, "conversations")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatalf("mkdir conversations: %v", err)
	}
	db, err := sql.Open("sqlite", filepath.Join(dir, id+".db"))
	if err != nil {
		t.Fatalf("open conversation db: %v", err)
	}
	defer db.Close()
	if _, err := db.Exec(`PRAGMA user_version = ` + itoa(userVersion)); err != nil {
		t.Fatalf("set user_version: %v", err)
	}
}

func itoa(v int) string {
	return strconv.Itoa(v)
}

// ── bounded (cursor) listing ────────────────────────────────────────────────

func sessionIDs(sessions []conversation.Session) []string {
	ids := make([]string, len(sessions))
	for i, session := range sessions {
		ids[i] = session.ID
	}
	return ids
}

func requireIDs(t *testing.T, got []conversation.Session, want []string) {
	t.Helper()
	gotIDs := sessionIDs(got)
	if len(gotIDs) != len(want) {
		t.Fatalf("session ids = %v, want %v", gotIDs, want)
	}
	for i := range want {
		if gotIDs[i] != want[i] {
			t.Fatalf("session ids = %v, want %v", gotIDs, want)
		}
	}
}

// pagedListingOrderStore writes rows whose last_modified_time order differs
// from their creation order (CreatedAt = last_user_input_time when recorded,
// otherwise last_modified_time), plus a same-timestamp pair that only the
// conversation-id tie-break can order. It is the fixture for both the
// full-listing and keyset-order assertions.
func pagedListingOrderStore(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		// CreatedAt 12:00, last_modified 10:00.
		{"id": "conv-newest", "title": "keep newest",
			"modified": "2026-12-10 10:00:00.000000001+00:00", "last_user_input": "2026-12-10 12:00:00.000000001+00:00"},
		// No last_user_input_time: CreatedAt falls back to last_modified 11:00.
		{"id": "conv-middle", "title": "keep middle",
			"modified": "2026-12-10 11:00:00.000000001+00:00"},
		// CreatedAt 09:00 even though last_modified is the newest 13:00.
		{"id": "conv-oldest", "title": "drop oldest",
			"modified": "2026-12-10 13:00:00.000000001+00:00", "last_user_input": "2026-12-10 09:00:00.000000001+00:00"},
		{"id": "conv-b", "title": "keep b",
			"modified": "2026-12-10 10:30:00.000000001+00:00", "last_user_input": ""},
		// Same CreatedAt: ordered by conversation id ascending.
		{"id": "conv-tie-b", "title": "keep tie b",
			"modified": "2026-12-10 10:15:00.000000001+00:00"},
		{"id": "conv-tie-a", "title": "keep tie a",
			"modified": "2026-12-10 10:15:00.000000001+00:00"},
	})
	return root
}

// TestListSessionsPageMatchesFullListingOrder is the pagination-order AC: the
// keyset pages reproduce the full listing's canonical order (CreatedAt DESC,
// conversation ID ASC) exactly, including when last_modified_time would imply
// a different order and when two creations tie.
func TestListSessionsPageMatchesFullListingOrder(t *testing.T) {
	root := pagedListingOrderStore(t)
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	ctx := context.Background()

	full, _, err := p.ListSessionsFiltered(ctx, conversation.SessionFilter{})
	if err != nil {
		t.Fatalf("ListSessionsFiltered(): %v", err)
	}
	want := []string{"conv-newest", "conv-middle", "conv-b", "conv-tie-a", "conv-tie-b", "conv-oldest"}
	requireIDs(t, full, want)

	var paged []conversation.Session
	cursor := ""
	pages := 0
	for {
		page, err := p.listSessionsPage(ctx, conversation.SessionFilter{}, cursor, 2)
		if err != nil {
			t.Fatalf("listSessionsPage(cursor=%q): %v", cursor, err)
		}
		if len(page.Sessions) > 2 {
			t.Fatalf("page returned %d sessions, want <= 2", len(page.Sessions))
		}
		paged = append(paged, page.Sessions...)
		pages++
		if page.NextCursor == "" {
			break
		}
		if pages > len(want) {
			t.Fatalf("pagination did not terminate after %d pages", pages)
		}
		cursor = page.NextCursor
	}
	if pages != 3 {
		t.Fatalf("pages = %d, want 3 (6 rows in 2-row pages)", pages)
	}
	requireIDs(t, paged, want)
}

// TestFetchSessionsBoundedMatchesFullListingTopN pins the bounded entry point
// to the same answer the unbounded path gives for the same limit, and checks
// that a limit larger than the corpus returns everything.
func TestFetchSessionsBoundedMatchesFullListingTopN(t *testing.T) {
	root := pagedListingOrderStore(t)
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	ctx := context.Background()

	full, _, err := p.ListSessionsFiltered(ctx, conversation.SessionFilter{})
	if err != nil {
		t.Fatalf("ListSessionsFiltered(): %v", err)
	}

	bounded, err := p.FetchSessionsBounded(ctx, conversation.SessionFilter{}, 3)
	if err != nil {
		t.Fatalf("FetchSessionsBounded(limit=3): %v", err)
	}
	requireIDs(t, bounded, sessionIDs(full)[:3])

	all, err := p.FetchSessionsBounded(ctx, conversation.SessionFilter{}, len(full)+5)
	if err != nil {
		t.Fatalf("FetchSessionsBounded(limit>corpus): %v", err)
	}
	requireIDs(t, all, sessionIDs(full))
}

// TestFetchSessionsBoundedEmptyResult covers the empty page / exhausted
// cursor arm: a filter that matches nothing is an empty result with no error,
// not a stall or an error.
func TestFetchSessionsBoundedEmptyResult(t *testing.T) {
	root := pagedListingOrderStore(t)
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	ctx := context.Background()

	empty, err := p.FetchSessionsBounded(ctx, conversation.SessionFilter{TitleContains: "no-such-title"}, 5)
	if err != nil {
		t.Fatalf("FetchSessionsBounded(no match): %v", err)
	}
	if len(empty) != 0 {
		t.Fatalf("no-match listing = %v, want empty", sessionIDs(empty))
	}

	// A store with zero summaries rows is also an empty, terminated listing.
	emptyRoot := t.TempDir()
	writeSummaries(t, emptyRoot, supportedSummariesVersion, nil)
	emptyProvider := NewProvider(agy.NewAgyLocatorAt(emptyRoot), "")
	page, err := emptyProvider.ListSessionsPage(ctx, conversation.SessionFilter{}, "")
	if err != nil {
		t.Fatalf("ListSessionsPage(empty store): %v", err)
	}
	if len(page.Sessions) != 0 || page.NextCursor != "" {
		t.Fatalf("empty store page = %#v, want no sessions and no cursor", page)
	}
}

// TestFetchSessionsBoundedContinuesPastFilteredPage is the filtered-page
// boundary: the newest page contains no matching session, so the bounded
// fetch must follow the cursor into the next page rather than returning an
// empty result.
func TestFetchSessionsBoundedContinuesPastFilteredPage(t *testing.T) {
	root := t.TempDir()
	base := time.Date(2026, 12, 10, 10, 0, 0, 0, time.UTC)
	rows := make([]map[string]string, 0, 130)
	// 130 rows; CreatedAt ascends with i, so DESC order puts i=129 first and
	// the two matching (i=0,1) rows on the second page (page size 128).
	for i := 0; i < 130; i++ {
		title := "drop"
		if i < 2 {
			title = "keep"
		}
		rows = append(rows, map[string]string{
			"id":       fmt.Sprintf("conv-%03d", i),
			"title":    title,
			"modified": base.Add(time.Duration(i) * time.Minute).Format("2006-01-02 15:04:05.000000000+00:00"),
		})
	}
	writeSummaries(t, root, supportedSummariesVersion, rows)

	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	got, err := p.FetchSessionsBounded(context.Background(), conversation.SessionFilter{TitleContains: "keep"}, 1)
	if err != nil {
		t.Fatalf("FetchSessionsBounded(keep, limit=1): %v", err)
	}
	requireIDs(t, got, []string{"conv-001"})
}

// TestListSessionsPageRejectsInvalidCursor covers the diagnostic-cursor AC:
// every malformed cursor shape is an explicit error, never a silent restart.
func TestListSessionsPageRejectsInvalidCursor(t *testing.T) {
	root := pagedListingOrderStore(t)
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	ctx := context.Background()

	cursors := map[string]string{
		"not base64":         "not-a-cursor!!",
		"not json":           base64.RawURLEncoding.EncodeToString([]byte("not json")),
		"missing id":         base64.RawURLEncoding.EncodeToString([]byte(`{"c":"2026-12-10 10:00:00+00:00"}`)),
		"empty conversation": base64.RawURLEncoding.EncodeToString([]byte(`{"c":"","id":""}`)),
	}
	for name, cursor := range cursors {
		t.Run(name, func(t *testing.T) {
			if _, err := p.ListSessionsPage(ctx, conversation.SessionFilter{}, cursor); err == nil {
				t.Fatalf("cursor %q accepted, want an invalid-cursor error", cursor)
			} else if !strings.Contains(err.Error(), "invalid session cursor") {
				t.Fatalf("cursor %q error = %v, want it to name an invalid session cursor", cursor, err)
			}
		})
	}

	// A cursor issued by the provider itself must round-trip.
	page, err := p.listSessionsPage(ctx, conversation.SessionFilter{}, "", 2)
	if err != nil {
		t.Fatalf("first page: %v", err)
	}
	if page.NextCursor == "" {
		t.Fatal("first page has no cursor; cannot check round-trip")
	}
	if _, err := p.ListSessionsPage(ctx, conversation.SessionFilter{}, page.NextCursor); err != nil {
		t.Fatalf("provider-issued cursor rejected: %v", err)
	}
}

// datetimeSummariesStore mirrors pagedListingOrderStore but with the measured
// real-store declarations: last_modified_time / last_user_input_time are
// DATETIME while the stored values remain ISO-8601 text. Same creation order
// (CreatedAt DESC, conversation ID ASC), so the pages must reproduce it too.
func datetimeSummariesStore(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	writeDatetimeSummaries(t, root, supportedSummariesVersion, []map[string]string{
		// CreatedAt 12:00, last_modified 10:00.
		{"id": "conv-newest", "title": "keep newest",
			"modified": "2026-12-10 10:00:00.000000001+00:00", "last_user_input": "2026-12-10 12:00:00.000000001+00:00"},
		// No last_user_input_time: CreatedAt falls back to last_modified 11:00.
		{"id": "conv-middle", "title": "keep middle",
			"modified": "2026-12-10 11:00:00.000000001+00:00"},
		// CreatedAt 09:00 even though last_modified is the newest 13:00.
		{"id": "conv-oldest", "title": "drop oldest",
			"modified": "2026-12-10 13:00:00.000000001+00:00", "last_user_input": "2026-12-10 09:00:00.000000001+00:00"},
		{"id": "conv-b", "title": "keep b",
			"modified": "2026-12-10 10:30:00.000000001+00:00", "last_user_input": ""},
		// Same CreatedAt: ordered by conversation id ascending. With 2-row
		// pages the pair straddles page 2/3, so the cursor tie-break is on the
		// path between them.
		{"id": "conv-tie-b", "title": "keep tie b",
			"modified": "2026-12-10 10:15:00.000000001+00:00"},
		{"id": "conv-tie-a", "title": "keep tie a",
			"modified": "2026-12-10 10:15:00.000000001+00:00"},
	})
	return root
}

// TestSummariesReaderDatetimeColumnsProjectStoredText pins the CAST projection:
// every non-numeric column is selected as CAST(<col> AS TEXT), the numeric
// column keeps its native type, and the raw-value projection returns the
// stored timestamp text verbatim (a time.Time here is the real-store bug).
func TestSummariesReaderDatetimeColumnsProjectStoredText(t *testing.T) {
	root := datetimeSummariesStore(t)
	path := filepath.Join(root, "conversation_summaries.db")
	db, err := sql.Open("sqlite", readOnlyDSN(path))
	if err != nil {
		t.Fatalf("open summaries db: %v", err)
	}
	defer db.Close()

	ctx := context.Background()
	reader, err := newSummariesReader(ctx, db, path)
	if err != nil {
		t.Fatalf("newSummariesReader(): %v", err)
	}
	for _, spec := range summariesColumns {
		if spec.numeric {
			if strings.Contains(reader.selectList, "CAST("+spec.column) {
				t.Errorf("selectList = %q: numeric column %q must stay native", reader.selectList, spec.column)
			}
			continue
		}
		want := "CAST(" + spec.column + " AS TEXT)"
		if !strings.Contains(reader.selectList, want) {
			t.Errorf("selectList = %q: missing %q for non-numeric column %q", reader.selectList, want, spec.column)
		}
	}

	rows, err := db.QueryContext(ctx,
		`SELECT `+reader.selectList+` FROM conversation_summaries WHERE conversation_id = 'conv-newest'`)
	if err != nil {
		t.Fatalf("query: %v", err)
	}
	defer rows.Close()
	if !rows.Next() {
		t.Fatal("conv-newest row missing")
	}
	values, err := scanSummaryValues(rows, len(reader.columns))
	if err != nil {
		t.Fatalf("scanSummaryValues(): %v", err)
	}
	row, err := reader.rowFromValues(values)
	if err != nil {
		t.Fatalf("rowFromValues(): %v", err)
	}
	if got, want := row.LastModified, "2026-12-10 10:00:00.000000001+00:00"; got != want {
		t.Errorf("LastModified = %q, want the stored text %q", got, want)
	}
	if got, want := row.LastUserInput, "2026-12-10 12:00:00.000000001+00:00"; got != want {
		t.Errorf("LastUserInput = %q, want the stored text %q", got, want)
	}
}

// TestListSessionsPageDatetimeDeclaredColumns drives the bounded path on the
// real-store column declarations: first page, cursor continuation, exhaustion,
// and the same-timestamp id tie-break. It asserts the cursor carries the
// stored timestamp text byte-for-byte (RFC3339Nano formatting would replace
// the date/time space with "T"), and that no row is dropped as unreadable.
func TestListSessionsPageDatetimeDeclaredColumns(t *testing.T) {
	root := datetimeSummariesStore(t)
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	ctx := context.Background()

	want := []string{"conv-newest", "conv-middle", "conv-b", "conv-tie-a", "conv-tie-b", "conv-oldest"}
	// Cursor after each cursor-bearing page = the Created text of that page's
	// last returned row, exactly as stored.
	wantCursors := []string{
		"2026-12-10 11:00:00.000000001+00:00", // conv-middle falls back to last_modified
		"2026-12-10 10:15:00.000000001+00:00", // conv-tie-a, same timestamp as conv-tie-b
	}

	var paged []conversation.Session
	cursor := ""
	pages := 0
	for {
		page, err := p.listSessionsPage(ctx, conversation.SessionFilter{}, cursor, 2)
		if err != nil {
			t.Fatalf("listSessionsPage(cursor=%q): %v", cursor, err)
		}
		if len(page.Sessions) > 2 {
			t.Fatalf("page returned %d sessions, want <= 2", len(page.Sessions))
		}
		paged = append(paged, page.Sessions...)
		if page.NextCursor == "" {
			pages++
			break
		}
		if pages >= len(wantCursors) {
			t.Fatalf("unexpected extra page %d after %d pages", pages+1, len(wantCursors))
		}
		key, err := decodeAgyCursor(page.NextCursor)
		if err != nil {
			t.Fatalf("decode cursor from page %d: %v", pages+1, err)
		}
		if got, want := key.Created, wantCursors[pages]; got != want {
			t.Fatalf("page %d cursor Created = %q, want the stored text %q", pages+1, got, want)
		}
		if strings.Contains(key.Created, "T") || strings.Contains(key.Created, "Z") {
			t.Fatalf("page %d cursor Created = %q looks time.Time-formatted, not stored text", pages+1, key.Created)
		}
		pages++
		cursor = page.NextCursor
	}
	if pages != 3 {
		t.Fatalf("pages = %d, want 3 (6 rows in 2-row pages)", pages)
	}
	requireIDs(t, paged, want)
	if warnings := p.Warnings(); len(warnings) != 0 {
		t.Fatalf("Warnings() = %v, want none", warnings)
	}
}

// TestFetchSessionsBoundedDatetimeDeclaredColumns pins the bounded entry point
// on the DATETIME-declared store: a limit smaller than the corpus is answered
// from pages, a limit larger than the corpus returns everything, and the
// projection records no unreadable-row warning.
func TestFetchSessionsBoundedDatetimeDeclaredColumns(t *testing.T) {
	root := datetimeSummariesStore(t)
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	ctx := context.Background()

	want := []string{"conv-newest", "conv-middle", "conv-b", "conv-tie-a", "conv-tie-b", "conv-oldest"}

	top, err := p.FetchSessionsBounded(ctx, conversation.SessionFilter{}, 3)
	if err != nil {
		t.Fatalf("FetchSessionsBounded(limit=3): %v", err)
	}
	requireIDs(t, top, want[:3])

	all, err := p.FetchSessionsBounded(ctx, conversation.SessionFilter{}, len(want)+5)
	if err != nil {
		t.Fatalf("FetchSessionsBounded(limit>corpus): %v", err)
	}
	requireIDs(t, all, want)

	for _, warning := range p.Warnings() {
		if strings.Contains(warning, "unexpected driver value") {
			t.Fatalf("bounded listing recorded %q, want the stored text to project cleanly", warning)
		}
	}
}

// TestFetchSessionsBoundedSkipsTranscriptOnlySessions documents the bounded
// path's source: pages come from the summaries table, so a conversation that
// exists only on disk is not part of a paged sequence (the unbounded listing
// still includes it). This is the explicit trade for boundedness.
func TestFetchSessionsBoundedIsSummariesBacked(t *testing.T) {
	root := t.TempDir()
	writeTranscript(t, root, "disk-only", validTranscript())
	// A summaries database is present but does not name the transcript-only
	// conversation: the unbounded listing falls back to the on-disk layout,
	// while the paged listing can only page what the summaries table records.
	writeSummaries(t, root, supportedSummariesVersion, nil)
	p := NewProvider(agy.NewAgyLocatorAt(root), "")
	ctx := context.Background()

	full, _, err := p.ListSessionsFiltered(ctx, conversation.SessionFilter{})
	if err != nil {
		t.Fatalf("ListSessionsFiltered(): %v", err)
	}
	requireIDs(t, full, []string{"disk-only"})

	bounded, err := p.FetchSessionsBounded(ctx, conversation.SessionFilter{}, 5)
	if err != nil {
		t.Fatalf("FetchSessionsBounded(): %v", err)
	}
	if len(bounded) != 0 {
		t.Fatalf("summaries-backed bounded listing = %v, want no disk-only sessions", sessionIDs(bounded))
	}
}
