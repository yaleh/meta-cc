package provider

import "sync"

// WarningRecorder accumulates the per-file/per-call diagnostics a Provider
// would otherwise have to drop silently — an excluded session file, a
// backend fallback, a store row that could not be scanned. Embedding it gives
// every provider the same mutex-guarded, never-cleared, defensive-copy
// semantics for Warnings() without each provider re-implementing that body.
//
// The zero WarningRecorder is ready to use. It is safe for concurrent use: a
// Provider is used concurrently by the registry's merged-session path, so
// per-file diagnostics cannot be an unguarded slice append.
type WarningRecorder struct {
	mu       sync.Mutex
	warnings []string
}

// Warnings returns a defensive copy of every warning recorded so far, in
// recording order. The slice is never cleared, so callers see the full
// diagnostic history for the instance. An empty slice means nothing has been
// recorded (the last listing excluded nothing).
func (r *WarningRecorder) Warnings() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]string(nil), r.warnings...)
}

// Record appends one or more diagnostics without aborting the in-flight
// operation that produced them. Recording no warnings is a no-op.
func (r *WarningRecorder) Record(warnings ...string) {
	if len(warnings) == 0 {
		return
	}
	r.mu.Lock()
	r.warnings = append(r.warnings, warnings...)
	r.mu.Unlock()
}
