package claude

import (
	"fmt"
	"path/filepath"

	"github.com/yaleh/meta-cc/internal/locator/transcript"

	"github.com/yaleh/meta-cc/internal/locator"
	"github.com/yaleh/meta-cc/internal/locator/path"
)

// findSessionFile resolves sessionID to its on-disk path. DIR-032/DIR-033:
// p.locator.FromSessionID (the raw, unscoped primitive) is a GLOBAL search
// across every project-hash directory on disk, with no awareness of
// p.workingDir — used naively, it would let a working_dir scoped to
// project A resolve a session_id that actually belongs to project B (the
// same class of cross-project leak DIR-030's adversarial audit found and
// fixed on the provider_query.go/ExecuteQueryForSession path; this
// constructor-level GetSession/LoadTurns path had the identical gap, just
// not yet exercised by that audit). FromSessionIDScoped crystallizes the
// p.workingDir boundary comparison this leak class needs (the same
// PathToHash-based check ExecuteQueryForSession and analysis/service.go's
// loadData also use) so it isn't reimplemented ad hoc here. A match is
// only accepted when it passes that boundary; otherwise this falls
// through to the already-scoped AllTranscriptsFromProject search, which
// naturally reports "not found" for a session belonging to a different
// project.
//
// The fallback walks the FULL corpus (top-level + subagent transcripts), not
// just top-level sessions: an id this listing produced must be resolvable by
// the same code path, and a subagent id is one of those ids.
//
// The corpora searched are path.ProjectPaths(projectPath): the project alone
// under the default exact boundary, plus each linked worktree root when the
// opt-in worktree attribution is enabled. An id ListSessions just produced
// under that opt-in must therefore resolve here too.
func (p *Provider) findSessionFile(sessionID string) (string, error) {
	projectPath, err := locator.ResolveWorkingDir(p.workingDir)
	if err != nil {
		return "", fmt.Errorf("session %q not found: %w", sessionID, err)
	}
	var firstErr error
	for _, corpus := range path.ProjectPaths(projectPath) {
		if file, err := p.locator.FromSessionIDScoped(sessionID, corpus); err == nil {
			return file, nil
		}
		files, listErr := p.locator.AllTranscriptsFromProject(corpus)
		if listErr != nil {
			if firstErr == nil {
				firstErr = listErr
			}
			continue
		}
		for _, candidate := range files {
			session, sessionErr := p.sessionFromFile(candidate)
			if sessionErr == nil && session.ID == sessionID {
				return candidate, nil
			}
		}
	}
	if firstErr != nil {
		return "", fmt.Errorf("session %q not found: %w", sessionID, firstErr)
	}
	return "", fmt.Errorf("session %q not found", sessionID)
}

// subagentPathInfo reports whether a Claude transcript path is a subagent
// transcript, and — when the path names one — the parent session id it
// encodes.
//
// The path is the whole source of truth here, and deliberately so: a subagent
// transcript carries its PARENT's sessionId in its own entries (verified
// against the live corpus), so nothing inside the JSONL distinguishes it from
// the top-level session it belongs to. Only the directory it sits in does.
//
// The two answers are derived by two rules, and the asymmetry is the point.
// "Is this a subagent transcript?" is transcript.IsSubagentTranscript — the same
// predicate sessionIDFor addresses the record by (through SubagentIDFromPath),
// so the id a record is listed under and the flag it carries can never
// disagree about whether it is one. "Which session spawned it?" additionally
// requires the parent segment to look like a session uuid: ParentThreadID is a
// positive claim about which session this belongs to, and a directory that
// merely happens to be named subagents witnesses no parent, so the link is
// left empty rather than fabricated.
//
// The parent directory comes from transcript.SubagentParentSessionDir rather than
// from counting path segments here, because a subagent transcript has two
// recognised layouts (directly inside subagents/, and one level deeper under
// subagents/workflows/<run>/) and a second copy of that knowledge would drift
// from the predicate's — the failure gap-claude-listsessions-misses-subagents
// and gap-workflow-subagent-transcripts-unenumerated-and-unrecognized both
// belong to.
func subagentPathInfo(file string) (isSubagent bool, parentSessionID string) {
	if !transcript.IsSubagentTranscript(file) {
		return false, ""
	}
	parent := filepath.Base(transcript.SubagentParentSessionDir(file))
	if !looksLikeSessionUUID(parent) {
		return true, ""
	}
	return true, parent
}

// looksLikeSessionUUID reports whether s has the 8-4-4-4-12 hex shape of a
// Claude session id (e.g. 7a5d362c-056b-4553-88c8-47cdaabb02be).
func looksLikeSessionUUID(s string) bool {
	const uuidLen = 36
	if len(s) != uuidLen {
		return false
	}
	for i := 0; i < len(s); i++ {
		if i == 8 || i == 13 || i == 18 || i == 23 {
			if s[i] != '-' {
				return false
			}
			continue
		}
		c := s[i]
		if (c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F') {
			continue
		}
		return false
	}
	return true
}
