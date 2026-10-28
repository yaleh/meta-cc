// Package queries owns the convenience query handlers (the query_session_*
// tool family): user messages, conversation flow, tool blocks, and the
// consolidated role switches that delegate to them.
package queries

import (
	"fmt"

	"github.com/yaleh/meta-cc/internal/mcp/executor/dispatch"
	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
)

// userMessagesFilter builds the role=user jq pipeline plus the literal
// candidate selector used by the indexed-content path.
func userMessagesFilter(args map[string]interface{}) (jqFilter, literal string, err error) {
	pattern := dispatch.GetStringParam(args, "pattern", "")
	contains := dispatch.GetStringParam(args, "contains", "")
	contentType := dispatch.GetStringParam(args, "content_type", "string")
	minContentLength := dispatch.GetIntParam(args, "min_content_length", 0)
	maxContentLength := dispatch.GetIntParam(args, "max_content_length", 0)
	excludeSystem := dispatch.GetBoolParam(args, "exclude_system_messages", false)
	excludeCompact := dispatch.GetBoolParam(args, "exclude_compact_summaries", true)

	if contentType != "string" && (minContentLength > 0 || maxContentLength > 0) {
		return "", "", fmt.Errorf("content length filtering (min_content_length/max_content_length) only applies to string content type, not %q", contentType)
	}

	if contentType == "string" {
		jqFilter = `select(.type == "user" and (.message.content | type == "string"))`
	} else {
		jqFilter = `select(.type == "user" and (.message.content | type == "array"))`
	}

	if pattern != "" {
		escapedPattern := dispatch.EscapeJQ(pattern)
		jqFilter = fmt.Sprintf(`%s | select(.message.content | test("%s"))`, jqFilter, escapedPattern)
	}

	// DIR-062: honor the documented cross-role `contains` literal-substring
	// filter for role=user too (previously silently dropped). `| tostring`
	// lets it also match array (tool-result) content when content_type=array.
	if contains != "" {
		jqFilter = jqFilter + " | " + dispatch.ContainsClause(contains, ".message.content // empty")
	}

	if minContentLength > 0 {
		jqFilter = fmt.Sprintf(`%s | select(.message.content | length >= %d)`, jqFilter, minContentLength)
	}
	if maxContentLength > 0 {
		jqFilter = fmt.Sprintf(`%s | select(.message.content | length <= %d)`, jqFilter, maxContentLength)
	}

	if excludeSystem && (contentType == "string" || contentType == "") {
		jqFilter += ` | select(.message.content | (startswith("<local-command-caveat>") or startswith("<command-name>") or startswith("<local-command-stdout>") or startswith("<task-notification>")) | not)`
	}

	if excludeCompact {
		jqFilter += ` | select(.isCompactSummary != true)`
	}

	literal = contains
	if literal == "" {
		literal = dispatch.PlainLiteralPattern(pattern)
	}
	return jqFilter, literal, nil
}

// HandleQueryUserMessages implements query_session_content(role="user").
func HandleQueryUserMessages(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	jqFilter, literal, err := userMessagesFilter(args)
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	return dispatchIndexedQuery(e, scope, args, literal, jqFilter)
}

// conversationFlowFilter builds the role=all jq pipeline plus its literal
// candidate selector.
func conversationFlowFilter(args map[string]interface{}) (jqFilter, literal string) {
	contains := dispatch.GetStringParam(args, "contains", "")
	excludeCompact := dispatch.GetBoolParam(args, "exclude_compact_summaries", true)

	// DIR-053: the conversation flow also includes lifecycle records. A Codex
	// rollout can end in a bare lifecycle event (session_end / turn_aborted /
	// compaction) that forms a turn with NO user/assistant/tool content; before
	// DIR-053 such a turn produced zero normalized records, so a lifecycle-only
	// session looked empty to every MCP tool. providerrecords.Normalize now
	// emits a minimal lifecycle record for such a turn (see lifecycleRecords),
	// carrying a distinguishable type drawn from the ItemKind/TurnStatus
	// vocabulary. Including those types here makes the lifecycle signal
	// observable through query_session_content(role="all") end-to-end, rather
	// than only at the raw parser layer. Records without these types (the
	// ordinary user/assistant flow) are unaffected.
	jqFilter = `select(.type == "user" or .type == "assistant" or .type == "session_end" or .type == "compaction" or .type == "turn_aborted" or .type == "turn_failed" or .type == "turn_completed")`

	// DIR-062: honor the documented cross-role `contains` literal-substring
	// filter for role=all too (previously silently dropped).
	if contains != "" {
		jqFilter += " | " + dispatch.ContainsClause(contains, ".message.content // empty")
	}

	if excludeCompact {
		jqFilter += ` | select(.isCompactSummary != true)`
	}
	return jqFilter, contains
}

// HandleQueryConversationFlow implements query_session_content(role="all").
func HandleQueryConversationFlow(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	jqFilter, literal := conversationFlowFilter(args)
	return dispatchIndexedQuery(e, scope, args, literal, jqFilter)
}

// toolBlocksFilter builds the role=tool jq pipeline plus its literal candidate
// selector.
func toolBlocksFilter(args map[string]interface{}) (jqFilter, literal string, err error) {
	blockType := dispatch.GetStringParam(args, "block_type", "tool_use")
	toolName := dispatch.GetStringParam(args, "tool_name", "")
	contains := dispatch.GetStringParam(args, "contains", "")

	if blockType != "tool_use" && blockType != "tool_result" {
		return "", "", fmt.Errorf("invalid block_type: %s (must be 'tool_use' or 'tool_result')", blockType)
	}

	if blockType == "tool_use" {
		jqFilter = `select(.type == "assistant") | . as $rec | .message.content[] | select(.type == "tool_use")`
		if toolName != "" {
			jqFilter = fmt.Sprintf(`%s | select(.name | test("%s"))`, jqFilter, dispatch.EscapeJQ(toolName))
		}
		// DIR-062: honor the documented cross-role `contains` filter on the
		// block's own text — its name plus its input (an object, matched via
		// its JSON text). Applied BEFORE the outer-context merge so the field
		// refs address the raw block, not the merged record.
		if contains != "" {
			jqFilter += " | " + dispatch.ContainsClause(contains, `(.name // "") + " " + ((.input // {}) | tostring)`)
		}
		jqFilter += ` | {timestamp: $rec.timestamp, sessionId: $rec.sessionId, turn: $rec.turn} + .`
	} else {
		jqFilter = `select(.type == "user" and (.message.content | type == "array")) | . as $rec | .message.content[] | select(.type == "tool_result")`
		// DIR-062: honor `contains` on the tool_result block's content (a
		// string or an array of content blocks, matched via its JSON text).
		if contains != "" {
			jqFilter += " | " + dispatch.ContainsClause(contains, `.content // ""`)
		}
		jqFilter += ` | {timestamp: $rec.timestamp, sessionId: $rec.sessionId, turn: $rec.turn} + .`
	}
	return jqFilter, contains, nil
}

// HandleQueryToolBlocks implements query_session_content(role="tool").
func HandleQueryToolBlocks(e dispatch.Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error) {
	jqFilter, literal, err := toolBlocksFilter(args)
	if err != nil {
		return mcquery.QueryResult{}, err
	}
	return dispatchIndexedQuery(e, scope, args, literal, jqFilter)
}
