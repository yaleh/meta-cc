package codex

import (
	"github.com/yaleh/meta-cc/internal/conversation"
	"github.com/yaleh/meta-cc/internal/provider/codex/appserver"
	"github.com/yaleh/meta-cc/internal/provider/codex/files"
)

// The codex facade re-exports the small set of symbols external packages
// (and this package's historical API) name directly, so splitting the
// backends into appserver/files does not change the public surface.

// KnownSourceKinds is the full app-server ThreadSourceKind enum — see
// appserver.KnownSourceKinds.
var KnownSourceKinds = appserver.KnownSourceKinds

// ErrRolloutPathUnavailable reports that a session carries no on-disk
// rollout path — see files.ErrRolloutPathUnavailable.
var ErrRolloutPathUnavailable = files.ErrRolloutPathUnavailable

// RolloutPath extracts the on-disk rollout file path recorded for a Codex
// session — see files.RolloutPath.
func RolloutPath(session conversation.Session) (string, error) {
	return files.RolloutPath(session)
}
