package common

import "strings"

// systemMessagePrefixes lists the leading markers that identify a Claude Code
// harness message rather than a real user or assistant turn. Both the user and
// assistant query paths must agree on this set, so it lives here as the single
// source of truth.
var systemMessagePrefixes = []string{
	"<command-message>",
	"<command-name>",
	"<command-args>",
	"<local-command",
	"Caveat:",
	"# meta-",
}

// IsSystemMessage reports whether content is a harness/system message, judged
// by its whitespace-trimmed leading prefix. Empty content is not a system
// message.
func IsSystemMessage(content string) bool {
	trimmed := strings.TrimSpace(content)
	if trimmed == "" {
		return false
	}

	for _, prefix := range systemMessagePrefixes {
		if strings.HasPrefix(trimmed, prefix) {
			return true
		}
	}

	return false
}
