package locator

import "path/filepath"

// PhysicalPath returns the physical form of path: filepath.Abs (which also
// Cleans it) followed by filepath.EvalSymlinks.
//
// This is the single implementation of the physical-path policy the session
// corpus is keyed by. locator.PathToHash resolves symlinks, so a symlinked
// alias of a project directory (e.g. /home/yale -> /data/home/yale on this
// host) must be normalized to its target before it is used as a comparison
// input; otherwise it matches none of the sessions the corpus enumerates and
// the caller returns a silently empty listing. The policy used to be encoded
// twice — querysessions.physicalProjectPath and
// discovery/paths.ResolveProjectPath — which had already drifted in their
// fallbacks; both now delegate here.
//
// Falls back to the original path when filepath.Abs fails, and to the Abs'd
// (or original) path when symlink resolution fails, matching
// locator.PathToHash's own fallback: a genuinely nonexistent path must remain
// the caller's existing loud, named miss, never be masked into a silent empty
// result.
func PhysicalPath(path string) string {
	if abs, err := filepath.Abs(path); err == nil {
		path = abs
	}
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		return resolved
	}
	return path
}
