package executor

import (
	"context"
	"encoding/json"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/yaleh/meta-cc/internal/locator/session"

	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	"github.com/yaleh/meta-cc/internal/parser"
	"github.com/yaleh/meta-cc/internal/query/turncost"
)

// turncost_handler.go registers query_turn_cost, the read-only per-turn cost
// reading. The projection itself is a pure function in
// internal/query/turncost; this handler is only the transcript-location and
// argument-decoding adapter.
func init() {
	registerHandler("query_turn_cost", func(ctx context.Context, e *ToolExecutor, params map[string]interface{}) (string, error) {
		return handleQueryTurnCost(ctx, params)
	})
}

func handleQueryTurnCost(_ context.Context, params map[string]interface{}) (string, error) {
	providerName := dispatch.ProviderParam(params)
	if providerName != "claude" {
		return "", fmt.Errorf(
			"query_turn_cost supports provider=\"claude\" only: the projection reads Claude transcript entries, "+
				"so a %q request would return rows whose token/time fields were never supplied", providerName)
	}

	sessionID := dispatch.GetStringParam(params, "session_id", "")
	scope := dispatch.GetStringParam(params, "scope", "project")
	workingDir := dispatch.GetStringParam(params, "working_dir", "")

	file, err := resolveTurnCostSessionFile(sessionID, scope, workingDir)
	if err != nil {
		return "", err
	}

	entries, err := parser.NewSessionParser(file).ParseEntries()
	if err != nil {
		return "", fmt.Errorf("failed to parse session transcript %s: %w", file, err)
	}
	if sessionID == "" {
		sessionID = sessionIDFromEntries(file, entries)
	}

	tr, err := dispatch.ParseTimeRangeFromArgs(params)
	if err != nil {
		return "", err
	}

	result := turncost.Project(sessionID, entries, turncost.Options{Since: tr.Since, Until: tr.Until})
	blob, err := json.Marshal(result)
	if err != nil {
		return "", fmt.Errorf("failed to marshal turn cost result: %w", err)
	}
	return string(blob), nil
}

// resolveTurnCostSessionFile locates exactly one session transcript. An exact
// session_id always wins; otherwise scope="session" (the most recently
// modified session for the project) is required. project-wide fan-out is
// rejected because the tool's unit is one session's per-turn reading.
func resolveTurnCostSessionFile(sessionID, scope, workingDir string) (string, error) {
	loc := session.NewSessionLocator()
	if sessionID != "" {
		return loc.FromSessionIDScoped(sessionID, workingDir)
	}
	if scope != "session" {
		return "", fmt.Errorf(
			"query_turn_cost reads one session: pass session_id, or scope=\"session\" for the most recently modified session")
	}
	return loc.FromProjectPath(workingDir)
}

// sessionIDFromEntries recovers the id from the transcript when the caller
// addressed the session by scope rather than by id. Falling back to the file
// name keeps the row's session_id populated even for a transcript whose
// entries omit sessionId.
func sessionIDFromEntries(file string, entries []parser.SessionEntry) string {
	for i := range entries {
		if entries[i].SessionID != "" {
			return entries[i].SessionID
		}
	}
	base := filepath.Base(file)
	return strings.TrimSuffix(base, filepath.Ext(base))
}
