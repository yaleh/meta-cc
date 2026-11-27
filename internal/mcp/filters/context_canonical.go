package filters

import (
	"fmt"
	"strconv"
)

// SessionRecordLoader loads the full, ordered record stream for one session ID,
// in the same projection the original query used to produce rawData.
// Implementations are expected to route through the provider/session
// abstraction (e.g. providerrecords.BuildForSession) or, for provider=claude,
// through ClaudeSessionRecordLoader — one loader per provider, never a
// provider-blind directory scan.
type SessionRecordLoader func(sessionID string) ([]interface{}, error)

// recordKey identifies one normalized record within one session. Two identity
// forms are supported, chosen by whichever identity the record actually
// carries:
//
//   - kind "seq":  (session_id, seq), the canonical provider-neutral identity
//     emitted by internal/provider/records.Normalize (DIR-036). Records from
//     provider=codex/all queries use this form.
//   - kind "uuid": (session_id, uuid), Claude's native transcript identity.
//     provider=claude queries scan raw Claude JSONL, whose matched records
//     carry uuid but no seq.
//
// Both forms are looked up in a stream loaded through the same projection as
// the original query, so the same logical history expands to the same logical
// window regardless of the provider argument that produced it.
type recordKey struct {
	sessionID string
	kind      string
	value     string
}

const (
	recordKeyKindSeq  = "seq"
	recordKeyKindUUID = "uuid"
)

// recordSessionID extracts a record's session ID, accepting both the
// camelCase ("sessionId") and snake_case ("session_id") forms used across the
// codebase.
func recordSessionID(obj map[string]interface{}) string {
	if sid, ok := obj["sessionId"].(string); ok && sid != "" {
		return sid
	}
	if sid, ok := obj["session_id"].(string); ok && sid != "" {
		return sid
	}
	return ""
}

// recordSeq extracts a record's canonical "seq" field. jq/gojq processing
// (internal/mcp/executor's runProviderJQ) can hand values back as either Go
// int (untouched passthrough) or float64 (post round-trip), so both are
// accepted. ok is false when no usable seq is present.
func recordSeq(obj map[string]interface{}) (int, bool) {
	switch v := obj["seq"].(type) {
	case int:
		return v, true
	case int64:
		return int(v), true
	case float64:
		return int(v), true
	default:
		return 0, false
	}
}

// recordUUID extracts a record's native Claude transcript uuid, if present.
func recordUUID(obj map[string]interface{}) (string, bool) {
	uuid, ok := obj["uuid"].(string)
	return uuid, ok && uuid != ""
}

// recordKeyFor derives a record's within-session identity. It prefers the
// canonical (session_id, seq) pair and falls back to Claude's native uuid, so
// one window-expansion implementation serves both projections. It returns
// ok=false for records that carry no usable identity (malformed input, or a
// caller jq projection that dropped the identity fields); callers retain those
// records verbatim rather than dropping them.
func recordKeyFor(obj map[string]interface{}) (recordKey, bool) {
	sid := recordSessionID(obj)
	if sid == "" {
		return recordKey{}, false
	}
	if seq, ok := recordSeq(obj); ok {
		return recordKey{sessionID: sid, kind: recordKeyKindSeq, value: strconv.Itoa(seq)}, true
	}
	if uuid, ok := recordUUID(obj); ok {
		return recordKey{sessionID: sid, kind: recordKeyKindUUID, value: uuid}, true
	}
	return recordKey{}, false
}

// ClaudeSessionRecordLoader returns a SessionRecordLoader that reloads one
// Claude session's raw transcript records from baseDir. It is the
// provider=claude counterpart of the providerrecords.BuildForSession-backed
// loader the pipeline uses for codex/all: both feed the same
// ExpandContextTurnsCanonical implementation, and the only difference is the
// projection (raw Claude JSONL vs normalized), which is also the projection
// the original query used.
func ClaudeSessionRecordLoader(baseDir string) SessionRecordLoader {
	return func(sessionID string) ([]interface{}, error) {
		return loadTurnsForSession(baseDir, sessionID)
	}
}

// ExpandContextTurnsCanonical is the single implementation of context-window
// expansion for every provider. It:
//
//  1. Groups rawData's already-matched records by session ID.
//  2. For each distinct session, reloads that session's full record stream via
//     loadSession (routed through the provider/session abstraction by the
//     caller, or through ClaudeSessionRecordLoader for provider=claude).
//  3. Locates each matched record inside that reloaded stream by its
//     (session_id, seq) or (session_id, uuid) identity, expands a bounded
//     +/-N window, merges overlapping windows without duplicates, and marks
//     matches context:false / added context context:true.
//
// Contract (DIR-036): a session that loadSession cannot supply context for
// must never cause its already-matched records to vanish. Those matches are
// retained verbatim (context:false, no added context) and a warning
// describing the failure is returned alongside the data — never a silently
// empty result for a session that had real matches.
//
// Compact summaries are excluded from the reloaded stream (and therefore from
// window counting and output) only when excludeCompactSummaries is true. A
// matched record that is itself excluded is retained verbatim rather than
// dropped, matching the DIR-036 "context_turns never removes matches" rule.
func ExpandContextTurnsCanonical(rawData []interface{}, n int, loadSession SessionRecordLoader, excludeCompactSummaries bool) ([]interface{}, []string, error) {
	if n <= 0 || len(rawData) == 0 {
		return rawData, nil, nil
	}
	result, warnings := expandContextWindow(rawData, n, loadSession, excludeCompactSummaries)
	return result, warnings, nil
}

// markWindow marks the inclusive index range [idx-radius, idx+radius] in
// windowSet, clamped to the valid stream bounds [0, size-1].
//
// It is the single definition of the +/-N context-window clamp. The window
// loop used to be inlined at each expansion site; keeping exactly one
// implementation means a boundary fix (start clamp, end clamp, out-of-range
// index) can never land on one provider path and drift from the other.
// Callers must pass an index located in the reloaded stream; an index that is
// negative or >= size marks nothing rather than clamping a phantom record
// into the window.
func markWindow(windowSet map[int]bool, idx, radius, size int) {
	if size <= 0 || idx < 0 || idx >= size {
		return
	}
	lo := idx - radius
	if lo < 0 {
		lo = 0
	}
	hi := idx + radius
	if hi >= size {
		hi = size - 1
	}
	for i := lo; i <= hi; i++ {
		windowSet[i] = true
	}
}

// expandContextWindow is the provider-neutral window algorithm behind
// ExpandContextTurnsCanonical. Splitting it out keeps the exported surface
// small and makes the algorithm directly testable without an error return
// that can never be non-nil.
func expandContextWindow(rawData []interface{}, n int, loadSession SessionRecordLoader, excludeCompactSummaries bool) ([]interface{}, []string) {
	// 1. Group matched records by session, preserving first-seen session order.
	var sessionOrder []string
	sessionSeen := make(map[string]bool)
	matchedKeys := make(map[recordKey]bool)
	// Records that cannot be matched to any within-session identity at all
	// (malformed input) are retained verbatim rather than dropped.
	var unidentifiable []interface{}

	for _, entry := range rawData {
		obj, ok := entry.(map[string]interface{})
		if !ok {
			unidentifiable = append(unidentifiable, entry)
			continue
		}
		key, ok := recordKeyFor(obj)
		if !ok {
			unidentifiable = append(unidentifiable, entry)
			continue
		}
		if !sessionSeen[key.sessionID] {
			sessionOrder = append(sessionOrder, key.sessionID)
			sessionSeen[key.sessionID] = true
		}
		matchedKeys[key] = true
	}

	var warnings []string
	seenKeys := make(map[recordKey]bool)
	var result []interface{}

	// retainWithoutContext emits a matched record unchanged (plus
	// context:false) when it cannot be anchored in the reloaded window.
	retainWithoutContext := func(obj map[string]interface{}, key recordKey) {
		if seenKeys[key] {
			return
		}
		seenKeys[key] = true
		newObj := make(map[string]interface{}, len(obj)+1)
		for k, v := range obj {
			newObj[k] = v
		}
		newObj["context"] = false
		result = append(result, newObj)
	}

	for _, sid := range sessionOrder {
		turns, err := loadSession(sid)
		if err != nil {
			warnings = append(warnings, fmt.Sprintf(
				"context_turns: failed to load session %q for context expansion, original matches retained without added context: %v",
				sid, err))
			// Retain the original matched records for this session verbatim,
			// stamped context:false, rather than losing them.
			for _, entry := range rawData {
				obj, ok := entry.(map[string]interface{})
				if !ok {
					continue
				}
				key, ok := recordKeyFor(obj)
				if !ok || key.sessionID != sid {
					continue
				}
				retainWithoutContext(obj, key)
			}
			continue
		}

		// Filter compact summaries before building the identity->index map.
		filtered := make([]map[string]interface{}, 0, len(turns))
		for _, t := range turns {
			m, ok := t.(map[string]interface{})
			if !ok {
				continue
			}
			if excludeCompactSummaries {
				if isCompact, _ := m["isCompactSummary"].(bool); isCompact {
					continue
				}
			}
			filtered = append(filtered, m)
		}

		idxOf := make(map[recordKey]int, len(filtered))
		for i, m := range filtered {
			if key, ok := recordKeyFor(m); ok {
				idxOf[key] = i
			}
		}

		windowSet := make(map[int]bool)
		for _, entry := range rawData {
			obj, ok := entry.(map[string]interface{})
			if !ok {
				continue
			}
			key, ok := recordKeyFor(obj)
			if !ok || key.sessionID != sid {
				continue
			}
			idx, exists := idxOf[key]
			if !exists {
				// The matched record's identity isn't present in the reloaded
				// stream (e.g. it was excluded as a compact summary, or the
				// reloaded session no longer contains it). Retain the match
				// itself rather than silently dropping it.
				retainWithoutContext(obj, key)
				continue
			}
			markWindow(windowSet, idx, n, len(filtered))
		}

		for i := 0; i < len(filtered); i++ {
			if !windowSet[i] {
				continue
			}
			m := filtered[i]
			key, ok := recordKeyFor(m)
			if !ok {
				continue
			}
			if seenKeys[key] {
				continue
			}
			seenKeys[key] = true

			newObj := make(map[string]interface{}, len(m)+1)
			for k, v := range m {
				newObj[k] = v
			}
			newObj["context"] = !matchedKeys[key]
			result = append(result, newObj)
		}
	}

	result = append(result, unidentifiable...)

	return result, warnings
}
