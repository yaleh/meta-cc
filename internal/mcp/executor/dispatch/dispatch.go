// Package dispatch holds the small, dependency-light contract shared by the
// executor router and its per-tool-family subpackages (querysessions,
// providerquery, queries, analysistools, sessiontools).
//
// It exists to break the import cycle that a plain split would create: every
// family handler needs to call back into the executor's provider-query
// dispatch, but the executor also has to import the family packages so their
// handlers can be registered. The Dispatcher interface is the seam: families
// depend on this package, the executor implements it.
package dispatch

import (
	"context"

	"github.com/yaleh/meta-cc/internal/analysis"
	mcquery "github.com/yaleh/meta-cc/internal/mcp/query"
)

// QueryResult and ParsedTimeRange aliases let the executor keep its public
// signatures (and its in-package tests) without importing internal/mcp/query
// directly; alias identity means values remain assignable across both.
type QueryResult = mcquery.QueryResult
type ParsedTimeRange = mcquery.ParsedTimeRange

// Dispatcher is the slice of *executor.ToolExecutor that tool-family handlers
// are allowed to use.
type Dispatcher interface {
	// DispatchProviderQuery routes a provider-scoped jq query, preferring the
	// exact-session fast path when sessionID is non-empty.
	DispatchProviderQuery(providerName, scope, jqFilter string, limit int, workingDir, sessionID string, tr mcquery.ParsedTimeRange, includeSubagents bool) (mcquery.QueryResult, error)

	// DispatchIndexedContent is the query_session_content-only indexed-content
	// opt-in (literal candidate selector, then the original jq filter).
	DispatchIndexedContent(providerName, scope, literal, jqFilter string, limit int, workingDir, sessionID string, tr mcquery.ParsedTimeRange, includeSubagents bool) (mcquery.QueryResult, error)

	// AnalysisService returns the analysis service the analysis tool family
	// delegates to.
	AnalysisService() analysis.AnalysisService
}

// SpecialHandler handles one special MCP tool invocation. It returns the string
// output and any error; metrics recording is handled by the caller.
type SpecialHandler func(ctx context.Context, e Dispatcher, params map[string]interface{}) (string, error)

// QueryHandler handles a convenience query tool and returns a QueryResult.
type QueryHandler func(e Dispatcher, scope string, args map[string]interface{}) (mcquery.QueryResult, error)
