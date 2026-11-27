package locator

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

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

// SessionDirectoryForScope returns the Claude session directory for the given
// query scope. workingDir overrides the server's current working directory when
// non-empty.
//
// scope == "session" resolves the single current session's directory; any other
// scope resolves the project's session directory (the directory holding the
// project's first/newest session file).
//
// This is the single derivation behind both discovery's GetDirectoryForScope
// and engine's GetQueryBaseDir. Those were token-identical 31-line copies that
// had drifted only in their empty-corpus error text, so the same failure
// reported two different messages depending on which path reached it
// (gap-routine-architecture-analysis-dup-directory-scope-resolver). Keeping the
// body here — in the package that owns session location — leaves both callers
// as thin delegates and adds no new coupling between the discovery and engine
// packages.
func SessionDirectoryForScope(scope, workingDir string) (string, error) {
	projectPath := workingDir
	if projectPath == "" {
		cwd, err := os.Getwd()
		if err != nil {
			cwd = "."
		}
		projectPath = cwd
	}

	loc := NewSessionLocator()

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
