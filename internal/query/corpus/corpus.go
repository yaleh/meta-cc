// Package corpus resolves the Claude session corpus — the JSONL transcript files
// that the MCP query tools search — and loads the turns belonging to a session.
//
// It was split out of internal/mcp/query/engine so that the query executor
// (gojq expression compilation, JSONL streaming and time-range filtering) and
// corpus file discovery are separate responsibilities rather than two halves of
// one 469-line file (gap-routine-architecture-analysis-god-package-query-engine-
// corpus-mix). The path resolution deliberately delegates to internal/locator,
// which is the single implementation of the Claude session directory layout, so
// the query corpus and the listed corpus cannot drift apart.
package corpus

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/yaleh/meta-cc/internal/locator/session"
	"github.com/yaleh/meta-cc/internal/locator/transcript"

	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/query/stream"
)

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
// implementation — transcript.SubagentTranscripts / transcript.SubagentTranscriptsUnder
// — which this function and the Claude provider's session listing both call, so
// the query corpus and the listed corpus cannot drift apart
// (gap-claude-listsessions-misses-subagents).
func GetQueryFiles(scope, workingDir string, includeSubagents bool) ([]string, error) {
	projectPath, err := locator.ResolveWorkingDir(workingDir)
	if err != nil {
		return nil, err
	}

	loc := session.NewSessionLocator()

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
	subagents, err := transcript.SubagentTranscriptsUnder(baseDir)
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
//     transcript.SubagentTranscripts)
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
// at the primitive — transcript.SubagentTranscripts reports it — and the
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
	subagentDir := filepath.Join(sessionDir, uuid, transcript.SubagentDirName)
	subagents, _ := transcript.SubagentTranscripts(subagentDir)
	return append(files, subagents...)
}

// GetQueryBaseDir returns the base directory for the given scope.
//
// The implementation lives in locator.SessionDirectoryForScope so this and
// discovery's GetDirectoryForScope cannot drift apart (they were identical
// copies whose empty-corpus error text had already diverged).
func GetQueryBaseDir(scope, workingDir string) (string, error) {
	return locator.SessionDirectoryForScope(scope, workingDir)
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

		// Per-file read failures are skipped (turns collected so far are still
		// returned), matching the pre-delegation behavior. The JSONL →
		// normalized-record loop is the shared stream.Scan implementation.
		_ = stream.Scan(context.Background(), file, stream.Options{Malformed: stream.MalformedSkip}, func(record stream.Record) bool {
			sid, _ := record["sessionId"].(string)
			if sid == sessionID {
				turns = append(turns, record)
			}
			return true
		})

		if len(turns) > 0 {
			return turns, nil
		}
	}

	return nil, nil
}
