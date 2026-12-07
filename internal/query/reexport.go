// Package query is the compatibility facade for the query builders. Each
// builder family that still has callers lives in its own subpackage (files,
// signals, stats, resources); this package only re-exports the names callers
// used before the split, so internal/query itself stays a thin surface instead
// of a god package.
package query

import (
	"github.com/yaleh/meta-cc/internal/query/resources"
	"github.com/yaleh/meta-cc/internal/query/signals"
)

// Sentinel errors for consistent error handling by callers.
var ErrFilterInvalid = resources.ErrFilterInvalid

// ErrorSignalFields names, in order, the five fields every projected
// type=errors record exposes. See internal/query/signals for the projection.
var ErrorSignalFields = signals.ErrorSignalFields

// ErrorSignalJoinJQ is the jq program run for the default (projected)
// type=errors path. See internal/query/signals for the full contract.
const ErrorSignalJoinJQ = signals.ErrorSignalJoinJQ

// ProjectErrorSignals projects the paired records produced by
// ErrorSignalJoinJQ into the stable error-signal shape.
func ProjectErrorSignals(entries []interface{}) []interface{} {
	return signals.ProjectErrorSignals(entries)
}
