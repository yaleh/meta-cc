package engine

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/itchyny/gojq"

	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/parser"
	querycommon "github.com/yaleh/meta-cc/internal/query/common"
	"github.com/yaleh/meta-cc/internal/session"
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
	var result QueryResult

	for _, file := range files {
		select {
		case <-ctx.Done():
			return result
		default:
		}

		fileResults, err := e.ProcessFile(ctx, file, code)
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

// StreamFilesWithTimeRange is like StreamFiles but applies TimeRange filtering before jq execution.
func (e *QueryExecutor) StreamFilesWithTimeRange(ctx context.Context, files []string, code *gojq.Code, limit int, tr ParsedTimeRange) QueryResult {
	var result QueryResult

	for _, file := range files {
		select {
		case <-ctx.Done():
			return result
		default:
		}

		fileResults, err := e.ProcessFileWithTimeRange(ctx, file, code, tr)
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
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filepath, err)
	}
	defer file.Close()

	var results []interface{}
	r := bufio.NewReader(file)
	normalizer := session.NewNormalizer()

	for {
		select {
		case <-ctx.Done():
			return results, nil
		default:
		}

		rawLine, _, readErr := parser.ReadLineFiltered(r, parser.StrategyDefault)
		trimmed := bytes.TrimSpace(rawLine)
		if len(trimmed) == 0 {
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return results, fmt.Errorf("error reading file %s: %w", filepath, readErr)
			}
			continue
		}

		var rawEntry map[string]interface{}
		if err := json.Unmarshal(trimmed, &rawEntry); err != nil {
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return results, fmt.Errorf("error reading file %s: %w", filepath, readErr)
			}
			continue
		}

		for _, entry := range normalizer.NormalizeRecord(rawEntry) {
			iter := code.Run(entry)
			for {
				value, ok := iter.Next()
				if !ok {
					break
				}
				if err, ok := value.(error); ok {
					_ = err
					continue
				}
				results = append(results, value)
			}
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return results, fmt.Errorf("error reading file %s: %w", filepath, readErr)
		}
	}

	return results, nil
}

// ProcessFileWithTimeRange is like ProcessFile but filters by timestamp.
func (e *QueryExecutor) ProcessFileWithTimeRange(ctx context.Context, filepath string, code *gojq.Code, tr ParsedTimeRange) ([]interface{}, error) {
	file, err := os.Open(filepath)
	if err != nil {
		return nil, fmt.Errorf("failed to open file %s: %w", filepath, err)
	}
	defer file.Close()

	var results []interface{}
	r := bufio.NewReader(file)
	normalizer := session.NewNormalizer()

	for {
		select {
		case <-ctx.Done():
			return results, nil
		default:
		}

		rawLine, _, readErr := parser.ReadLineFiltered(r, parser.StrategyDefault)
		trimmed := bytes.TrimSpace(rawLine)
		if len(trimmed) == 0 {
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return results, fmt.Errorf("error reading file %s: %w", filepath, readErr)
			}
			continue
		}

		var rawEntry map[string]interface{}
		if err := json.Unmarshal(trimmed, &rawEntry); err != nil {
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				return results, fmt.Errorf("error reading file %s: %w", filepath, readErr)
			}
			continue
		}

		for _, entry := range normalizer.NormalizeRecord(rawEntry) {
			if tr.Since != nil || tr.Until != nil {
				if ts, ok := entry["timestamp"].(string); ok {
					if t, err := time.Parse(time.RFC3339, ts); err == nil {
						if tr.Since != nil && t.Before(*tr.Since) {
							continue
						}
						if tr.Until != nil && !t.Before(*tr.Until) {
							continue
						}
					}
				}
			}

			iter := code.Run(entry)
			for {
				value, ok := iter.Next()
				if !ok {
					break
				}
				if err, ok := value.(error); ok {
					_ = err
					continue
				}
				results = append(results, value)
			}
		}

		if readErr == io.EOF {
			break
		}
		if readErr != nil {
			return results, fmt.Errorf("error reading file %s: %w", filepath, readErr)
		}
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
	expr := e.BuildExpression(filter, transform)
	code, err := e.CompileExpression(expr)
	if err != nil {
		return QueryResult{}, err
	}
	result := e.StreamFiles(ctx, files, code, limit)
	if transform != "" && querycommon.AllNullOrEmpty(result.Entries) {
		result.Warnings = append(result.Warnings, transformAllNullWarning)
	}
	return result, nil
}

// RunQueryWithTimeRange is like RunQuery but applies time range filtering before jq execution.
func (e *QueryExecutor) RunQueryWithTimeRange(ctx context.Context, files []string, filter, transform string, limit int, tr ParsedTimeRange) (QueryResult, error) {
	expr := e.BuildExpression(filter, transform)
	code, err := e.CompileExpression(expr)
	if err != nil {
		return QueryResult{}, err
	}
	result := e.StreamFilesWithTimeRange(ctx, files, code, limit, tr)
	if transform != "" && querycommon.AllNullOrEmpty(result.Entries) {
		result.Warnings = append(result.Warnings, transformAllNullWarning)
	}
	return result, nil
}

// GetQueryFiles returns the resolved list of JSONL file paths for the given scope
// and includeSubagents flag.
//
//   - scope=session, includeSubagents=false → [<current_session>.jsonl]
//   - scope=session, includeSubagents=true  → [<current_session>.jsonl] + <uuid>/subagents/*.jsonl
//   - scope=project, includeSubagents=false → all top-level *.jsonl (existing GetJSONLFiles behaviour)
//   - scope=project, includeSubagents=true  → top-level + all */subagents/*.jsonl
//
// Subagent scanning is fixed at two levels deep (<projectDir>/<uuid>/subagents/) to avoid
// picking up tool-results/ or other subdirectories. That rule has exactly one
// implementation — locator.SubagentTranscripts / locator.SubagentTranscriptsUnder
// — which this function and the Claude provider's session listing both call, so
// the query corpus and the listed corpus cannot drift apart
// (gap-claude-listsessions-misses-subagents).
func GetQueryFiles(scope, workingDir string, includeSubagents bool) ([]string, error) {
	projectPath := workingDir
	if projectPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "."
		}
		projectPath = cwd
	}

	loc := locator.NewSessionLocator()

	if scope == "session" {
		sessionFile, err := loc.FromProjectPath(projectPath)
		if err != nil {
			return nil, fmt.Errorf("failed to locate current session: %w", err)
		}
		return SessionQueryFiles(sessionFile, includeSubagents), nil
	}

	// project scope
	baseDir, err := GetQueryBaseDir(scope, projectPath)
	if err != nil {
		return nil, err
	}

	topLevel, err := GetJSONLFiles(baseDir)
	if err != nil {
		return nil, err
	}

	if !includeSubagents {
		return topLevel, nil
	}

	all := make([]string, len(topLevel))
	copy(all, topLevel)

	// An enumeration failure is propagated, not swallowed into an empty
	// slice: "the subagents tree could not be read" and "there are no
	// subagent transcripts" must not be the same answer
	// (gap-workflow-subagent-transcripts-unenumerated-and-unrecognized).
	subagents, err := locator.SubagentTranscriptsUnder(baseDir)
	if err != nil {
		return nil, err
	}
	return append(all, subagents...), nil
}

// SessionQueryFiles returns the .jsonl files making up ONE session's query
// corpus, given the already-resolved path to its parent transcript
// (<projectDir>/<uuid>.jsonl, as returned by the locator):
//
//   - includeSubagents=false → [<projectDir>/<uuid>.jsonl]
//   - includeSubagents=true  → that file + the session's subagent transcripts
//     (both <uuid>/subagents/*.jsonl and the workflow agents under
//     <uuid>/subagents/workflows/<run>/agent-*.jsonl, via
//     locator.SubagentTranscripts)
//
// It is the single derivation of "a session's subagent transcripts" for
// callers that address a session by an already-resolved parent file rather
// than by scope. GetQueryFiles' scope="session" branch and the DIR-030
// exact-session_id fast path (executor.ExecuteQueryForSession) both call it, so
// the corpus those two paths search cannot drift apart
// (gap-include-subagents-dropped-on-session-id-path).
//
// Unlike GetQueryFiles' project-scope path, this one keeps a []string
// signature: the parent transcript it returns first is always searchable, so
// an enumeration failure degrades the corpus instead of making the query
// meaningless, and widening the signature would change the ABI of the DIR-030
// fast path for a case that is not fatal. The failure itself is not swallowed
// at the primitive — locator.SubagentTranscripts reports it — and the
// project-scope path, which has no always-present file, propagates it.
func SessionQueryFiles(sessionFile string, includeSubagents bool) []string {
	files := []string{sessionFile}
	if !includeSubagents {
		return files
	}
	// Derive the subagents directory: <projectDir>/<uuid>/subagents/ from
	// sessionFile <projectDir>/<uuid>.jsonl.
	sessionDir := filepath.Dir(sessionFile)
	uuid := strings.TrimSuffix(filepath.Base(sessionFile), ".jsonl")
	subagentDir := filepath.Join(sessionDir, uuid, locator.SubagentDirName)
	subagents, _ := locator.SubagentTranscripts(subagentDir)
	return append(files, subagents...)
}

// GetQueryBaseDir returns the base directory for the given scope.
func GetQueryBaseDir(scope, workingDir string) (string, error) {
	projectPath := workingDir
	if projectPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "."
		}
		projectPath = cwd
	}

	loc := locator.NewSessionLocator()

	if scope == "session" {
		sessionFile, err := loc.FromProjectPath(projectPath)
		if err != nil {
			return "", fmt.Errorf("failed to locate current session: %w", err)
		}
		return filepath.Dir(sessionFile), nil
	}

	sessionFiles, err := loc.AllSessionsFromProject(projectPath)
	if err != nil {
		return "", fmt.Errorf("failed to locate project sessions: %w", err)
	}

	if len(sessionFiles) == 0 {
		return "", fmt.Errorf("no sessions found for project: %s", projectPath)
	}

	return filepath.Dir(sessionFiles[0]), nil
}

// GetJSONLFiles returns all .jsonl files in a directory sorted by modification time (newest first).
func GetJSONLFiles(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("failed to read directory: %w", err)
	}

	type fileInfo struct {
		path    string
		modTime int64
	}
	var fileInfos []fileInfo

	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		if filepath.Ext(entry.Name()) == ".jsonl" {
			fullPath := filepath.Join(dir, entry.Name())
			info, err := entry.Info()
			if err != nil {
				continue
			}
			fileInfos = append(fileInfos, fileInfo{path: fullPath, modTime: info.ModTime().Unix()})
		}
	}

	sort.Slice(fileInfos, func(i, j int) bool {
		return fileInfos[i].modTime > fileInfos[j].modTime
	})

	var files []string
	for _, fi := range fileInfos {
		files = append(files, fi.path)
	}
	return files, nil
}

// LoadTurnsForSession reads all JSONL files in baseDir and returns entries for sessionID.
func LoadTurnsForSession(baseDir, sessionID string) ([]interface{}, error) {
	files, err := GetJSONLFiles(baseDir)
	if err != nil {
		return nil, err
	}

	for _, file := range files {
		var turns []interface{}

		f, err := os.Open(file)
		if err != nil {
			continue
		}

		r := bufio.NewReader(f)
		normalizer := session.NewNormalizer()
		for {
			line, skipped, readErr := parser.ReadLineFiltered(r, parser.StrategyDefault)
			if skipped {
				if readErr == io.EOF {
					break
				}
				continue
			}
			if len(line) > 0 {
				lineStr := string(line)
				if len(lineStr) > 0 && lineStr[len(lineStr)-1] == '\n' {
					lineStr = lineStr[:len(lineStr)-1]
				}
				if lineStr != "" {
					var obj map[string]interface{}
					if err := json.Unmarshal([]byte(lineStr), &obj); err == nil {
						for _, normalized := range normalizer.NormalizeRecord(obj) {
							sid, _ := normalized["sessionId"].(string)
							if sid == sessionID {
								turns = append(turns, normalized)
							}
						}
					}
				}
			}
			if readErr == io.EOF {
				break
			}
			if readErr != nil {
				break
			}
		}
		f.Close()

		if len(turns) > 0 {
			return turns, nil
		}
	}

	return nil, nil
}
