package path

import (
	"os"
	"path/filepath"
	"strings"
)

// WorktreeAttributionEnv is the opt-in switch for attributing sessions that
// ran inside a linked git worktree to their main project. Unset (the
// default) keeps the exact-path boundary: a worktree is a different project.
// Set to 1/true/yes/on to opt in.
const WorktreeAttributionEnv = "META_CC_PROJECT_WORKTREE_ATTRIBUTION"

// BoundaryOptions is the explicit form of the project-boundary policy. The
// zero value is the default (exact match only).
type BoundaryOptions struct {
	// AttributeWorktrees additionally attributes a session whose CWD is
	// anywhere under <parent>/<project-base>-worktrees/<worktree>/... to
	// <parent>/<project-base>. It never widens matching in any other way:
	// prefix-similar siblings such as <parent>/<project-base>-other are
	// still different projects.
	AttributeWorktrees bool
}

// WorktreeAttributionEnabled reports whether the process opted into worktree
// attribution through WorktreeAttributionEnv.
func WorktreeAttributionEnabled() bool {
	switch strings.ToLower(strings.TrimSpace(os.Getenv(WorktreeAttributionEnv))) {
	case "1", "true", "yes", "on":
		return true
	default:
		return false
	}
}

// WithinProject reports whether a session recorded at sessionCWD belongs to
// the project at projectPath, under the process-wide boundary policy
// (WorktreeAttributionEnabled). It is the single project-boundary predicate
// the claude, codex and agy providers share.
//
// An empty sessionCWD means "unknown workspace" and is kept: absence of
// boundary evidence must not be read as a mismatch (the providers'
// long-standing behavior). An empty projectPath means no boundary was
// requested, so everything is kept.
//
// The comparison is whole-path component based, never a string prefix, and
// both sides are normalized with PhysicalPath first. So "meta-cc" does not
// match "meta-cc-other", "meta-cc2", or "/other/meta-cc", and a symlinked
// alias of a project matches its physical target.
func WithinProject(sessionCWD, projectPath string) bool {
	return WithinProjectWith(sessionCWD, projectPath, BoundaryOptions{
		AttributeWorktrees: WorktreeAttributionEnabled(),
	})
}

// WithinProjectWith is WithinProject with an explicit policy, so callers and
// tests can pin the decision without process environment.
func WithinProjectWith(sessionCWD, projectPath string, opts BoundaryOptions) bool {
	if sessionCWD == "" || projectPath == "" {
		return true
	}
	cwd := PhysicalPath(sessionCWD)
	project := PhysicalPath(projectPath)
	if cwd == project {
		return true
	}
	if !opts.AttributeWorktrees {
		return false
	}
	return withinWorktreesTree(cwd, project)
}

// withinWorktreesTree reports whether candidate is a strict descendant of
// the project's worktrees root (<parent>/<project-base>-worktrees). The root
// itself is not a worktree; neither are sibling names that merely share a
// prefix (the Rel check is component-wise).
func withinWorktreesTree(candidate, project string) bool {
	rel, err := filepath.Rel(WorktreesRoot(project), candidate)
	if err != nil || rel == "." || rel == "" {
		return false
	}
	return rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator))
}

// WorktreesRoot returns the conventional worktrees directory beside a
// project: <parent>/<base>-worktrees. It is where this workspace's dispatch
// driver creates isolated task worktrees.
func WorktreesRoot(projectPath string) string {
	project := PhysicalPath(projectPath)
	return filepath.Join(filepath.Dir(project), filepath.Base(project)+"-worktrees")
}

// ProjectPaths returns every project path whose transcript corpus belongs to
// projectPath under the process-wide boundary policy. With the default exact
// policy that is exactly [projectPath]. With worktree attribution enabled it
// is projectPath followed by every linked worktree root found under
// WorktreesRoot: a corpus-enumerating provider (Claude, whose store is keyed
// by the session's CWD hash) uses this to include worktree sessions without
// reimplementing the attribution rule.
//
// Candidates must look like a linked worktree root (a .git entry beside
// them), so unrelated directories under *-worktrees are not attributed.
// Unreadable/missing worktree roots simply contribute nothing: the default
// project corpus is always returned.
func ProjectPaths(projectPath string) []string {
	return ProjectPathsWith(projectPath, BoundaryOptions{
		AttributeWorktrees: WorktreeAttributionEnabled(),
	})
}

// ProjectPathsWith is ProjectPaths with an explicit policy.
func ProjectPathsWith(projectPath string, opts BoundaryOptions) []string {
	if projectPath == "" {
		return nil
	}
	project := PhysicalPath(projectPath)
	paths := []string{project}
	if !opts.AttributeWorktrees {
		return paths
	}
	root := WorktreesRoot(project)
	entries, err := os.ReadDir(root)
	if err != nil {
		return paths
	}
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		candidate := filepath.Join(root, entry.Name())
		if _, err := os.Lstat(filepath.Join(candidate, ".git")); err != nil {
			continue
		}
		paths = append(paths, candidate)
	}
	return paths
}
