package transcript

import (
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

// ProjectHashDirName returns the name of the project-hash directory a resolved
// transcript file lives in. For a top-level session that is the file's own
// parent; for a subagent transcript it is the directory above the session
// directory that holds subagents/, at whatever depth that layout puts the file.
//
// DIR-033's boundary check (in the session package) compares this against
// PathToHash(workingDir). The subagent depths have to be handled here rather
// than left to the caller: a directory literally named "subagents" (or a
// workflow's <run>) never equals a project hash, so the naive parent-only
// comparison would reject exactly the subagent transcripts FromSessionID had
// just resolved — the boundary check would silently undo the enumeration fix
// for every session_id-taking tool. That failure was predicted for the direct
// layout and would have recurred verbatim for the workflow one, so both depths
// are derived from the same subagentTranscriptDepth the predicate uses
// (gap-workflow-subagent-transcripts-unenumerated-and-unrecognized).
func ProjectHashDirName(file string) string {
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
