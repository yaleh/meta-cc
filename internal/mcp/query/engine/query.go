package engine

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/itchyny/gojq"

	querycommon "github.com/yaleh/meta-cc/internal/query/common"
	"github.com/yaleh/meta-cc/internal/query/stream"
)

// ParsedTimeRange specifies optional lower and upper bounds for timestamp filtering.
type ParsedTimeRange struct {
	Since *time.Time
	Until *time.Time
}

// ParseTimeRange parses since/until strings (RFC3339) into a ParsedTimeRange.
func ParseTimeRange(sinceStr, untilStr string) (ParsedTimeRange, error) {
	var tr ParsedTimeRange
	if sinceStr != "" {
		t, err := time.Parse(time.RFC3339, sinceStr)
		if err != nil {
			return ParsedTimeRange{}, fmt.Errorf("invalid since value %q: must be RFC3339 (e.g. 2026-03-07T00:00:00Z)", sinceStr)
		}
		tr.Since = &t
	}
	if untilStr != "" {
		t, err := time.Parse(time.RFC3339, untilStr)
		if err != nil {
			return ParsedTimeRange{}, fmt.Errorf("invalid until value %q: must be RFC3339 (e.g. 2026-03-09T00:00:00Z)", untilStr)
		}
		tr.Until = &t
	}
	return tr, nil
}

// QueryRequest represents a query request
type QueryRequest struct {
	JQFilter    string
	JQTransform string
	Scope       string
	Limit       int
	SortBy      string
}

// QueryResponse represents query results
type QueryResponse struct {
	Entries []interface{}
}

// QueryResult represents query results with optional warnings about skipped files
type QueryResult struct {
	Entries     []interface{}
	Warnings    []string
	BypassStats bool // skip StatsOnly/StatsFirst processing; used by handlers that inject synthetic diagnostic entries
	// Composition optionally describes what Entries is composed of, for tools
	// whose count is not self-explanatory (currently query_sessions, whose
	// default count includes subagent transcripts). Carried through to the
	// stats_only response by pipeline.InjectComposition; nil for every handler
	// that does not set it, which keeps their output byte-identical.
	Composition map[string]interface{}
}

// ExpressionCache provides LRU caching for compiled jq expressions
type ExpressionCache struct {
	mu      sync.RWMutex
	Entries map[string]interface{} // stores *gojq.Code
	Keys    []string               // LRU tracking
	MaxSize int
}

// Get retrieves a cached expression
func (c *ExpressionCache) Get(expr string) interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return c.Entries[expr]
}

// Put stores a compiled expression in cache with LRU eviction
func (c *ExpressionCache) Put(expr string, code interface{}) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.Entries[expr]; exists {
		c.removeKey(expr)
		c.Keys = append(c.Keys, expr)
		c.Entries[expr] = code
		return
	}

	if len(c.Entries) >= c.MaxSize {
		oldest := c.Keys[0]
		delete(c.Entries, oldest)
		c.Keys = c.Keys[1:]
	}

	c.Entries[expr] = code
	c.Keys = append(c.Keys, expr)
}

func (c *ExpressionCache) removeKey(key string) {
	for i, k := range c.Keys {
		if k == key {
			c.Keys = append(c.Keys[:i], c.Keys[i+1:]...)
			return
		}
	}
}

// QueryExecutor executes jq queries on JSONL session data with expression caching
type QueryExecutor struct {
	baseDir string
	Cache   *ExpressionCache
}

// NewQueryExecutor creates a new query executor
func NewQueryExecutor(baseDir string) *QueryExecutor {
	return &QueryExecutor{
		baseDir: baseDir,
		Cache: &ExpressionCache{
			Entries: make(map[string]interface{}),
			Keys:    []string{},
			MaxSize: 100,
		},
	}
}

// BuildExpression combines filter and transform into a single jq expression
func (e *QueryExecutor) BuildExpression(filter, transform string) string {
	if filter == "" {
		filter = "."
	}
	if transform != "" {
		return fmt.Sprintf("%s | %s", filter, transform)
	}
	return filter
}

// CompileExpression compiles a jq expression with caching
func (e *QueryExecutor) CompileExpression(expr string) (*gojq.Code, error) {
	if expr == "" {
		expr = "."
	}

	if cached := e.Cache.Get(expr); cached != nil {
		if code, ok := cached.(*gojq.Code); ok {
			return code, nil
		}
	}

	query, err := gojq.Parse(expr)
	if err != nil {
		return nil, fmt.Errorf("invalid jq expression '%s': %w", expr, err)
	}

	code, err := gojq.Compile(query)
	if err != nil {
		return nil, fmt.Errorf("failed to compile jq expression '%s': %w", expr, err)
	}

	e.Cache.Put(expr, code)
	return code, nil
}

// StreamFiles processes multiple JSONL files with streaming
func (e *QueryExecutor) StreamFiles(ctx context.Context, files []string, code *gojq.Code, limit int) QueryResult {
	return e.streamFiles(ctx, files, code, limit, nil)
}

// StreamFilesWithTimeRange is like StreamFiles but applies TimeRange filtering before jq execution.
func (e *QueryExecutor) StreamFilesWithTimeRange(ctx context.Context, files []string, code *gojq.Code, limit int, tr ParsedTimeRange) QueryResult {
	return e.streamFiles(ctx, files, code, limit, &tr)
}

// streamFiles is the shared implementation behind StreamFiles and
// StreamFilesWithTimeRange. A nil tr disables timestamp filtering.
func (e *QueryExecutor) streamFiles(ctx context.Context, files []string, code *gojq.Code, limit int, tr *ParsedTimeRange) QueryResult {
	var result QueryResult

	for _, file := range files {
		select {
		case <-ctx.Done():
			return result
		default:
		}

		fileResults, err := e.processFile(ctx, file, code, tr)
		if err != nil {
			slog.Warn("skipping file due to read error", "file", file, "error", err)
			result.Warnings = append(result.Warnings, fmt.Sprintf("skipped %s: %s", file, err.Error()))
			continue
		}

		result.Entries = append(result.Entries, fileResults...)

		if limit > 0 && len(result.Entries) >= limit {
			result.Entries = result.Entries[:limit]
			return result
		}
	}

	return result
}

// ProcessFile processes a single JSONL file
func (e *QueryExecutor) ProcessFile(ctx context.Context, filepath string, code *gojq.Code) ([]interface{}, error) {
	return e.processFile(ctx, filepath, code, nil)
}

// ProcessFileWithTimeRange is like ProcessFile but filters by timestamp.
func (e *QueryExecutor) ProcessFileWithTimeRange(ctx context.Context, filepath string, code *gojq.Code, tr ParsedTimeRange) ([]interface{}, error) {
	return e.processFile(ctx, filepath, code, &tr)
}

// processFile is the shared implementation behind ProcessFile and
// ProcessFileWithTimeRange. A nil tr disables timestamp filtering.
func (e *QueryExecutor) processFile(ctx context.Context, filepath string, code *gojq.Code, tr *ParsedTimeRange) ([]interface{}, error) {
	var results []interface{}

	// The JSONL→normalized-record stream and the gojq run/next loop are the
	// shared implementations in internal/query/stream; this engine keeps only
	// its per-record time-range filter and query-runner semantics.
	err := stream.Scan(ctx, filepath, stream.Options{Malformed: stream.MalformedSkip}, func(entry stream.Record) bool {
		if tr != nil && (tr.Since != nil || tr.Until != nil) {
			if ts, ok := entry["timestamp"].(string); ok {
				if t, parseErr := time.Parse(time.RFC3339, ts); parseErr == nil {
					if tr.Since != nil && t.Before(*tr.Since) {
						return true
					}
					if tr.Until != nil && !t.Before(*tr.Until) {
						return true
					}
				}
			}
		}

		results, _, _ = stream.Drain(code.Run(entry), results, 0, nil)
		return true
	})
	// A cancelled context stops the scan but is not a read failure: the caller
	// keeps the partial results collected so far.
	if err != nil && !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
		return nil, err
	}
	return results, nil
}

// JQRunner executes jq queries against JSONL session files.
type JQRunner interface {
	RunQuery(ctx context.Context, files []string, filter, transform string, limit int) (QueryResult, error)
	RunQueryWithTimeRange(ctx context.Context, files []string, filter, transform string, limit int, tr ParsedTimeRange) (QueryResult, error)
}

// Ensure QueryExecutor implements JQRunner at compile time.
var _ JQRunner = (*QueryExecutor)(nil)

const transformAllNullWarning = "transform produced all-null fields: check your field paths (e.g. .timestamp not .Timestamp). Use inspect_session_files(include_samples=true) to see actual field names."

// RunQuery executes a jq query against the given JSONL files.
func (e *QueryExecutor) RunQuery(ctx context.Context, files []string, filter, transform string, limit int) (QueryResult, error) {
	return e.runQueryCore(ctx, files, filter, transform, limit, nil)
}

// RunQueryWithTimeRange is like RunQuery but applies time range filtering before jq execution.
func (e *QueryExecutor) RunQueryWithTimeRange(ctx context.Context, files []string, filter, transform string, limit int, tr ParsedTimeRange) (QueryResult, error) {
	return e.runQueryCore(ctx, files, filter, transform, limit, &tr)
}

// runQueryCore is the shared implementation behind RunQuery and
// RunQueryWithTimeRange: build+compile the jq expression, stream the files,
// and append the all-null transform warning. A nil tr disables timestamp
// filtering.
func (e *QueryExecutor) runQueryCore(ctx context.Context, files []string, filter, transform string, limit int, tr *ParsedTimeRange) (QueryResult, error) {
	expr := e.BuildExpression(filter, transform)
	code, err := e.CompileExpression(expr)
	if err != nil {
		return QueryResult{}, err
	}
	result := e.streamFiles(ctx, files, code, limit, tr)
	if transform != "" && querycommon.AllNullOrEmpty(result.Entries) {
		result.Warnings = append(result.Warnings, transformAllNullWarning)
	}
	return result, nil
}
