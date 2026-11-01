// Package query is the compatibility facade for the query builders. Each
// builder family lives in its own subpackage (context, files, prompts,
// projectstate, signals, stats, resources); this package only re-exports the
// names callers used before the split, so internal/query itself stays a thin
// surface instead of a god package.
package query

import (
	"github.com/yaleh/meta-cc/internal/query/resources"
	"github.com/yaleh/meta-cc/internal/query/signals"
	"github.com/yaleh/meta-cc/internal/types"
)

// SessionLoader is the interface for loading session data.
// See internal/types.SessionLoader for the canonical definition.
type SessionLoader = types.SessionLoader

// Type aliases for backward compatibility with existing callers.
type ToolsQueryOptions = types.ToolsQueryOptions
type UserMessagesQueryOptions = types.UserMessagesQueryOptions
type ContextEntry = types.ContextEntry
type UserMessage = types.UserMessage

// Sentinel errors for consistent error handling by callers.
var (
	ErrSessionLoad    = resources.ErrSessionLoad
	ErrFilterInvalid  = resources.ErrFilterInvalid
	ErrInvalidPattern = resources.ErrInvalidPattern
)

// ErrorSignalFields names, in order, the five fields every projected
// type=errors record exposes. See internal/query/signals for the projection.
var ErrorSignalFields = signals.ErrorSignalFields

// ErrorSignalJoinJQ is the jq program run for the default (projected)
// type=errors path. See internal/query/signals for the full contract.
const ErrorSignalJoinJQ = signals.ErrorSignalJoinJQ

// ProjectErrorSignals projects the paired records produced by
// ErrorSignalJoinJQ into the stable error-signal shape.
func ProjectErrorSignals(entries []interface{}) []interface{} {
	return signals.ProjectErrorSignals(entries)
}

// RunToolsQuery loads tool calls using the provided SessionLoader, applies
// filters, sorting, and pagination according to the provided options.
func RunToolsQuery(loader SessionLoader, opts ToolsQueryOptions) ([]types.ToolCall, error) {
	return resources.RunToolsQuery(loader, opts)
}

// RunUserMessagesQuery extracts user messages from the provided SessionLoader,
// applies pattern filtering, context expansion, sorting, and pagination.
func RunUserMessagesQuery(loader SessionLoader, opts UserMessagesQueryOptions) ([]UserMessage, error) {
	return resources.RunUserMessagesQuery(loader, opts)
}
