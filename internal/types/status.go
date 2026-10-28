package types

// IsErrorStatus reports whether a provider-reported status string denotes an
// error. An unreported status ("") and the affirmative terminal statuses
// ("completed", "success", "ok") are not errors; every other value is.
//
// The codex rollout reader and the session normalizer must agree about which
// records are errors — otherwise a success status added on one side silently
// becomes an error on the other — so both call this single predicate instead of
// carrying their own copy of the case list.
func IsErrorStatus(status string) bool {
	switch status {
	case "", "completed", "success", "ok":
		return false
	default:
		return true
	}
}
