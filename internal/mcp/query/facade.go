// Package query is the stable facade over the query executor engine and the
// MCP Stage-1/Stage-2 tool handlers. The implementation was split into
// focused sub-packages (gap-routine-architecture-analysis-coupling-hub-
// internal-mcp-query):
//
//   - query/engine: gojq expression compilation and JSONL streaming/processing
//   - query/corpus: query-corpus file resolution (scope paths, JSONL
//     enumeration, per-session turn loading) over internal/locator
//   - query/discovery: Stage-1 data shaping (session directory/metadata,
//     Codex rollout summarization, JSONL schema/template documentation)
//   - query/stage: MCP argument parsing and response shaping for the
//     get_session_directory / inspect_session_files / execute_stage2_query /
//     get_session_metadata tools
//
// This file contains no logic: it re-exports the previous package surface so
// existing callers do not change.
package query

import (
	"github.com/yaleh/meta-cc/internal/mcp/query/discovery"
	"github.com/yaleh/meta-cc/internal/mcp/query/engine"
	"github.com/yaleh/meta-cc/internal/mcp/query/stage"
	"github.com/yaleh/meta-cc/internal/query/corpus"
)

// Engine types.
type (
	// ParsedTimeRange specifies optional lower and upper bounds for timestamp filtering.
	ParsedTimeRange = engine.ParsedTimeRange
	// QueryRequest represents a query request.
	QueryRequest = engine.QueryRequest
	// QueryResponse represents query results.
	QueryResponse = engine.QueryResponse
	// QueryResult represents query results with optional warnings about skipped files.
	QueryResult = engine.QueryResult
	// ExpressionCache provides LRU caching for compiled jq expressions.
	ExpressionCache = engine.ExpressionCache
	// QueryExecutor executes jq queries on JSONL session data with expression caching.
	QueryExecutor = engine.QueryExecutor
	// JQRunner executes jq queries against JSONL session files.
	JQRunner = engine.JQRunner
)

// Discovery types.
type (
	// DirectoryMetadata holds metadata about a session directory.
	DirectoryMetadata = discovery.DirectoryMetadata
)

// Engine functions.
var (
	// ParseTimeRange parses since/until strings (RFC3339) into a ParsedTimeRange.
	ParseTimeRange = engine.ParseTimeRange
	// NewQueryExecutor creates a new query executor.
	NewQueryExecutor = engine.NewQueryExecutor
	// GetQueryFiles returns the resolved list of JSONL file paths for the given scope.
	GetQueryFiles = corpus.GetQueryFiles
	// SessionQueryFiles returns the .jsonl files making up ONE session's query corpus.
	SessionQueryFiles = corpus.SessionQueryFiles
	// GetQueryBaseDir returns the base directory for the given scope.
	GetQueryBaseDir = corpus.GetQueryBaseDir
	// GetJSONLFiles returns all .jsonl files in a directory sorted by modification time.
	GetJSONLFiles = corpus.GetJSONLFiles
	// LoadTurnsForSession reads all JSONL files in baseDir and returns entries for sessionID.
	LoadTurnsForSession = corpus.LoadTurnsForSession
)

// Discovery functions.
var (
	// GetDirectoryForScope returns the Claude session directory path for the given scope.
	GetDirectoryForScope = discovery.GetDirectoryForScope
	// CollectDirectoryMetadata scans a directory and collects metadata about .jsonl files.
	CollectDirectoryMetadata = discovery.CollectDirectoryMetadata
	// CountLines counts the number of lines in a file (approximate record count).
	CountLines = discovery.CountLines
)

// Stage tool handlers.
var (
	// HandleGetSessionDirectory implements get_session_directory tool.
	HandleGetSessionDirectory = stage.HandleGetSessionDirectory
	// HandleInspectSessionFiles implements inspect_session_files tool.
	HandleInspectSessionFiles = stage.HandleInspectSessionFiles
	// HandleExecuteStage2Query implements execute_stage2_query tool.
	HandleExecuteStage2Query = stage.HandleExecuteStage2Query
	// HandleGetSessionMetadata implements get_session_metadata tool.
	HandleGetSessionMetadata = stage.HandleGetSessionMetadata
)
