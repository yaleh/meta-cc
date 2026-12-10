# agy (Google Antigravity CLI) fixtures

This directory holds the format contract for the future `agy` session provider.
It is **not** a provider implementation. The provider, locator, and parser are
tracked separately (GOAL-001); the next phase must build on these files and on
the contract section in [`docs/guides/integration.md`](../../../docs/guides/integration.md#google-antigravity-agy-integration-contract).

## Files

| File | Meaning |
|------|---------|
| `conversation-schema.json` | Verified storage schema and version identifiers: summaries DB, per-conversation SQLite DB, transcript JSONL, `stream-json` events, and the explicit unknown list. |
| `transcript-user-input-sample.jsonl` | One authorized, redacted real transcript line (`USER_INPUT`) as emitted by agy 1.5.28. |

## Provenance and authorization

- **Source category:** synthetic session created by this task with
  `agy -p "Reply with: ok"` from a throwaway working directory. The prompt
  content is authored here.
- **Authorization:** the user authorized full Google Antigravity (`agy`) support
  (GOAL-001). The evidence used here is limited to that authorization's scope.
- **No pre-existing user conversation was read or copied.** No real user
  session content appears in these fixtures. Configuration and storage were
  inspected structurally only (paths, table/column names, JSON keys, row
  indices, enum values).
- **Redaction steps:** dropped the environment-specific
  `<ADDITIONAL_METADATA>` local-time block and the `<USER_SETTINGS_CHANGE>`
  model-selection block from the captured line; replaced host-specific
  absolute paths with `$HOME` / `<workspace>` placeholders; kept only
  format-bearing keys and values.
- **Version:** `agy --version` = `1.5.28`; measured 2026-12-10.

## Field evidence

Every field the parser may consume must have an evidence source. Vocabulary:
`official-bundled-doc` (documentation shipped by agy under
`~/.gemini/antigravity-cli/builtin/` or its bundled tool descriptions),
`official-cli` (behaviour measured by running `agy`), and `authorized-sample`
(captured from our own synthetic session).

| Field | Evidence | Notes |
|-------|----------|-------|
| `step_index` | `authorized-sample`, `official-bundled-doc` | 0-based; numeric in the captured line. |
| `source` | `authorized-sample`, `official-bundled-doc` | `USER_EXPLICIT` observed; source enum also names `USER_IMPLICIT`. |
| `type` | `authorized-sample`, `official-bundled-doc` | `USER_INPUT` observed; documented vocabulary: `USER_INPUT`, `PLANNER_RESPONSE`, `SYSTEM_MESSAGE`, `GENERIC`, `ERROR_MESSAGE`. |
| `status` | `authorized-sample`, `official-bundled-doc` | `DONE` observed; documented vocabulary includes `ERROR`, `RUNNING`, `CLEARED`. |
| `created_at` | `authorized-sample`, `official-bundled-doc` | RFC 3339 seconds UTC in the captured line. |
| `content` | `authorized-sample`, `official-bundled-doc` | Message text for user/planner/system steps; tool output on `GENERIC` steps. |
| `thinking` | `official-bundled-doc` | Planner thinking text; no sample captured. |
| `tool_calls` | `official-bundled-doc` | `PLANNER_RESPONSE` field: array of `{name, args}`; string argument values may be JSON-quoted. No sample captured. |
| `error` | `official-bundled-doc` | Error text of a failed step; no sample captured. |
| `truncated_fields` | `official-bundled-doc` | When present, read the same line from `transcript_full.jsonl`. |

Storage fields and observed enum numbers are recorded in
`conversation-schema.json` and verified against the live store by
`internal/provider/agy/fixture_contract_test.go`.

## Unknowns (do not fabricate)

- The literal `PLANNER_RESPONSE` and `GENERIC` transcript line shape was not
  observed: every model turn was blocked by
  `RESOURCE_EXHAUSTED (429)` with a reported reset at
  **2026-12-13T23:25:37Z**.
- SQLite BLOB payloads are protobuf; field names and encoding are undocumented.
  Use the transcript JSONL rather than guessing protobuf field numbers.
- `tools/call` invocation **by agy's model** was not observed for the same quota
  reason. Discovery (`initialize`, `tools/list`, schema files) is verified, and
  a probe-side read-only `tools/call` over the same registered row (from the
  measured spawn cwd) returned `probe:contract-ok`.
- Plugin-scoped MCP activation and IDE app-data layout were not measured.

## Consumption rule

A parser may rely on the fields above only with the stated evidence. If it
needs an unknown shape, the next phase must capture an authorized sample after
the quota resets instead of inventing a fixture.
