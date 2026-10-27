package querysessions

import (
	"fmt"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	codexprovider "github.com/yaleh/meta-cc/internal/provider/codex"
)

// buildSessionFilterFromArgs parses and validates the query_sessions
// filter arguments into a conversation.SessionFilter, failing closed
// (actionable error, not a silently-ignored/ambiguous filter) on
// unparseable time values or a status/archived contradiction.
func buildSessionFilterFromArgs(args map[string]interface{}) (conversation.SessionFilter, error) {
	filter := conversation.SessionFilter{
		SessionID:        dispatch.GetStringParam(args, "session_id", ""),
		CWD:              dispatch.GetStringParam(args, "cwd", ""),
		Archived:         dispatch.GetBoolPtrParam(args, "archived"),
		SourceKinds:      dispatch.GetStringSliceParam(args, "source_kind"),
		ModelProvider:    dispatch.GetStringParam(args, "model_provider", ""),
		Model:            dispatch.GetStringParam(args, "model", ""),
		Status:           dispatch.GetStringParam(args, "status", ""),
		ParentThreadID:   dispatch.GetStringParam(args, "parent_thread_id", ""),
		TitleContains:    dispatch.GetStringParam(args, "title_contains", ""),
		IncludeSubagents: dispatch.GetBoolParam(args, "include_subagents", true),
	}

	if filter.Status != "" && filter.Status != "active" && filter.Status != "archived" {
		return filter, fmt.Errorf(`invalid status %q: must be "active" or "archived"`, filter.Status)
	}
	if filter.Status != "" && filter.Archived != nil {
		wantArchived := filter.Status == "archived"
		if *filter.Archived != wantArchived {
			return filter, fmt.Errorf("conflicting filters: status=%q implies archived=%v, but archived=%v was also given", filter.Status, wantArchived, *filter.Archived)
		}
	}

	// DIR-032: "archived sessions are discoverable only when requested" —
	// prior to this, an omitted archived/status filter meant "no
	// constraint" (both active and archived sessions returned), which is
	// the opposite of the Contract. Neither dimension explicitly set now
	// defaults to active-only; pass archived=true or status="archived" to
	// see archived sessions (either alone or via provider="all"/"codex").
	if filter.Archived == nil && filter.Status == "" {
		defaultArchived := false
		filter.Archived = &defaultArchived
	}

	if len(filter.SourceKinds) > 0 {
		for _, sk := range filter.SourceKinds {
			if !containsFoldSlice(codexprovider.KnownSourceKinds, sk) {
				return filter, fmt.Errorf("invalid source_kind %q: must be one of %s", sk, strings.Join(codexprovider.KnownSourceKinds, ", "))
			}
		}
	}

	var err error
	if filter.CreatedSince, err = parseOptionalRFC3339(args, "created_since"); err != nil {
		return filter, err
	}
	if filter.CreatedUntil, err = parseOptionalRFC3339(args, "created_until"); err != nil {
		return filter, err
	}
	if filter.UpdatedSince, err = parseOptionalRFC3339(args, "updated_since"); err != nil {
		return filter, err
	}
	if filter.UpdatedUntil, err = parseOptionalRFC3339(args, "updated_until"); err != nil {
		return filter, err
	}

	return filter, nil
}

func parseOptionalRFC3339(args map[string]interface{}, key string) (*time.Time, error) {
	raw := dispatch.GetStringParam(args, key, "")
	if raw == "" {
		return nil, nil
	}
	t, err := time.Parse(time.RFC3339, raw)
	if err != nil {
		return nil, fmt.Errorf("invalid %s value %q: must be RFC3339 (e.g. 2026-03-07T00:00:00Z)", key, raw)
	}
	return &t, nil
}

func containsFoldSlice(list []string, v string) bool {
	for _, item := range list {
		if strings.EqualFold(item, v) {
			return true
		}
	}
	return false
}
