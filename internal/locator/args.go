package locator

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// SubagentDirName is the directory Claude Code writes a session's subagent
// transcripts into: <projectDir>/<session-uuid>/subagents/. It is named here
// rather than spelled out at each call site because "is this file a subagent
// transcript?" (IsSubagentTranscript), "what is this transcript's id?"
// (SubagentIDFromPath) and "where do a project's subagents live?"
// (SubagentTranscriptsUnder) must all agree on the spelling — the
// gap-claude-listsessions-misses-subagents defect was exactly a disagreement
// about what the corpus is.
const SubagentDirName = "subagents"

// workflowDirName is the second place Claude Code files subagent transcripts,
// one level deeper than the first:
//
//	<projectDir>/<session-uuid>/subagents/workflows/<run>/agent-<agentId>.jsonl
//
// A workflow run directory additionally holds agent-<agentId>.meta.json
// (metadata) and journal.jsonl (a per-agent result INDEX), neither of which is
// an agent transcript — see isWorkflowAgentTranscriptName.
//
// It is named here, beside SubagentDirName, for the same reason: the layouts
// are two spellings of one object, so the enumerator and the predicates must
// read them from one place. Leaving this layout out of the triple was
// gap-workflow-subagent-transcripts-unenumerated-and-unrecognized: the whole
// workflows/ subtree was invisible to every content query.
const workflowDirName = "workflows"

// The recognised places a subagent transcript may sit, expressed as its depth
// below the project-hash directory's session directory. subagentTranscriptDepth
// answers with one of these (or notSubagentTranscript), and every consumer —
// the enumerator, the predicate, SubagentIDFromPath, projectHashDirName and
// SubagentParentSessionDir — derives its answer from that one function, so the
// layouts cannot drift apart the way they did before this fix.
const (
	notSubagentTranscript = 0
	// <projectDir>/<session-uuid>/subagents/agent-<agentId>.jsonl
	directSubagentDepth = 1
	// <projectDir>/<session-uuid>/subagents/workflows/<run>/agent-<agentId>.jsonl
	workflowSubagentDepth = 2
)

// subagentTranscriptDepth reports which recognised subagent layout path
// matches, or notSubagentTranscript.
//
// Both layouts are filename-checked so the predicate accepts exactly what the
// enumerator returns — a predicate that says "yes" about a file the enumerator
// skipped is the same disagreement, read backwards.
//
// The direct layout keeps its original, looser rule (any *.jsonl directly
// inside subagents/, no agent- prefix required) so this change cannot
// reclassify a file that was already in the corpus; the extension test is what
// excludes agent-<agentId>.meta.json, which sits beside the transcripts there
// on a real host. The workflow layout is additionally strict about the agent-
// prefix because journal.jsonl — itself a .jsonl — shares that directory;
// excluding it by prefix rather than by extension is the only thing that keeps
// a per-agent result index from being counted as an agent transcript.
func subagentTranscriptDepth(path string) int {
	dir := filepath.Dir(path)
	if filepath.Base(dir) == SubagentDirName {
		if filepath.Ext(filepath.Base(path)) != ".jsonl" {
			return notSubagentTranscript
		}
		return directSubagentDepth
	}

	workflowsDir := filepath.Dir(dir)
	if filepath.Base(workflowsDir) != workflowDirName {
		return notSubagentTranscript
	}
	if filepath.Base(filepath.Dir(workflowsDir)) != SubagentDirName {
		return notSubagentTranscript
	}
	if !isWorkflowAgentTranscriptName(filepath.Base(path)) {
		return notSubagentTranscript
	}
	return workflowSubagentDepth
}

// isWorkflowAgentTranscriptName reports whether name is an agent transcript at
// the workflows depth. Claude Code names those agent-<agentId>.jsonl; their
// siblings in the same run directory are agent-<agentId>.meta.json (metadata,
// excluded by extension) and journal.jsonl (a per-agent result index, excluded
// by the prefix). Matching the prefix — rather than ".jsonl" — is what keeps
// journal.jsonl out of the transcript set.
func isWorkflowAgentTranscriptName(name string) bool {
	if filepath.Ext(name) != ".jsonl" {
		return false
	}
	return strings.HasPrefix(name, "agent-") && len(name) > len("agent-")+len(".jsonl")
}

// upN returns path's n-th ancestor (upN(p, 0) == p), stopping at the
// filesystem root so a path that is shorter than n levels cannot walk off the
// end into an empty string.
func upN(path string, n int) string {
	for i := 0; i < n; i++ {
		parent := filepath.Dir(path)
		if parent == path {
			return path
		}
		path = parent
	}
	return path
}

// FromSessionID 通过会话 ID 查找会话文件
// 遍历支持的 transcript roots，查找匹配的 {session-id}.jsonl
// 如果找到多个（跨项目同名会话），返回最新的
//
// A subagent transcript is addressed by its AGENT id, which Claude Code
// encodes in the filename (agent-<agentId>.jsonl) rather than in the file's
// sessionId field — that field carries the PARENT session's uuid, so looking
// up an id the listing just produced would miss without the second search
// below. It reuses SubagentTranscriptsUnder/SubagentIDFromPath, the same pair
// the listing uses, so "which files are subagent transcripts, and what ids do
// they answer to" has exactly one definition.
func (l *SessionLocator) FromSessionID(sessionID string) (string, error) {
	var candidates []string
	sessionFilename := sessionID + ".jsonl"
	var checked []string

	for _, root := range l.TranscriptRoots() {
		checked = append(checked, formatRoot(root))
		if _, err := os.Stat(root.Path); os.IsNotExist(err) {
			continue
		}

		if root.ProjectHashed {
			projectDirs, err := os.ReadDir(root.Path)
			if err != nil {
				continue
			}
			for _, projectDir := range projectDirs {
				if !projectDir.IsDir() {
					continue
				}

				projectDirPath := filepath.Join(root.Path, projectDir.Name())
				sessionPath := filepath.Join(projectDirPath, sessionFilename)
				if _, err := os.Stat(sessionPath); err == nil {
					candidates = append(candidates, sessionPath)
				}

				// A search treats an unreadable subagents tree as "not here"
				// rather than as a failure: this loop is looking for one id
				// across every transcript root on disk, and the error it
				// returns already names the roots it checked. Callers that
				// need the enumeration failure itself get it from
				// SubagentTranscriptsUnder, which reports it rather than
				// collapsing it into an empty result.
				subagentFiles, err := SubagentTranscriptsUnder(projectDirPath)
				if err != nil {
					continue
				}
				for _, subagentFile := range subagentFiles {
					if SubagentIDFromPath(subagentFile) == sessionID {
						candidates = append(candidates, subagentFile)
					}
				}
			}
			continue
		}

		sessionPath := filepath.Join(root.Path, sessionFilename)
		if _, err := os.Stat(sessionPath); err == nil {
			candidates = append(candidates, sessionPath)
			continue
		}

		matches, err := findSessionFilesRecursive(root.Path, sessionFilename)
		if err == nil {
			candidates = append(candidates, matches...)
		}
	}

	if len(candidates) == 0 {
		return "", fmt.Errorf("session file not found for ID %q; checked transcript roots: %s",
			sessionID, strings.Join(checked, ", "))
	}

	// 如果找到多个，返回最新的
	return findNewestFile(candidates)
}

// FromSessionIDScoped resolves sessionID to a file path exactly like
// FromSessionID, but additionally enforces the caller's working_dir/cwd
// boundary before returning it.
//
// FromSessionID (above) is a GLOBAL search: it walks every project-hash
// directory on disk looking for a matching {session_id}.jsonl and returns
// whatever it finds, without ever comparing the result against the
// caller's working directory. Used directly, that shape is a cross-project
// leak: any caller who learns a session_id can read that session's content
// regardless of which project it claims to be scoped to.
//
// This exact defect was independently introduced and independently caught
// three separate times in this repo's history — internal/mcp/executor's
// ExecuteQueryForSession (DIR-030), internal/provider/claude's
// findSessionFile (found during the DIR-032 build), and
// internal/analysis/service.go's loadData (found by a DIR-032 adversarial
// audit AFTER the bug class was believed closed). Each fix hand-wrote the
// same boundary comparison: resolve workingDir to the project-hash
// directory name Claude Code itself uses (PathToHash) and reject the match
// if the resolved session file does not live under it. DIR-033
// crystallizes that one comparison here so no future caller has to
// remember to reimplement it — FromSessionID itself stays unscoped and is
// only ever called from within this package; every external caller must
// go through FromSessionIDScoped instead.
//
// An empty workingDir is a no-op (matches the pre-existing per-callsite
// behavior of skipping the boundary check when no project scope was
// requested/available).
func (l *SessionLocator) FromSessionIDScoped(sessionID, workingDir string) (string, error) {
	file, err := l.FromSessionID(sessionID)
	if err != nil {
		return "", fmt.Errorf("session_id %q not found: %w", sessionID, err)
	}

	boundaryDir := workingDir
	if abs, absErr := filepath.Abs(boundaryDir); absErr == nil {
		boundaryDir = abs
	}
	if expectedHash := PathToHash(boundaryDir); expectedHash != "" {
		actualHash := projectHashDirName(file)
		if actualHash != expectedHash {
			return "", fmt.Errorf("session_id %q not found for project %q", sessionID, boundaryDir)
		}
	}

	return file, nil
}

// projectHashDirName returns the name of the project-hash directory a resolved
// transcript file lives in. For a top-level session that is the file's own
// parent; for a subagent transcript it is the directory above the session
// directory that holds subagents/, at whatever depth that layout puts the file.
//
// DIR-033's boundary check compares this against PathToHash(workingDir). The
// subagent depths have to be handled here rather than left to the caller: a
// directory literally named "subagents" (or a workflow's <run>) never equals a
// project hash, so the naive parent-only comparison would reject exactly the
// subagent transcripts FromSessionID had just resolved — the boundary check
// would silently undo the enumeration fix for every session_id-taking tool.
// That failure was predicted for the direct layout and would have recurred
// verbatim for the workflow one, so both depths are derived from the same
// subagentTranscriptDepth the predicate uses (gap-workflow-subagent-
// transcripts-unenumerated-and-unrecognized).
func projectHashDirName(file string) string {
	switch subagentTranscriptDepth(file) {
	case directSubagentDepth:
		// <hash>/<uuid>/subagents/<file>
		return filepath.Base(upN(file, 3))
	case workflowSubagentDepth:
		// <hash>/<uuid>/subagents/workflows/<run>/<file>
		return filepath.Base(upN(file, 5))
	}
	return filepath.Base(filepath.Dir(file))
}

// SubagentParentSessionDir returns the session directory
// (<projectDir>/<session-uuid>) a subagent transcript belongs to, or "" when
// path is not a subagent transcript.
//
// It exists so that a caller needing "which session spawned this?" — the
// Claude provider's attribution, which must not fabricate a parent — derives
// the directory with the same layout knowledge the predicate and the
// enumerator use, instead of re-counting path segments on its own. Two
// spellings of the layout is the defect class this package's docs name.
func SubagentParentSessionDir(path string) string {
	switch subagentTranscriptDepth(path) {
	case directSubagentDepth:
		return upN(path, 2)
	case workflowSubagentDepth:
		return upN(path, 4)
	}
	return ""
}

// FromProjectPath 通过项目路径查找最新会话
// 1. 将项目路径转换为哈希（/ → -）
// 2. 定位 ~/.claude/projects/{hash}/
// 3. 返回该目录下最新的 .jsonl 文件
func (l *SessionLocator) FromProjectPath(projectPath string) (string, error) {
	// 解析相对路径为绝对路径（如 "." -> "/home/yale/work/meta-cc"）
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return "", fmt.Errorf("failed to resolve project path: %w", err)
	}

	projectHash := PathToHash(absPath)

	sessions, err := l.sessionsFromProject(absPath, projectHash)
	if err != nil {
		return "", fmt.Errorf("no sessions found for project %q (hash: %s): %w",
			projectPath, projectHash, err)
	}

	return findNewestFile(sessions)
}

// AllSessionsFromProject 通过项目路径查找所有会话文件
// 1. 将项目路径转换为哈希（/ → -）
// 2. 定位 ~/.claude/projects/{hash}/
// 3. 返回该目录下所有 .jsonl 文件的路径
func (l *SessionLocator) AllSessionsFromProject(projectPath string) ([]string, error) {
	// 解析相对路径为绝对路径（如 "." -> "/home/yale/work/meta-cc"）
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve project path: %w", err)
	}

	projectHash := PathToHash(absPath)

	sessions, err := l.sessionsFromProject(absPath, projectHash)
	if err != nil {
		return nil, fmt.Errorf("no sessions found for project %q (hash: %s): %w",
			projectPath, projectHash, err)
	}

	// 返回所有会话文件
	return sessions, nil
}

func (l *SessionLocator) sessionsFromProject(projectPath, projectHash string) ([]string, error) {
	var sessions []string
	var checked []string

	for _, root := range l.TranscriptRoots() {
		checked = append(checked, formatRoot(root))
		if !root.ProjectHashed {
			continue
		}
		if _, err := os.Stat(root.Path); os.IsNotExist(err) {
			continue
		}

		sessionDir := filepath.Join(root.Path, projectHash)
		rootSessions, err := filepath.Glob(filepath.Join(sessionDir, "*.jsonl"))
		if err != nil {
			return nil, fmt.Errorf("failed to search session files in %s: %w", sessionDir, err)
		}
		sessions = append(sessions, rootSessions...)
	}
	if len(sessions) > 0 {
		return sessions, nil
	}

	return nil, fmt.Errorf("checked transcript roots: %s", strings.Join(checked, ", "))
}

// AllTranscriptsFromProject returns a project's whole transcript corpus: the
// top-level {session-id}.jsonl files (what AllSessionsFromProject returns)
// PLUS every <uuid>/subagents/agent-*.jsonl subagent transcript beside them.
//
// This — not AllSessionsFromProject — is the corpus a session LISTING must
// enumerate. Subagent transcripts ARE sessions from every consumer's point of
// view: a real project on this host held 22 top-level transcripts and 2
// subagent ones, and a listing built on AllSessionsFromProject reported 22,
// making a subagent's own history unreachable through the documented
// "list, then query by session_id" route (gap-claude-listsessions-misses-subagents).
//
// AllSessionsFromProject deliberately keeps its narrower top-level-only meaning
// because callers use it to derive the project's session DIRECTORY
// (GetQueryBaseDir, stage.go) by taking filepath.Dir of the first result: a
// subagent file's directory is <uuid>/subagents, so widening that function
// would silently relocate those callers' base directory.
func (l *SessionLocator) AllTranscriptsFromProject(projectPath string) ([]string, error) {
	absPath, err := filepath.Abs(projectPath)
	if err != nil {
		return nil, fmt.Errorf("failed to resolve project path: %w", err)
	}

	projectHash := PathToHash(absPath)

	// sessionsFromProject returns either a non-empty slice or an error, so the
	// pair below cannot both be empty with a nil error.
	topLevel, topErr := l.sessionsFromProject(absPath, projectHash)
	subagents, subErr := l.subagentTranscriptsForProject(projectHash)
	if len(topLevel)+len(subagents) == 0 {
		if topErr != nil {
			return nil, topErr
		}
		if subErr != nil {
			return nil, subErr
		}
		return nil, fmt.Errorf("no transcripts found for project %q (hash: %s)", projectPath, projectHash)
	}
	if subErr != nil {
		// Part of the corpus could not be enumerated. Returning the top-level
		// files alone would present a short corpus as if it were the whole
		// one — the "a failure and a healthy zero must not share an output"
		// rule this task closes at the enumeration level. Fail loudly.
		return nil, subErr
	}

	return append(topLevel, subagents...), nil
}

// subagentTranscriptsForProject collects the subagent transcripts of every
// project-hashed transcript root, for the project identified by projectHash.
// An unreadable tree is reported, not swallowed: the caller is building the
// project's corpus, and a corpus that is silently short is worse than a
// named failure.
func (l *SessionLocator) subagentTranscriptsForProject(projectHash string) ([]string, error) {
	var subagents []string
	for _, root := range l.TranscriptRoots() {
		if !root.ProjectHashed {
			continue
		}
		if _, err := os.Stat(root.Path); os.IsNotExist(err) {
			continue
		}
		found, err := SubagentTranscriptsUnder(filepath.Join(root.Path, projectHash))
		if err != nil {
			return nil, err
		}
		subagents = append(subagents, found...)
	}
	return subagents, nil
}

// SubagentTranscriptsUnder returns every subagent transcript belonging to any
// session in the transcript directory baseDir (a project's hash directory):
// <baseDir>/<entry>/subagents/*.jsonl — both the transcripts filed directly
// there and the workflow agents one level deeper.
//
// The walk is fixed at exactly those shapes — one directory level, then a
// directory literally named "subagents", then optionally "workflows"/<run> —
// which is what keeps sibling directories such as tool-results/ out of the
// corpus: a path is only ever accepted by descending through those exact
// names. This is the single definition of "where a project's subagent
// transcripts are"; the session listing and the query-file resolution both
// call it rather than each re-deriving the rule (two copies of "what is the
// corpus" is the defect class this task was filed against).
//
// An unreadable directory is reported as an error rather than returned as an
// empty slice, so "this tree could not be read" does not share a value with
// "this tree holds no transcripts". A base directory that does not exist is
// not an error — most projects never spawn a subagent.
func SubagentTranscriptsUnder(baseDir string) ([]string, error) {
	entries, err := os.ReadDir(baseDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read transcript directory %s: %w", baseDir, err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		found, err := SubagentTranscripts(filepath.Join(baseDir, entry.Name(), SubagentDirName))
		if err != nil {
			return nil, err
		}
		files = append(files, found...)
	}
	return files, nil
}

// SubagentTranscripts returns the agent transcripts in one subagents/
// directory: the *.jsonl files filed directly there, plus the workflow agents
// under workflows/<run>/agent-*.jsonl. A directory that does not exist is not
// an error — most sessions never spawn a subagent.
//
// An unreadable directory IS an error, for the same reason as
// SubagentTranscriptsUnder: a zero it did not measure is not a zero.
func SubagentTranscripts(subagentsDir string) ([]string, error) {
	entries, err := os.ReadDir(subagentsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read subagents directory %s: %w", subagentsDir, err)
	}

	var files []string
	for _, entry := range entries {
		if entry.IsDir() {
			if entry.Name() == workflowDirName {
				found, err := workflowAgentTranscripts(filepath.Join(subagentsDir, workflowDirName))
				if err != nil {
					return nil, err
				}
				files = append(files, found...)
			}
			continue
		}
		if filepath.Ext(entry.Name()) != ".jsonl" {
			continue
		}
		files = append(files, filepath.Join(subagentsDir, entry.Name()))
	}
	return files, nil
}

// workflowAgentTranscripts returns every workflow agent transcript under a
// subagents/workflows/ directory: <run>/agent-<agentId>.jsonl for each run
// directory. Runs and files that do not match that shape are skipped, which is
// what excludes journal.jsonl and agent-<agentId>.meta.json.
func workflowAgentTranscripts(workflowsDir string) ([]string, error) {
	runs, err := os.ReadDir(workflowsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("read workflows directory %s: %w", workflowsDir, err)
	}

	var files []string
	for _, run := range runs {
		if !run.IsDir() {
			continue
		}
		runDir := filepath.Join(workflowsDir, run.Name())
		entries, err := os.ReadDir(runDir)
		if err != nil {
			if os.IsNotExist(err) {
				continue
			}
			return nil, fmt.Errorf("read workflow run directory %s: %w", runDir, err)
		}
		for _, entry := range entries {
			if entry.IsDir() || !isWorkflowAgentTranscriptName(entry.Name()) {
				continue
			}
			files = append(files, filepath.Join(runDir, entry.Name()))
		}
	}
	return files, nil
}

// IsSubagentTranscript reports whether path is a subagent transcript, i.e.
// whether it sits directly inside a subagents/ directory or inside a workflow
// run directory beneath one (subagents/workflows/<run>/agent-*.jsonl).
func IsSubagentTranscript(path string) bool {
	return subagentTranscriptDepth(path) != notSubagentTranscript
}

// SubagentIDFromPath returns the id a subagent transcript is addressed by —
// Claude Code names those files agent-<agentId>.jsonl in both the direct and
// the workflow layout, and that agent id (not the parent session uuid the
// file's entries carry in sessionId) is what distinguishes one subagent from
// another and what a caller can pass back as a session_id. Returns "" for a
// path that is not a subagent transcript.
func SubagentIDFromPath(path string) string {
	if !IsSubagentTranscript(path) {
		return ""
	}
	name := strings.TrimSuffix(filepath.Base(path), ".jsonl")
	return strings.TrimPrefix(name, "agent-")
}

func findSessionFilesRecursive(rootPath, filename string) ([]string, error) {
	var matches []string
	err := filepath.WalkDir(rootPath, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return nil
		}
		if d.IsDir() {
			return nil
		}
		if d.Name() == filename {
			matches = append(matches, path)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	if len(matches) == 0 {
		return nil, errors.New("no matching session files")
	}
	return matches, nil
}

func formatRoot(root SessionRoot) string {
	if root.ProjectHashed {
		return fmt.Sprintf("%s=%s (project-hash)", root.Host, root.Path)
	}
	return fmt.Sprintf("%s=%s", root.Host, root.Path)
}

// PathToHash converts a project path to the hashed directory name used by Claude Code.
// Example: /home/yale/work/myproject → -home-yale-work-myproject
// Windows: C:/Users/yale/work/myproject → C--Users-yale-work-myproject
//
// Resolves symlinks for consistent hashing across platforms
// (e.g., /var → /private/var on macOS).
func PathToHash(path string) string {
	// Handle empty path edge case
	if path == "" {
		return ""
	}

	// Resolve symlinks for consistent hashing (e.g., /var -> /private/var on macOS)
	resolved, err := filepath.EvalSymlinks(path)
	if err != nil {
		// If resolution fails (e.g., path doesn't exist), use original path
		resolved = path
	}

	// Normalize path separators (both forward slash and backslash) to -
	// First replace backslashes (Windows paths)
	hash := strings.ReplaceAll(resolved, "\\", "-")
	// Then replace forward slashes (Unix paths and normalized Windows paths)
	hash = strings.ReplaceAll(hash, "/", "-")
	// Finally replace colons (Windows drive letters like C:)
	hash = strings.ReplaceAll(hash, ":", "-")
	return hash
}
