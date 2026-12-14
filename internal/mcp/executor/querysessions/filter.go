package querysessions

import (
	"fmt"
	"strings"
	"time"

	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	codexprovider "github.com/yaleh/meta-cc/internal/provider/codex"
	"github.com/yaleh/meta-cc/internal/provider/selection"
)

// unsupportedFilterArgsInOrder fixes the order in which a request carrying
// more than one unsupported dimension reports its first offence, so the error
// is deterministic (map iteration is not).
var unsupportedFilterArgsInOrder = []string{
	"source_kind", "model_provider", "parent_thread_id", "archived", "status", "ancestors_of",
}

// filterSupportMatrix is the query_sessions capability matrix: for every
// argument a provider cannot satisfy it records that provider's specific
// reason (presence in the row = unsupported). A provider absent from an
// argument's row supports it. Keeping the reason per (argument, provider) is
// what stops one provider's limitation from being reported as another's — the
// defect that told agy callers "Claude sessions don't carry this metadata"
// (gap-agy-status-filter-misclassifies-provider) and would have told CodeBuddy
// callers the same thing instead of saying that CodeBuddy records no
// status/archive field at all (CODEBUDDY-006).
var filterSupportMatrix = map[string]map[conversation.ProviderID]string{
	"source_kind": {
		conversation.ProviderClaude:    "Claude sessions record no source kind",
		conversation.ProviderAgy:       "agy records a source value, but source_kind is validated against the Codex vocabulary",
		conversation.ProviderCodebuddy: "CodeBuddy transcripts record no source-kind field",
	},
	"model_provider": {
		conversation.ProviderClaude:    "Claude sessions record no model provider",
		conversation.ProviderAgy:       "agy's summaries store documents no model-provider column",
		conversation.ProviderCodebuddy: "CodeBuddy transcripts record no model-provider field",
	},
	"parent_thread_id": {
		conversation.ProviderClaude:    "Claude sessions record no parent thread id",
		conversation.ProviderCodebuddy: "CodeBuddy transcripts record no session lineage (only a rare, unverified forkedFrom)",
	},
	"archived": {
		conversation.ProviderClaude:    "Claude sessions record no archive marker",
		conversation.ProviderCodebuddy: "CodeBuddy transcripts record no archive field",
	},
	"status": {
		conversation.ProviderClaude:    "Claude sessions record no session status",
		conversation.ProviderCodebuddy: "CodeBuddy transcripts record no session status field",
	},
	"ancestors_of": {
		conversation.ProviderAgy:       "ancestors_of traverses the Codex thread lineage only",
		conversation.ProviderClaude:    "ancestors_of traverses the Codex thread lineage only",
		conversation.ProviderCodebuddy: "ancestors_of traverses the Codex thread lineage only",
	},
}

// rejectUnsupportedFilters fails closed when the caller passes a filter the
// requested provider can never satisfy, with a reason and a supporting-provider
// list derived from filterSupportMatrix. An aggregate/unknown provider name
// (e.g. "all") is left to the per-provider arms: the Codex arm can still
// answer the filter, and the others contribute nothing to that dimension.
func rejectUnsupportedFilters(providerName string, args map[string]interface{}) error {
	pid, known := knownProviderID(providerName)
	if !known {
		return nil
	}
	for _, argName := range unsupportedFilterArgsInOrder {
		if _, set := args[argName]; !set {
			continue
		}
		reason, unsupported := filterSupportMatrix[argName][pid]
		if !unsupported {
			continue
		}
		return fmt.Errorf(
			"filter %q is not supported for provider=%q: %s; supported by %s; pass provider explicitly or drop the filter",
			argName, providerName, reason, supportedProviders(argName))
	}
	return nil
}

// knownProviderID maps one provider name from the closed selection set to its
// ProviderID. "all" and invalid names are not single providers, so they report
// known=false and are exempted from the per-provider capability check.
func knownProviderID(name string) (conversation.ProviderID, bool) {
	for _, candidate := range selection.Names() {
		if candidate == name {
			return conversation.ProviderID(name), true
		}
	}
	return "", false
}

// supportedProviders names (in selection order) the providers that can satisfy
// argName.
func supportedProviders(argName string) string {
	row := filterSupportMatrix[argName]
	parts := make([]string, 0, len(selection.Names()))
	for _, name := range selection.Names() {
		if _, unsupported := row[conversation.ProviderID(name)]; unsupported {
			continue
		}
		parts = append(parts, fmt.Sprintf("provider=%q", name))
	}
	if len(parts) == 0 {
		return "no provider"
	}
	return strings.Join(parts, " or ")
}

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
			if !conversation.ContainsFold(codexprovider.KnownSourceKinds, sk) {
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
