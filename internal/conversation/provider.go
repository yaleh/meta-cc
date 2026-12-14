package conversation

// ProviderAgy identifies the Google Antigravity CLI (agy) session provider.
//
// It lives in its own file (rather than the ProviderClaude/ProviderCodex
// const block in types.go) because the agy provider was added by a later
// slice: keeping the new identity next to its introduction keeps the diff
// for "teach meta-cc a new provider" reviewable in one place. Like the other
// ProviderIDs it is the single string every surface (selection, registry,
// raw-file selection, host config) uses to address this provider.
const ProviderAgy ProviderID = "agy"

// ProviderCodebuddy identifies the CodeBuddy CLI session provider. It follows
// the same "new provider identity lives next to its introduction" convention
// as ProviderAgy: the store contract was verified in CODEBUDDY-001
// (tests/fixtures/codebuddy/conversation-schema.json), and this is the single
// string every surface uses to address the provider.
const ProviderCodebuddy ProviderID = "codebuddy"
