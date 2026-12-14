package querysessions

// Regression coverage for gap-agy-status-filter-misclassifies-provider.
//
// The original defect: query_sessions {provider:"agy", status:"active"}
// failed with a message claiming *"Claude sessions don't carry this
// metadata"*, silently lumping agy in with Claude even though the agy
// summaries store populates status/source/lineage columns. The sibling
// summaries-metadata mapping (internal/provider/agy) made the filter
// satisfiable and the error text provider-specific; these tests pin both
// halves at the query_sessions boundary:
//
//   - agy accepts status/archived and returns the summaries-derived set
//     (non-zero assertion, and every entry's status is the mapped value);
//   - the fail-closed error for an argument a provider truly cannot carry
//     names the provider that was actually requested.

import (
	"database/sql"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	_ "modernc.org/sqlite"
)

// agySummariesSchemaVersion is the search_schema_version the verified agy
// summaries contract documents (tests/fixtures/agy/conversation-schema.json).
// It mirrors the provider's supportedSummariesVersion, which is unexported.
const agySummariesSchemaVersion = 3

type agySummaryRow struct {
	id     string
	title  string
	status string
}

// writeAgySummariesFixture creates a conversation_summaries.db with the full
// documented column shape, so every mapped field exists and a row can carry
// the real observed status value.
func writeAgySummariesFixture(t *testing.T, root, project string, rows []agySummaryRow) {
	t.Helper()
	require.NoError(t, os.MkdirAll(root, 0o755))

	db, err := sql.Open("sqlite", filepath.Join(root, "conversation_summaries.db"))
	require.NoError(t, err)
	t.Cleanup(func() { _ = db.Close() })

	for _, statement := range []string{
		`CREATE TABLE search_schema_version (version INTEGER)`,
		`CREATE TABLE conversation_summaries (
			conversation_id TEXT, title TEXT, workspace_uris TEXT, last_modified_time TEXT,
			last_user_input_time TEXT, status TEXT, source TEXT,
			parent_conversation_id TEXT, agent_name TEXT, nesting_depth INTEGER)`,
	} {
		_, err := db.Exec(statement)
		require.NoError(t, err)
	}
	_, err = db.Exec(`INSERT INTO search_schema_version(version) VALUES (?)`, agySummariesSchemaVersion)
	require.NoError(t, err)

	for i, row := range rows {
		_, err := db.Exec(
			`INSERT INTO conversation_summaries(
				conversation_id, title, workspace_uris, last_modified_time,
				last_user_input_time, status, source,
				parent_conversation_id, agent_name, nesting_depth)
			 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
			row.id, row.title, `["file://`+project+`"]`,
			"2026-12-10 09:0"+string(rune('0'+i))+":00+00:00",
			"2026-12-10 09:0"+string(rune('0'+i))+":00+00:00",
			row.status, "USER_EXPLICIT", "", "", nil,
		)
		require.NoError(t, err)
	}
}

// TestHandleQuerySessions_Agy_StatusFilterMatchesSummaries is AC1+AC2: an
// agy status filter is not rejected with the Claude-shaped error, and the
// returned, non-empty set carries the summaries-derived status.
func TestHandleQuerySessions_Agy_StatusFilterMatchesSummaries(t *testing.T) {
	root := t.TempDir()
	project := t.TempDir()
	resolved, err := filepath.EvalSymlinks(project)
	require.NoError(t, err)
	t.Setenv("META_CC_AGY_ROOT", root)

	// Every measured conversation_summaries.status value maps to "active":
	// CASCADE_RUN_STATUS_IDLE is the one verified value, and it is not an
	// archive marker (docs/reference/agy-history-model.md).
	writeAgySummariesFixture(t, root, resolved, []agySummaryRow{
		{id: "agy-status-one", title: "One", status: "CASCADE_RUN_STATUS_IDLE"},
		{id: "agy-status-two", title: "Two", status: "CASCADE_RUN_STATUS_IDLE"},
	})

	result, err := HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "agy",
		"working_dir": resolved,
		"status":      "active",
	}, nil)
	require.NoError(t, err, `provider="agy" must accept the status filter: agy summaries carry status`)
	require.Len(t, result.Entries, 2, "the status=active filter must return the non-empty agy set")

	for _, raw := range result.Entries {
		entry := raw.(map[string]interface{})
		require.Equal(t, "agy", entry["provider"])
		require.Equal(t, "active", entry["status"],
			"returned status must be the summaries status mapped by the agy provider")
		require.Equal(t, false, entry["archived"],
			"agy documents no archive marker, so archived must stay false")
	}

	// archived=true is the documented empty complement: no agy row carries an
	// archive marker. It must be an empty result, not the old fail-closed error.
	result, err = HandleQuerySessions(nil, "project", map[string]interface{}{
		"provider":    "agy",
		"working_dir": resolved,
		"archived":    true,
	}, nil)
	require.NoError(t, err, "provider=agy must also accept an archived filter")
	require.Empty(t, result.Entries, "no agy row carries an archive marker")
}

// TestHandleQuerySessions_UnsupportedFilterErrorNamesRequestedProvider is
// AC1+AC3's negative arm: a filter a provider truly cannot carry still fails
// closed, but the message is derived from the provider capability matrix — it
// names the requested provider, states that provider's actual limitation, and
// lists the providers that CAN answer the dimension. No caller is described
// with another provider's limitation.
func TestHandleQuerySessions_UnsupportedFilterErrorNamesRequestedProvider(t *testing.T) {
	t.Run("agy", func(t *testing.T) {
		// source_kind is validated against the Codex enum, so an agy caller
		// cannot use it even though the summaries row has a source column.
		_, err := HandleQuerySessions(nil, "project", map[string]interface{}{
			"provider":    "agy",
			"working_dir": t.TempDir(),
			"source_kind": []interface{}{"USER_EXPLICIT"},
		}, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), `provider="agy"`,
			"the error must name agy as the requested provider")
		require.Contains(t, err.Error(), "validated against the Codex vocabulary",
			"agy's source column must not be denied as if it did not exist")
		require.NotContains(t, err.Error(), "Claude",
			"agy must never be described as a Claude session")
	})

	t.Run("claude", func(t *testing.T) {
		// Claude populates none of the session metadata columns. The error
		// must also advertise agy, which does support status/archived
		// (gap-agy-status-filter-misclassifies-provider): the old text claimed
		// only codex/all could answer and so misclassified agy.
		_, err := HandleQuerySessions(nil, "project", map[string]interface{}{
			"provider":    "claude",
			"working_dir": t.TempDir(),
			"status":      "active",
		}, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), `provider="claude"`,
			"the error must name claude as the requested provider")
		require.Contains(t, err.Error(), "Claude sessions record no session status",
			"the reason must be Claude's own limitation")
		require.Contains(t, err.Error(), `provider="agy"`,
			"agy supports status/archived and must be advertised as a supporting provider")
		require.NotContains(t, err.Error(), "don't carry this metadata",
			"the generic no-metadata wording is the misclassification this matrix replaced")
	})

	t.Run("codebuddy status", func(t *testing.T) {
		// CodeBuddy has no summaries database and no status/archive field; the
		// error must say exactly that, not claim CodeBuddy carries no session
		// metadata (it derives cwd/title/model/tokens from the transcript).
		_, err := HandleQuerySessions(nil, "project", map[string]interface{}{
			"provider":    "codebuddy",
			"working_dir": t.TempDir(),
			"status":      "active",
		}, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), `provider="codebuddy"`)
		require.Contains(t, err.Error(), "CodeBuddy transcripts record no session status field")
		require.Contains(t, err.Error(), `provider="codex"`)
		require.Contains(t, err.Error(), `provider="agy"`)
		require.NotContains(t, err.Error(), "don't carry this metadata")
	})

	t.Run("codebuddy archived", func(t *testing.T) {
		_, err := HandleQuerySessions(nil, "project", map[string]interface{}{
			"provider":    "codebuddy",
			"working_dir": t.TempDir(),
			"archived":    true,
		}, nil)
		require.Error(t, err)
		require.Contains(t, err.Error(), `provider="codebuddy"`)
		require.Contains(t, err.Error(), "CodeBuddy transcripts record no archive field")
	})
}
